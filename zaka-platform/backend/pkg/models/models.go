package models

import (
	"time"

	"github.com/google/uuid"
)

// Trade represents a P2P swap between two users
type Trade struct {
	ID          string    `gorm:"primaryKey" json:"id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	ExpiresAt   time.Time `json:"expires_at"`

	// Trade participants
	BuyerID              string `json:"buyer_id"`
	SellerID             string `json:"seller_id"`
	Buyer                *User  `gorm:"foreignKey:BuyerID" json:"-"`
	Seller               *User  `gorm:"foreignKey:SellerID" json:"-"`

	// Trade amounts
	BTCAmount            int64   `json:"btc_amount_sat"` // in satoshis
	FiatAmount           float64 `json:"fiat_amount"`
	FiatCurrency         string  `json:"fiat_currency"` // ZWL, USD, etc.
	Rate                 float64 `json:"rate"`          // BTC per fiat unit
	
	// Payment method
	PaymentMethod        string `json:"payment_method"` // "ecocash", "cash_meeting"
	
	// Status
	Status               string `json:"status"` // "open", "matched", "escrow_locked", "fiat_sent", "settled", "cancelled", "disputed"

	// Lightning/HTLC details
	InvoiceHash          string `gorm:"index" json:"invoice_hash"` // payment_hash from lnd invoice
	PreImageHash         string `json:"preimage_hash"`
	HTLCExpiryTime       time.Time `json:"htlc_expiry_time"`
	HTLCSettledTime      *time.Time `json:"htlc_settled_time"`

	// Fiat confirmation
	FiatConfirmedTime    *time.Time `json:"fiat_confirmed_time"`
	FiatConfirmedBy      string     `json:"fiat_confirmed_by"` // proof (tx hash, screenshot, etc.)

	// Dispute
	DisputeID            *string `json:"dispute_id"`
	DisputeReason        string  `json:"dispute_reason"`
	DisputeResolvedTime  *time.Time `json:"dispute_resolved_time"`
	
	// Fees
	ServiceFee           int64   `json:"service_fee_sat"`
	SellerReceives       int64   `json:"seller_receives_sat"` // BTCAmount - ServiceFee
}

// User represents a P2P trader
type User struct {
	ID             string    `gorm:"primaryKey" json:"id"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	// Identity
	TelegramID     string `gorm:"uniqueIndex" json:"telegram_id"`
	DisplayName    string `json:"display_name"`
	ProfilePicURL  string `json:"profile_pic_url"`

	// Reputation
	TradeCount     int     `json:"trade_count"`
	SuccessCount   int     `json:"success_count"`
	DisputeCount   int     `json:"dispute_count"`
	SuccessRate    float64 `json:"success_rate"` // 0.0 - 1.0
	TrustLevel     string  `json:"trust_level"`  // "bronze", "silver", "gold"
	
	// Contact
	EcoCashPhone   string `json:"ecocash_phone"` // For cash meeting verification
	PreferredZone  string `json:"preferred_zone"` // Harare, Bulawayo, etc.

	// Lightning
	LNPubKey       string `json:"ln_pubkey"`     // For direct payments
	LastActiveTime time.Time `json:"last_active_time"`
	
	// Status
	IsActive       bool   `json:"is_active"`
	IsBanned       bool   `json:"is_banned"`
	BanReason      string `json:"ban_reason"`
}

// HTLC represents a Hashed Time-Locked Contract in Lightning
type HTLC struct {
	ID             string    `gorm:"primaryKey" json:"id"`
	CreatedAt      time.Time `json:"created_at"`
	
	TradeID        string `gorm:"index" json:"trade_id"`
	Trade          *Trade `gorm:"foreignKey:TradeID" json:"-"`
	
	// HTLC Parameters
	PaymentHash    string `gorm:"index" json:"payment_hash"` // H(preimage)
	PreImage       string `json:"preimage"` // secret, revealed to settle
	Amount         int64  `json:"amount_sat"`
	
	// State
	Status         string `json:"status"` // "pending", "locked", "revealed", "settled", "expired", "failed"
	CreatedTime    time.Time `json:"created_time"`
	ExpiryHeight   int64  `json:"expiry_height"`   // Bitcoin block height
	SettledTime    *time.Time `json:"settled_time"`
	
	// Channel routing
	SenderPubKey   string `json:"sender_pubkey"`
	ReceiverPubKey string `json:"receiver_pubkey"`
	
	// On-chain data (if force-closed)
	OnChainTxID    string `json:"onchain_txid"`
	SettlementPath string `json:"settlement_path"` // "cooperative", "timeout", "preimage_reveal"
}

// Dispute represents a contested trade
type Dispute struct {
	ID             string    `gorm:"primaryKey" json:"id"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	
	TradeID        string `gorm:"uniqueIndex" json:"trade_id"`
	Trade          *Trade `gorm:"foreignKey:TradeID" json:"-"`
	
	InitiatorID    string `json:"initiator_id"`
	Initiator      *User  `gorm:"foreignKey:InitiatorID" json:"-"`
	
	Category       string `json:"category"` // "buyer_no_fiat", "seller_no_btc", "fiat_reversed", "other"
	Description    string `json:"description"`
	Evidence       string `json:"evidence"` // JSON: files, messages, timestamps
	
	// Resolution
	Status         string `json:"status"` // "open", "investigating", "resolved", "escalated"
	ResolutionType string `json:"resolution_type"` // "refund_buyer", "release_seller", "split", "escalated"
	
	ResolvedTime   *time.Time `json:"resolved_time"`
	ResolverNote   string `json:"resolver_note"`
}

// NewTrade creates a new trade with unique ID
func NewTrade(buyerID, sellerID string, btcSat int64, fiatAmount float64, currency, paymentMethod string) *Trade {
	return &Trade{
		ID:           uuid.New().String(),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
		BuyerID:      buyerID,
		SellerID:     sellerID,
		BTCAmount:    btcSat,
		FiatAmount:   fiatAmount,
		FiatCurrency: currency,
		PaymentMethod: paymentMethod,
		Status:       "matched",
	}
}

// NewUser creates a new user
func NewUser(telegramID, displayName string) *User {
	return &User{
		ID:             uuid.New().String(),
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
		TelegramID:     telegramID,
		DisplayName:    displayName,
		TradeCount:     0,
		SuccessCount:   0,
		DisputeCount:   0,
		SuccessRate:    1.0, // Assume good until proven otherwise
		TrustLevel:     "bronze",
		IsActive:       true,
		IsBanned:       false,
		LastActiveTime: time.Now(),
	}
}

// ComputeTrustLevel updates the user's trust level based on trade history
func (u *User) ComputeTrustLevel() {
	if u.TradeCount == 0 {
		u.TrustLevel = "bronze"
		return
	}
	u.SuccessRate = float64(u.SuccessCount) / float64(u.TradeCount)
	
	switch {
	case u.TradeCount >= 50:
		u.TrustLevel = "gold"
	case u.TradeCount >= 10:
		u.TrustLevel = "silver"
	default:
		u.TrustLevel = "bronze"
	}
}
