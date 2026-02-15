package dispute

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/satsinaction/escrow-platform/config"
	"github.com/satsinaction/escrow-platform/pkg/models"
	"gorm.io/gorm"
)

// DisputeResolver handles automated and manual dispute resolution
type DisputeResolver struct {
	db     *gorm.DB
	config *config.Config
}

// NewDisputeResolver creates a new dispute resolver
func NewDisputeResolver(db *gorm.DB, cfg *config.Config) *DisputeResolver {
	return &DisputeResolver{
		db:     db,
		config: cfg,
	}
}

// InitiateDispute creates a new dispute for a contested trade
func (dr *DisputeResolver) InitiateDispute(ctx context.Context, tradeID, initiatorID, category, description, evidence string) (*models.Dispute, error) {
	trade := &models.Trade{}
	
	if err := dr.db.First(trade, "id = ?", tradeID).Error; err != nil {
		return nil, fmt.Errorf("trade not found: %w", err)
	}

	dispute := &models.Dispute{
		ID:          uuid.New().String(),
		TradeID:     tradeID,
		InitiatorID: initiatorID,
		Category:    category,
		Description: description,
		Evidence:    evidence,
		Status:      "open",
		CreatedAt:   time.Now(),
	}

	if err := dr.db.Create(dispute).Error; err != nil {
		return nil, fmt.Errorf("failed to create dispute: %w", err)
	}

	// Update trade status
	if err := dr.db.Model(trade).Update("status", "disputed").Error; err != nil {
		return nil, fmt.Errorf("failed to update trade status: %w", err)
	}

	log.Printf("Dispute initiated for trade %s: %s", tradeID, category)

	return dispute, nil
}

// AutoResolveDispute applies automated logic to resolve disputes
// Returns true if dispute was auto-resolved, false if escalation needed
func (dr *DisputeResolver) AutoResolveDispute(ctx context.Context, dispute *models.Dispute) (bool, error) {
	trade := &models.Trade{}
	buyer := &models.User{}
	seller := &models.User{}

	if err := dr.db.First(trade, "id = ?", dispute.TradeID).Error; err != nil {
		return false, fmt.Errorf("trade not found: %w", err)
	}

	if err := dr.db.First(buyer, "id = ?", trade.BuyerID).Error; err != nil {
		return false, fmt.Errorf("buyer not found: %w", err)
	}

	if err := dr.db.First(seller, "id = ?", trade.SellerID).Error; err != nil {
		return false, fmt.Errorf("seller not found: %w", err)
	}

	// Auto-resolution logic based on dispute category
	switch dispute.Category {
	case "buyer_no_fiat":
		// Buyer claims payment was sent but seller says no fiat received
		return dr.resolveBuyerNoFiat(dispute, trade, buyer, seller)

	case "seller_no_btc":
		// Seller claims fiat was sent but buyer says no BTC received
		return dr.resolveSellerNoBTC(dispute, trade, buyer, seller)

	case "fiat_reversed":
		// Fiat payment was reversed by buyer's bank (chargeback)
		return dr.resolveFiatReversed(dispute, trade, buyer, seller)

	case "htlc_timeout":
		// HTLC expired without settlement
		return dr.resolveHTLCTimeout(dispute, trade, buyer, seller)

	default:
		// Unknown category, escalate
		log.Printf("Unknown dispute category: %s, escalating", dispute.Category)
		return false, nil
	}
}

// resolveBuyerNoFiat handles disputes where buyer claims fiat sent but seller disagrees
func (dr *DisputeResolver) resolveBuyerNoFiat(dispute *models.Dispute, trade *models.Trade, buyer, seller *models.User) (bool, error) {
	// Check: Did fiat payment actually complete (webhook confirmed)?
	if trade.FiatConfirmedTime != nil {
		// Payment was confirmed, release to buyer
		return dr.resolveFinal(dispute, trade, "refund_buyer", "Fiat payment confirmed in system records")
	}

	// Check: Is buyer's trust level high (gold) and recent history clean?
	if buyer.TrustLevel == "gold" && buyer.SuccessRate > 0.95 && dispute.InitiatorID == buyer.ID {
		// High-trust buyer, auto-refund
		return dr.resolveFinal(dispute, trade, "refund_buyer", "High-trust buyer, auto-approved refund")
	}

	// Check: Is seller a repeat offender with low success rate?
	if seller.SuccessRate < 0.8 && seller.DisputeCount > 3 {
		// Seller has pattern of disputes, favor buyer
		return dr.resolveFinal(dispute, trade, "refund_buyer", "Seller dispute pattern detected")
	}

	// Default: Escalate to manual review
	log.Printf("Dispute %s cannot be auto-resolved, escalating", dispute.ID)
	return false, nil
}

// resolveSellerNoBTC handles disputes where seller claims fiat sent but buyer disagrees
func (dr *DisputeResolver) resolveSellerNoBTC(dispute *models.Dispute, trade *models.Trade, buyer, seller *models.User) (bool, error) {
	// Check: Is HTLC locked but preimage not revealed?
	if trade.InvoiceHash != "" && trade.HTLCSettledTime == nil {
		// HTLC is pending, means buyer never received payment yet
		// Check if HTLC has expired
		if time.Now().After(trade.HTLCExpiryTime) {
			// HTLC expired, buyer should be refunded
			return dr.resolveFinal(dispute, trade, "refund_buyer", "HTLC expired, buyer refunded")
		}
		// HTLC still valid, wait for settle/timeout
		return false, nil
	}

	// Check: Did buyer confirm receipt on-chain?
	if trade.HTLCSettledTime != nil {
		// BTC was transferred, seller's claim is false
		return dr.resolveFinal(dispute, trade, "release_seller", "HTLC settled, BTC transferred to buyer")
	}

	// Check: Is seller's trust level high and recent history clean?
	if seller.TrustLevel == "gold" && seller.SuccessRate > 0.95 && dispute.InitiatorID == seller.ID {
		// High-trust seller, auto-release
		return dr.resolveFinal(dispute, trade, "release_seller", "High-trust seller, auto-approved release")
	}

	// Default: Escalate
	return false, nil
}

// resolveFiatReversed handles chargebacks or payment reversals
func (dr *DisputeResolver) resolveFiatReversed(dispute *models.Dispute, trade *models.Trade, buyer, seller *models.User) (bool, error) {
	// Chargeback/reversal is a buyer-side risk in P2P
	// Automated response: Refund buyer's BTC if possible, penalize buyer reputation

	if trade.HTLCSettledTime == nil {
		// BTC not transferred yet, safe refund
		return dr.resolveFinal(dispute, trade, "refund_buyer", "Fiat reversed before BTC transferred")
	}

	// BTC already transferred: This is a loss for the platform
	// Mark as unresolvable, flag for manual investigation
	log.Printf("Chargeback after BTC transfer: Trade %s, unresolvable", trade.ID)

	return dr.escalateDispute(dispute, "chargeback_after_settlement", "Chargeback received after BTC transferred. Requires manual investigation and potential seller compensation.")
}

// resolveHTLCTimeout handles expired HTLC settlements
func (dr *DisputeResolver) resolveHTLCTimeout(dispute *models.Dispute, trade *models.Trade, buyer, seller *models.User) (bool, error) {
	// HTLC timeout = buyer never received payment
	// Auto-refund
	return dr.resolveFinal(dispute, trade, "refund_buyer", "HTLC timeout, automatic refund issued")
}

// resolveFinal updates dispute to resolved state
func (dr *DisputeResolver) resolveFinal(dispute *models.Dispute, trade *models.Trade, resolutionType, note string) (bool, error) {
	now := time.Now()

	updates := map[string]interface{}{
		"status":            "resolved",
		"resolution_type":   resolutionType,
		"resolver_note":     note,
		"resolved_time":     now,
	}

	if err := dr.db.Model(dispute).Updates(updates).Error; err != nil {
		return false, fmt.Errorf("failed to update dispute: %w", err)
	}

	// Update trade status based on resolution
	var tradeStatus string
	switch resolutionType {
	case "refund_buyer":
		tradeStatus = "refunded"
	case "release_seller":
		tradeStatus = "settled"
	case "split":
		tradeStatus = "split_settled"
	}

	if err := dr.db.Model(trade).Update("status", tradeStatus).Error; err != nil {
		return false, fmt.Errorf("failed to update trade: %w", err)
	}

	// Update user reputation based on dispute outcome
	if resolutionType == "refund_buyer" {
		// Seller reputation decreases (failed to deliver)
		if err := dr.updateUserReputation(trade.SellerID, -1); err != nil {
			log.Printf("Warning: failed to update seller reputation: %v", err)
		}
	} else if resolutionType == "release_seller" {
		// Buyer reputation decreases (falsely accused seller)
		if err := dr.updateUserReputation(trade.BuyerID, -1); err != nil {
			log.Printf("Warning: failed to update buyer reputation: %v", err)
		}
	}

	log.Printf("Dispute %s resolved: %s", dispute.ID, resolutionType)

	return true, nil
}

// escalateDispute marks dispute for manual review
func (dr *DisputeResolver) escalateDispute(dispute *models.Dispute, escalationReason, escalationNote string) (bool, error) {
	updates := map[string]interface{}{
		"status":            "escalated",
		"resolver_note":     escalationNote,
	}

	if err := dr.db.Model(dispute).Updates(updates).Error; err != nil {
		return false, fmt.Errorf("failed to escalate dispute: %w", err)
	}

	log.Printf("Dispute %s escalated: %s", dispute.ID, escalationReason)

	return false, nil
}

// updateUserReputation adjusts user's success/dispute counts based on outcome
func (dr *DisputeResolver) updateUserReputation(userID string, adjustment int) error {
	user := &models.User{}

	if err := dr.db.First(user, "id = ?", userID).Error; err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	if adjustment < 0 {
		user.DisputeCount++
	} else {
		user.SuccessCount++
	}

	user.TradeCount++
	user.ComputeTrustLevel()

	if err := dr.db.Save(user).Error; err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	log.Printf("User %s reputation updated: success=%d, disputes=%d, trust=%s", 
		userID, user.SuccessCount, user.DisputeCount, user.TrustLevel)

	return nil
}

// ProcessDisputeQueue periodically processes open disputes
func (dr *DisputeResolver) ProcessDisputeQueue(ctx context.Context) error {
	disputes := []*models.Dispute{}

	// Fetch all open disputes
	if err := dr.db.Where("status = ?", "open").Find(&disputes).Error; err != nil {
		return fmt.Errorf("failed to fetch disputes: %w", err)
	}

	for _, dispute := range disputes {
		resolved, err := dr.AutoResolveDispute(ctx, dispute)
		if err != nil {
			log.Printf("Error resolving dispute %s: %v", dispute.ID, err)
			continue
		}

		if !resolved {
			log.Printf("Dispute %s requires manual review", dispute.ID)
		}
	}

	log.Printf("Processed %d disputes from queue", len(disputes))

	return nil
}
