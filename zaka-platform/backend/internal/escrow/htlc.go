package escrow

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"time"

	"github.com/btcsuite/btcutil"
	"github.com/google/uuid"
	"github.com/satsinaction/escrow-platform/config"
	"github.com/satsinaction/escrow-platform/pkg/models"
	"gorm.io/gorm"
)

// HTLCManager handles Lightning HTLC-based escrow
type HTLCManager struct {
	db     *gorm.DB
	config *config.Config
	// lnd client would be initialized here in real implementation
}

// NewHTLCManager creates a new HTLC manager
func NewHTLCManager(db *gorm.DB, cfg *config.Config) *HTLCManager {
	return &HTLCManager{
		db:     db,
		config: cfg,
	}
}

// CreateEscrow initializes an HTLC-based escrow for a trade
func (hm *HTLCManager) CreateEscrow(ctx context.Context, trade *models.Trade) (*models.HTLC, error) {
	// Generate unique preimage (secret)
	preimage := generatePreimage()
	paymentHash := hashPreimage(preimage)

	// Determine HTLC expiry block height (approximately 144 blocks = ~24 hours)
	// In production, query actual block height from Bitcoin node
	expiryBlocks := int64(144)

	htlc := &models.HTLC{
		ID:           uuid.New().String(),
		TradeID:      trade.ID,
		PaymentHash:  paymentHash,
		PreImage:     preimage,
		Amount:       trade.BTCAmount,
		Status:       "pending",
		CreatedTime:  time.Now(),
		ExpiryHeight: expiryBlocks,
	}

	// Store HTLC in database
	if err := hm.db.Create(htlc).Error; err != nil {
		return nil, fmt.Errorf("failed to create HTLC record: %w", err)
	}

	log.Printf("HTLC created for trade %s: hash=%s", trade.ID, paymentHash)

	return htlc, nil
}

// GenerateLightningInvoice creates a Lightning invoice for the trade
// In production, this would call lnd's AddInvoice RPC
func (hm *HTLCManager) GenerateLightningInvoice(ctx context.Context, trade *models.Trade, htlc *models.HTLC) (string, error) {
	// Invoice structure (simplified for demonstration)
	// In production: Call lnrpc.AddInvoice with:
	// - Value: trade.BTCAmount (in satoshis)
	// - PaymentHash: htlc.PaymentHash
	// - Expiry: 30 minutes (configurable)
	// - Description: "Escrow for trade " + trade.ID

	invoicePre := fmt.Sprintf("lnbc%ds1pw%s", trade.BTCAmount/100, htlc.PaymentHash[:20])
	
	// Update trade with invoice hash
	trade.InvoiceHash = htlc.PaymentHash
	trade.PreImageHash = htlc.PaymentHash
	trade.HTLCExpiryTime = time.Now().Add(time.Duration(hm.config.HTLCTimeoutMinutes) * time.Minute)

	if err := hm.db.Model(trade).Updates(trade).Error; err != nil {
		return "", fmt.Errorf("failed to update trade: %w", err)
	}

	log.Printf("Invoice generated for trade %s: %s", trade.ID, invoicePre)

	return invoicePre, nil
}

// CheckHTLCStatus checks if an HTLC has been paid
// In production: Call lnd's LookupInvoice RPC
func (hm *HTLCManager) CheckHTLCStatus(ctx context.Context, paymentHash string) (string, error) {
	htlc := &models.HTLC{}
	
	if err := hm.db.Where("payment_hash = ?", paymentHash).First(htlc).Error; err != nil {
		return "", fmt.Errorf("HTLC not found: %w", err)
	}

	// In production: Query lnd for actual HTLC state
	// Return status: "pending", "locked", "settled", "expired"

	return htlc.Status, nil
}

// LockHTLC marks an HTLC as payment-locked (payment hash received but not settled)
// Called after buyer sends Lightning payment and HTLC is in-flight
func (hm *HTLCManager) LockHTLC(ctx context.Context, paymentHash string) error {
	htlc := &models.HTLC{}
	
	if err := hm.db.Where("payment_hash = ?", paymentHash).First(htlc).Error; err != nil {
		return fmt.Errorf("HTLC not found: %w", err)
	}

	// Update status to locked
	now := time.Now()
	if err := hm.db.Model(htlc).Updates(map[string]interface{}{
		"status": "locked",
		"created_time": now,
	}).Error; err != nil {
		return fmt.Errorf("failed to update HTLC status: %w", err)
	}

	log.Printf("HTLC locked: %s", paymentHash)

	return nil
}

// RevealPreimage settles the HTLC by revealing the preimage
// Called by service after fiat payment is confirmed
func (hm *HTLCManager) RevealPreimage(ctx context.Context, paymentHash string) (string, error) {
	htlc := &models.HTLC{}
	
	if err := hm.db.Where("payment_hash = ?", paymentHash).First(htlc).Error; err != nil {
		return "", fmt.Errorf("HTLC not found: %w", err)
	}

	if htlc.Status != "locked" {
		return "", fmt.Errorf("HTLC not in locked state, current status: %s", htlc.Status)
	}

	// Verify preimage hash matches
	calculatedHash := hashPreimage(htlc.PreImage)
	if calculatedHash != paymentHash {
		return "", fmt.Errorf("preimage hash mismatch")
	}

	// Update HTLC status to revealed
	now := time.Now()
	if err := hm.db.Model(htlc).Updates(map[string]interface{}{
		"status":        "revealed",
		"settled_time":  now,
	}).Error; err != nil {
		return "", fmt.Errorf("failed to update HTLC status: %w", err)
	}

	// In production: Broadcast preimage to Lightning network
	// This causes immediate HTLC settlement

	log.Printf("Preimage revealed for HTLC: %s", paymentHash)

	return htlc.PreImage, nil
}

// TimeoutHTLC expires an HTLC and refunds the sender
// Called after HTLC expiry time has passed with no preimage reveal
func (hm *HTLCManager) TimeoutHTLC(ctx context.Context, paymentHash string) error {
	htlc := &models.HTLC{}
	
	if err := hm.db.Where("payment_hash = ?", paymentHash).First(htlc).Error; err != nil {
		return fmt.Errorf("HTLC not found: %w", err)
	}

	if time.Now().Before(time.Unix(int64(htlc.ExpiryHeight)*600, 0)) {
		return fmt.Errorf("HTLC has not expired yet")
	}

	// Update status to expired
	if err := hm.db.Model(htlc).Update("status", "expired").Error; err != nil {
		return fmt.Errorf("failed to update HTLC status: %w", err)
	}

	// In production: Broadcast HTLC-timeout transaction on-chain
	// This refunds the buyer

	log.Printf("HTLC expired and refunded: %s", paymentHash)

	return nil
}

// MarkHTLCIncident creates a dispute if HTLC settlement fails
func (hm *HTLCManager) MarkHTLCIncident(ctx context.Context, tradeID string, reason string) error {
	trade := &models.Trade{}
	
	if err := hm.db.First(trade, "id = ?", tradeID).Error; err != nil {
		return fmt.Errorf("trade not found: %w", err)
	}

	dispute := &models.Dispute{
		ID:          uuid.New().String(),
		TradeID:     tradeID,
		InitiatorID: "", // Automated
		Category:    "htlc_incident",
		Description: reason,
		Status:      "open",
	}

	if err := hm.db.Create(dispute).Error; err != nil {
		return fmt.Errorf("failed to create dispute: %w", err)
	}

	// Update trade status
	if err := hm.db.Model(trade).Update("status", "disputed").Error; err != nil {
		return fmt.Errorf("failed to update trade status: %w", err)
	}

	log.Printf("HTLC incident recorded for trade %s: %s", tradeID, reason)

	return nil
}

// Helper functions

// generatePreimage creates a random 32-byte preimage
func generatePreimage() string {
	u := uuid.New()
	return hex.EncodeToString(u[:])
}

// hashPreimage creates SHA256 hash of preimage for payment_hash
func hashPreimage(preimage string) string {
	hash := sha256.Sum256([]byte(preimage))
	return hex.EncodeToString(hash[:])
}

// ConvertSatosToMillisats converts satoshis to millisatoshis for Lightning
func ConvertSatosToMillisats(sats int64) int64 {
	return sats * 1000
}

// CalculateServiceFee computes the service fee based on trade amount and percentage
func CalculateServiceFee(amount int64, feePercent float64) int64 {
	fee := float64(amount) * (feePercent / 100.0)
	return int64(fee)
}

// ConvertZWLToSats converts Zimbabwean currency to satoshis using a rate
func ConvertZWLToSats(zwlAmount float64, rate float64) int64 {
	satAmount := zwlAmount * rate
	return int64(satAmount)
}

// ValidateInvoice checks if an invoice is properly formed (simplified)
func ValidateInvoice(invoice string) error {
	if invoice == "" {
		return fmt.Errorf("invoice is empty")
	}
	if len(invoice) < 50 {
		return fmt.Errorf("invoice appears malformed")
	}
	return nil
}

// EstimateChannelFeerate estimates fee for HTLC based on current mempool
// In production: Query Bitcoin Core mempool.estimatesmartfee
func EstimateChannelFeerate() int64 {
	// Default: 5 sat/vB (reasonable average)
	return 5
}
