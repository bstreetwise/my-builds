package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/satsinaction/escrow-platform/config"
	"github.com/satsinaction/escrow-platform/db"
	"github.com/satsinaction/escrow-platform/internal/dispute"
	"github.com/satsinaction/escrow-platform/internal/escrow"
	"github.com/satsinaction/escrow-platform/internal/payment"
	"github.com/satsinaction/escrow-platform/internal/trade"
	"github.com/satsinaction/escrow-platform/internal/user"
	"gorm.io/gorm"
)

// Server holds all service dependencies
type Server struct {
	db                *gorm.DB
	config            *config.Config
	tradeService      *trade.Service
	userService       *user.Service
	htlcManager       *escrow.HTLCManager
	ecocashGateway    *payment.EcoCashGateway
	disputeResolver   *dispute.DisputeResolver
	router            *mux.Router
}

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize database
	database, err := db.InitDB(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Create server
	server := NewServer(database, cfg)

	// Setup routes
	server.setupRoutes()

	// Start background workers
	go server.startDisputeProcessor()
	go server.startHTLCMonitor()

	// Start server
	addr := fmt.Sprintf("%s:%d", cfg.ServerHost, cfg.ServerPort)
	log.Printf("Starting escrow platform server on %s", addr)

	if err := http.ListenAndServe(addr, server.router); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

// NewServer creates a new server instance
func NewServer(database *gorm.DB, cfg *config.Config) *Server {
	return &Server{
		db:              database,
		config:          cfg,
		tradeService:    trade.NewTradeService(database),
		userService:     user.NewUserService(database),
		htlcManager:     escrow.NewHTLCManager(database, cfg),
		ecocashGateway:  payment.NewEcoCashGateway(cfg),
		disputeResolver: dispute.NewDisputeResolver(database, cfg),
		router:          mux.NewRouter(),
	}
}

// setupRoutes initializes all API routes
func (s *Server) setupRoutes() {
	// Health check
	s.router.HandleFunc("/health", s.healthCheck).Methods("GET")

	// User routes
	s.router.HandleFunc("/api/users/{id}", s.getUser).Methods("GET")
	s.router.HandleFunc("/api/users", s.createOrGetUser).Methods("POST")
	s.router.HandleFunc("/api/users/{id}/profile", s.updateProfile).Methods("PUT")
	s.router.HandleFunc("/api/users/{id}/reputation", s.getReputation).Methods("GET")
	s.router.HandleFunc("/api/users/search", s.searchUsers).Methods("GET")
	s.router.HandleFunc("/api/users/top-traders", s.getTopTraders).Methods("GET")
	s.router.HandleFunc("/api/users/{id}/stats", s.getUserStats).Methods("GET")

	// Trade routes
	s.router.HandleFunc("/api/trades", s.listOpenOrders).Methods("GET")
	s.router.HandleFunc("/api/trades", s.createTrade).Methods("POST")
	s.router.HandleFunc("/api/trades/{id}", s.getTrade).Methods("GET")
	s.router.HandleFunc("/api/trades/{id}/match", s.matchTrade).Methods("POST")
	s.router.HandleFunc("/api/trades/{id}/cancel", s.cancelTrade).Methods("POST")
	s.router.HandleFunc("/api/trades/{id}/start", s.startTrade).Methods("POST")
	s.router.HandleFunc("/api/trades/{id}/confirm-fiat", s.confirmFiatPayment).Methods("POST")
	s.router.HandleFunc("/api/trades/{id}/settle", s.settleHTLC).Methods("POST")
	s.router.HandleFunc("/api/trades/user/{userId}", s.getUserTrades).Methods("GET")
	s.router.HandleFunc("/api/market/stats", s.getMarketStats).Methods("GET")

	// HTLC/Escrow routes
	s.router.HandleFunc("/api/escrow/{tradeId}/create", s.createEscrow).Methods("POST")
	s.router.HandleFunc("/api/escrow/{tradeId}/invoice", s.getInvoice).Methods("GET")
	s.router.HandleFunc("/api/escrow/{tradeId}/status", s.checkHTLCStatus).Methods("GET")

	// Payment routes
	s.router.HandleFunc("/api/payments/verify", s.verifyFiatPayment).Methods("POST")
	s.router.HandleFunc("/api/payments/ecocash/status", s.checkPaymentStatus).Methods("GET")

	// Dispute routes
	s.router.HandleFunc("/api/disputes", s.createDispute).Methods("POST")
	s.router.HandleFunc("/api/disputes/{id}", s.getDispute).Methods("GET")
	s.router.HandleFunc("/api/disputes/{id}/resolve", s.resolveDispute).Methods("POST")

	log.Println("Routes registered successfully")
}

// Health check endpoint
func (s *Server) healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
}

// User handlers

func (s *Server) getUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["id"]

	user, err := s.userService.GetUser(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func (s *Server) createOrGetUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TelegramID  string `json:"telegram_id"`
		DisplayName string `json:"display_name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	user, err := s.userService.GetOrCreateUser(r.Context(), req.TelegramID, req.DisplayName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func (s *Server) updateProfile(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["id"]

	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	user, err := s.userService.UpdateProfile(r.Context(), userID, updates)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func (s *Server) getReputation(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["id"]

	rep, err := s.userService.GetReputation(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(rep)
}

func (s *Server) searchUsers(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		http.Error(w, "Query parameter 'q' required", http.StatusBadRequest)
		return
	}

	users, err := s.userService.SearchUsers(r.Context(), query, 20)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func (s *Server) getTopTraders(w http.ResponseWriter, r *http.Request) {
	users, err := s.userService.GetTopTraders(r.Context(), 20)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func (s *Server) getUserStats(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["id"]

	stats, err := s.userService.GetUserStats(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

// Trade handlers

func (s *Server) listOpenOrders(w http.ResponseWriter, r *http.Request) {
	paymentMethod := r.URL.Query().Get("payment_method")
	currency := r.URL.Query().Get("currency")

	trades, err := s.tradeService.ListOpenOrders(r.Context(), paymentMethod, currency, 50, 0)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(trades)
}

func (s *Server) createTrade(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID        string  `json:"user_id"`
		BTCAmount     int64   `json:"btc_amount_sat"`
		FiatAmount    float64 `json:"fiat_amount"`
		FiatCurrency  string  `json:"fiat_currency"`
		PaymentMethod string  `json:"payment_method"`
		OrderType     string  `json:"order_type"` // "buy" or "sell"
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	trade, err := s.tradeService.CreateOpenOrder(r.Context(), req.UserID, req.BTCAmount, req.FiatAmount,
		req.FiatCurrency, req.PaymentMethod, req.OrderType)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(trade)
}

func (s *Server) getTrade(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	tradeID := vars["id"]

	trade, err := s.tradeService.GetTrade(r.Context(), tradeID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(trade)
}

func (s *Server) matchTrade(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	tradeID := vars["id"]

	var req struct {
		CounterpartyID string `json:"counterparty_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	trade, err := s.tradeService.MatchTrade(r.Context(), tradeID, req.CounterpartyID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(trade)
}

func (s *Server) startTrade(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	tradeID := vars["id"]

	trade, err := s.tradeService.ConfirmTradeStart(r.Context(), tradeID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(trade)
}

func (s *Server) confirmFiatPayment(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	tradeID := vars["id"]

	var req struct {
		ConfirmationProof string `json:"confirmation_proof"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	trade, err := s.tradeService.ConfirmFiatPayment(r.Context(), tradeID, req.ConfirmationProof)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(trade)
}

func (s *Server) settleHTLC(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	tradeID := vars["id"]

	trade, err := s.tradeService.SettleHTLC(r.Context(), tradeID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(trade)
}

func (s *Server) cancelTrade(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	tradeID := vars["id"]

	var req struct {
		InitiatorID string `json:"initiator_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	trade, err := s.tradeService.CancelTrade(r.Context(), tradeID, req.InitiatorID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(trade)
}

func (s *Server) getUserTrades(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["userId"]

	status := r.URL.Query().Get("status")

	trades, err := s.tradeService.GetUserTrades(r.Context(), userID, status, 50, 0)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(trades)
}

func (s *Server) getMarketStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.tradeService.GetMarketStats(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

// Escrow handlers

func (s *Server) createEscrow(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	tradeID := vars["tradeId"]

	trade, err := s.tradeService.GetTrade(r.Context(), tradeID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	htlc, err := s.htlcManager.CreateEscrow(r.Context(), trade)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	invoice, err := s.htlcManager.GenerateLightningInvoice(r.Context(), trade, htlc)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"htlc":    htlc,
		"invoice": invoice,
	})
}

func (s *Server) getInvoice(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	tradeID := vars["tradeId"]

	trade, err := s.tradeService.GetTrade(r.Context(), tradeID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"payment_hash": trade.InvoiceHash,
		"amount_sat":   trade.BTCAmount,
		"expiry_time":  trade.HTLCExpiryTime,
	})
}

func (s *Server) checkHTLCStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	tradeID := vars["tradeId"]

	trade, err := s.tradeService.GetTrade(r.Context(), tradeID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	status, err := s.htlcManager.CheckHTLCStatus(r.Context(), trade.InvoiceHash)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"trade_id": tradeID,
		"status":   status,
	})
}

// Payment handlers

func (s *Server) verifyFiatPayment(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PhoneNumber string  `json:"phone_number"`
		Amount      float64 `json:"amount"`
		Reference   string  `json:"reference"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	paymentStatus, err := s.ecocashGateway.VerifyPayment(r.Context(), req.PhoneNumber, req.Amount, req.Reference)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(paymentStatus)
}

func (s *Server) checkPaymentStatus(w http.ResponseWriter, r *http.Request) {
	reference := r.URL.Query().Get("reference")

	status, err := s.ecocashGateway.CheckPaymentStatus(r.Context(), reference)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

// Dispute handlers

func (s *Server) createDispute(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TradeID     string `json:"trade_id"`
		InitiatorID string `json:"initiator_id"`
		Category    string `json:"category"`
		Description string `json:"description"`
		Evidence    string `json:"evidence"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	disp, err := s.disputeResolver.InitiateDispute(r.Context(), req.TradeID, req.InitiatorID,
		req.Category, req.Description, req.Evidence)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(disp)
}

func (s *Server) getDispute(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	disputeID := vars["id"]

	// In production: fetch from DB
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"dispute_id": disputeID})
}

func (s *Server) resolveDispute(w http.ResponseWriter, r *http.Request) {
	// Placeholder for manual dispute resolution
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "dispute resolution queued"})
}

// Background workers

func (s *Server) startDisputeProcessor() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		if err := s.disputeResolver.ProcessDisputeQueue(ctx); err != nil {
			log.Printf("Error processing dispute queue: %v", err)
		}
		cancel()
	}
}

func (s *Server) startHTLCMonitor() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		log.Println("HTLC monitor running...")
		// In production: check for expired HTLCs and timeout transactions
	}
}
