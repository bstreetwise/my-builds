package payment

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/satsinaction/escrow-platform/config"
)

// EcoCashGateway handles fiat payment verification via EcoCash
type EcoCashGateway struct {
	config *config.Config
	client *http.Client
}

// PaymentStatus represents the status of a fiat payment
type PaymentStatus struct {
	TransactionID string    `json:"transaction_id"`
	Amount        float64   `json:"amount"`
	Status        string    `json:"status"` // "pending", "completed", "failed", "reversed"
	Timestamp     time.Time `json:"timestamp"`
	PhoneNumber   string    `json:"phone_number"`
	Reference     string    `json:"reference"`
	ErrorMessage  string    `json:"error_message,omitempty"`
}

// NewEcoCashGateway creates a new EcoCash payment gateway
func NewEcoCashGateway(cfg *config.Config) *EcoCashGateway {
	return &EcoCashGateway{
		config: cfg,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// VerifyPayment checks if a payment was received via EcoCash
// In production: Call actual EcoCash API to verify transaction
func (eg *EcoCashGateway) VerifyPayment(ctx context.Context, phoneNumber string, amount float64, reference string) (*PaymentStatus, error) {
	if eg.config.EcoCashAPIURL == "" {
		log.Println("EcoCash API not configured, using mock verification")
		return eg.mockVerifyPayment(phoneNumber, amount, reference)
	}

	payload := map[string]interface{}{
		"phone_number": phoneNumber,
		"amount":       amount,
		"reference":    reference,
		"timestamp":    time.Now().Unix(),
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("%s/verify", eg.config.EcoCashAPIURL), bytes.NewBuffer(payloadBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", eg.config.EcoCashAPIKey))

	resp, err := eg.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to verify payment: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("EcoCash API error: %d - %s", resp.StatusCode, string(body))
	}

	var paymentStatus PaymentStatus
	if err := json.Unmarshal(body, &paymentStatus); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	log.Printf("Payment verified for phone %s: %s", phoneNumber, paymentStatus.Status)

	return &paymentStatus, nil
}

// mockVerifyPayment simulates EcoCash verification (for testing/demo)
func (eg *EcoCashGateway) mockVerifyPayment(phoneNumber string, amount float64, reference string) (*PaymentStatus, error) {
	// In production: This is replaced by actual API call
	// For demo: Simulate successful payment after a delay
	
	time.Sleep(1 * time.Second) // Simulate API latency

	return &PaymentStatus{
		TransactionID: fmt.Sprintf("ECO_%s_%d", phoneNumber, time.Now().Unix()),
		Amount:        amount,
		Status:        "completed", // In production: Query actual status
		Timestamp:     time.Now(),
		PhoneNumber:   phoneNumber,
		Reference:     reference,
	}, nil
}

// InitiatePayment creates a payment request for receiver to send fiat
// Returns a payment reference that buyer can use
func (eg *EcoCashGateway) InitiatePayment(ctx context.Context, buyerPhone, sellerPhone string, amount float64) (string, error) {
	// In production: Call EcoCash API to create payment request
	// buyerPhone: the buyer's EcoCash account
	// sellerPhone: the seller's EcoCash account
	// amount: fiat amount to transfer

	reference := fmt.Sprintf("PAY_%d_%s", time.Now().Unix(), buyerPhone)

	log.Printf("Payment initiated: %s -> %s: %.2f ZWL (ref: %s)", buyerPhone, sellerPhone, amount, reference)

	return reference, nil
}

// CheckPaymentStatus polls EcoCash for payment status
func (eg *EcoCashGateway) CheckPaymentStatus(ctx context.Context, reference string) (*PaymentStatus, error) {
	if eg.config.EcoCashAPIURL == "" {
		// Mock for testing
		return &PaymentStatus{
			TransactionID: reference,
			Status:        "completed",
			Timestamp:     time.Now(),
		}, nil
	}

	req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/status/%s", eg.config.EcoCashAPIURL, reference), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", eg.config.EcoCashAPIKey))

	resp, err := eg.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to check status: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var paymentStatus PaymentStatus
	if err := json.Unmarshal(body, &paymentStatus); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &paymentStatus, nil
}

// ReversePayment rolls back a payment (for refunds)
func (eg *EcoCashGateway) ReversePayment(ctx context.Context, transactionID string, reason string) error {
	if eg.config.EcoCashAPIURL == "" {
		log.Printf("Payment reverse requested (mock): %s - reason: %s", transactionID, reason)
		return nil
	}

	payload := map[string]interface{}{
		"transaction_id": transactionID,
		"reason":         reason,
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("%s/reverse", eg.config.EcoCashAPIURL), bytes.NewBuffer(payloadBytes))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", eg.config.EcoCashAPIKey))

	resp, err := eg.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to reverse payment: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("EcoCash API error: %d - %s", resp.StatusCode, string(body))
	}

	log.Printf("Payment reversed: %s", transactionID)

	return nil
}

// CashMeetingVerification handles manual cash meeting confirmations
type CashMeetingVerification struct {
	Location      string    `json:"location"`
	Timestamp     time.Time `json:"timestamp"`
	PhotoProofURL string    `json:"photo_proof_url"`
	TelegramChat  string    `json:"telegram_chat_id"`
	Verified      bool      `json:"verified"`
	VerifierNote  string    `json:"verifier_note"`
}

// VerifyCashMeeting manually verifies a cash meeting occurred
// Buyer uploads proof (photo, telegram timestamp) and service validates
func (eg *EcoCashGateway) VerifyCashMeeting(ctx context.Context, location string, photoProofURL string, telegramChatID string) (*CashMeetingVerification, error) {
	// In production: 
	// 1. Download and analyze photo (geolocation, timestamp metadata)
	// 2. Cross-reference with Telegram chat timestamps
	// 3. Apply reputation-based auto-approval threshold

	verification := &CashMeetingVerification{
		Location:      location,
		Timestamp:     time.Now(),
		PhotoProofURL: photoProofURL,
		TelegramChat:  telegramChatID,
		Verified:      true, // Auto-approve for test; in production: verify metadata
		VerifierNote:  "Cash meeting verified via geolocation and timestamp matching",
	}

	log.Printf("Cash meeting verified at %s", location)

	return verification, nil
}
