package trade

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/satsinaction/escrow-platform/pkg/models"
	"gorm.io/gorm"
)

// Service handles trade operations
type Service struct {
	db *gorm.DB
}

// NewTradeService creates a new trade service
func NewTradeService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// CreateOpenOrder creates a new buy or sell order
func (s *Service) CreateOpenOrder(ctx context.Context, userID string, btcAmount int64, fiatAmount float64, currency, paymentMethod, orderType string) (*models.Trade, error) {
	user := &models.User{}

	if err := s.db.First(user, "id = ?", userID).Error; err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	trade := &models.Trade{
		ID:               models.NewTrade("", "", 0, 0, "", "").ID,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
		ExpiresAt:        time.Now().Add(24 * time.Hour), // Orders valid for 24 hours
		BTCAmount:        btcAmount,
		FiatAmount:       fiatAmount,
		FiatCurrency:     currency,
		PaymentMethod:    paymentMethod,
		Rate:             fiatAmount / float64(btcAmount) * 100_000_000, // Convert to rate per satoshi
		Status:           "open",
	}

	// Determine if this is buy or sell order by checking who initiates
	if orderType == "sell" {
		trade.SellerID = userID
	} else {
		trade.BuyerID = userID
	}

	if err := s.db.Create(trade).Error; err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	log.Printf("Order created: %s by user %s", trade.ID, userID)

	return trade, nil
}

// ListOpenOrders retrieves all active buy/sell orders
func (s *Service) ListOpenOrders(ctx context.Context, paymentMethod, currency string, limit, offset int) ([]*models.Trade, error) {
	trades := []*models.Trade{}

	query := s.db.Where("status = ?", "open")

	if paymentMethod != "" {
		query = query.Where("payment_method = ?", paymentMethod)
	}

	if currency != "" {
		query = query.Where("fiat_currency = ?", currency)
	}

	if err := query.Limit(limit).Offset(offset).Order("created_at DESC").Find(&trades).Error; err != nil {
		return nil, fmt.Errorf("failed to list orders: %w", err)
	}

	return trades, nil
}

// MatchTrade pairs a buyer and seller, initiating the trade
func (s *Service) MatchTrade(ctx context.Context, tradeID string, counterpartyID string) (*models.Trade, error) {
	trade := &models.Trade{}

	if err := s.db.First(trade, "id = ?", tradeID).Error; err != nil {
		return nil, fmt.Errorf("trade not found: %w", err)
	}

	if trade.Status != "open" {
		return nil, fmt.Errorf("trade is not open, current status: %s", trade.Status)
	}

	// Assign counterparty
	if trade.SellerID == "" {
		trade.SellerID = counterpartyID
	} else if trade.BuyerID == "" {
		trade.BuyerID = counterpartyID
	} else {
		return nil, fmt.Errorf("trade already has both participants")
	}

	trade.Status = "matched"
	trade.UpdatedAt = time.Now()

	if err := s.db.Save(trade).Error; err != nil {
		return nil, fmt.Errorf("failed to match trade: %w", err)
	}

	log.Printf("Trade %s matched: buyer=%s, seller=%s", trade.ID, trade.BuyerID, trade.SellerID)

	return trade, nil
}

// GetTrade retrieves a trade by ID
func (s *Service) GetTrade(ctx context.Context, tradeID string) (*models.Trade, error) {
	trade := &models.Trade{}

	if err := s.db.Preload("Buyer").Preload("Seller").First(trade, "id = ?", tradeID).Error; err != nil {
		return nil, fmt.Errorf("trade not found: %w", err)
	}

	return trade, nil
}

// GetUserTrades retrieves all trades for a specific user (as buyer or seller)
func (s *Service) GetUserTrades(ctx context.Context, userID string, status string, limit, offset int) ([]*models.Trade, error) {
	trades := []*models.Trade{}

	query := s.db.Where("buyer_id = ? OR seller_id = ?", userID, userID)

	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Limit(limit).Offset(offset).Order("created_at DESC").Preload("Buyer").Preload("Seller").Find(&trades).Error; err != nil {
		return nil, fmt.Errorf("failed to get user trades: %w", err)
	}

	return trades, nil
}

// ConfirmTradeStart marks a trade as escrow-locked (Lightning payment awaiting)
func (s *Service) ConfirmTradeStart(ctx context.Context, tradeID string) (*models.Trade, error) {
	trade := &models.Trade{}

	if err := s.db.First(trade, "id = ?", tradeID).Error; err != nil {
		return nil, fmt.Errorf("trade not found: %w", err)
	}

	trade.Status = "escrow_locked"
	trade.UpdatedAt = time.Now()

	if err := s.db.Save(trade).Error; err != nil {
		return nil, fmt.Errorf("failed to update trade: %w", err)
	}

	log.Printf("Trade %s escrow locked, awaiting Lightning payment", trade.ID)

	return trade, nil
}

// ConfirmFiatPayment marks fiat as received by seller
func (s *Service) ConfirmFiatPayment(ctx context.Context, tradeID string, confirmationProof string) (*models.Trade, error) {
	trade := &models.Trade{}

	if err := s.db.First(trade, "id = ?", tradeID).Error; err != nil {
		return nil, fmt.Errorf("trade not found: %w", err)
	}

	now := time.Now()
	trade.FiatConfirmedTime = &now
	trade.FiatConfirmedBy = confirmationProof
	trade.Status = "fiat_sent"
	trade.UpdatedAt = now

	if err := s.db.Save(trade).Error; err != nil {
		return nil, fmt.Errorf("failed to confirm fiat payment: %w", err)
	}

	log.Printf("Trade %s: fiat payment confirmed by %s", trade.ID, trade.SellerID)

	return trade, nil
}

// SettleHTLC marks a trade as settled (HTLC preimage revealed)
func (s *Service) SettleHTLC(ctx context.Context, tradeID string) (*models.Trade, error) {
	trade := &models.Trade{}

	if err := s.db.First(trade, "id = ?", tradeID).Error; err != nil {
		return nil, fmt.Errorf("trade not found: %w", err)
	}

	now := time.Now()
	trade.HTLCSettledTime = &now
	trade.Status = "settled"
	trade.UpdatedAt = now

	if err := s.db.Save(trade).Error; err != nil {
		return nil, fmt.Errorf("failed to settle HTLC: %w", err)
	}

	// Update user reputation: both parties succeeded
	if err := s.updateTradeReputation(trade.BuyerID, true); err != nil {
		log.Printf("Warning: failed to update buyer reputation: %v", err)
	}
	if err := s.updateTradeReputation(trade.SellerID, true); err != nil {
		log.Printf("Warning: failed to update seller reputation: %v", err)
	}

	log.Printf("Trade %s settled via HTLC", trade.ID)

	return trade, nil
}

// CancelTrade cancels an open order or matched trade
func (s *Service) CancelTrade(ctx context.Context, tradeID string, initiatorID string) (*models.Trade, error) {
	trade := &models.Trade{}

	if err := s.db.First(trade, "id = ?", tradeID).Error; err != nil {
		return nil, fmt.Errorf("trade not found: %w", err)
	}

	// Only initiator can cancel
	if trade.BuyerID != initiatorID && trade.SellerID != initiatorID {
		return nil, fmt.Errorf("only trade participants can cancel")
	}

	// Cannot cancel if already settled or disputed
	if trade.Status == "settled" || trade.Status == "disputed" {
		return nil, fmt.Errorf("cannot cancel trade in %s status", trade.Status)
	}

	trade.Status = "cancelled"
	trade.UpdatedAt = time.Now()

	if err := s.db.Save(trade).Error; err != nil {
		return nil, fmt.Errorf("failed to cancel trade: %w", err)
	}

	log.Printf("Trade %s cancelled by %s", trade.ID, initiatorID)

	return trade, nil
}

// updateTradeReputation increments user's success metrics
func (s *Service) updateTradeReputation(userID string, success bool) error {
	user := &models.User{}

	if err := s.db.First(user, "id = ?", userID).Error; err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	user.TradeCount++
	if success {
		user.SuccessCount++
	} else {
		user.DisputeCount++
	}

	user.ComputeTrustLevel()
	user.LastActiveTime = time.Now()

	if err := s.db.Save(user).Error; err != nil {
		return fmt.Errorf("failed to update user reputation: %w", err)
	}

	return nil
}

// GetBestRates retrieves trades with best rates (for order book display)
func (s *Service) GetBestRates(ctx context.Context, currency string) (map[string]interface{}, error) {
	type RateInfo struct {
		BestBuyRate  float64
		BestSellRate float64
		AvgRate      float64
	}

	rates := &RateInfo{}

	// Best buy rate (buyer willing to pay highest for BTC)
	s.db.Model(&models.Trade{}).
		Where("status = ? AND fiat_currency = ?", "open", currency).
		Select("MAX(rate) as best_buy_rate").
		Scan(&rates.BestBuyRate)

	// Best sell rate (seller willing to accept lowest)
	s.db.Model(&models.Trade{}).
		Where("status = ? AND fiat_currency = ?", "open", currency).
		Select("MIN(rate) as best_sell_rate").
		Scan(&rates.BestSellRate)

	// Average rate
	s.db.Model(&models.Trade{}).
		Where("status = ? AND fiat_currency = ?", "settled", currency).
		Select("AVG(rate) as avg_rate").
		Scan(&rates.AvgRate)

	return map[string]interface{}{
		"best_buy_rate":  rates.BestBuyRate,
		"best_sell_rate": rates.BestSellRate,
		"avg_rate":       rates.AvgRate,
	}, nil
}

// GetMarketStats retrieves overall market statistics
func (s *Service) GetMarketStats(ctx context.Context) (map[string]interface{}, error) {
	var (
		openTrades    int64
		totalVolume   int64
		successTrades int64
		activePlayers int64
	)

	s.db.Model(&models.Trade{}).Where("status = ?", "open").Count(&openTrades)
	s.db.Model(&models.Trade{}).Where("status = ?", "settled").Select("COUNT(*), SUM(btc_amount)").Scan(&successTrades, &totalVolume)
	s.db.Model(&models.User{}).Where("is_active = ? AND is_banned = ?", true, false).Count(&activePlayers)

	return map[string]interface{}{
		"open_trades":    openTrades,
		"settled_trades": successTrades,
		"total_volume_sat": totalVolume,
		"active_players": activePlayers,
	}, nil
}
