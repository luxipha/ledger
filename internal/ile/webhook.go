package ile

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/formancehq/go-libs/v3/logging"
)

const (
	WebhookEventTransactionCommitted = "TRANSACTION_COMMITTED"
	WebhookEventAccountUpdated       = "ACCOUNT_UPDATED"
	WebhookEventBalanceUpdated       = "BALANCE_UPDATED"
)

// WebhookPayload represents the payload sent to ILE backend webhooks
type WebhookPayload struct {
	Type      string                 `json:"type"`
	Ledger    string                 `json:"ledger"`
	Data      map[string]interface{} `json:"data"`
	Timestamp time.Time              `json:"timestamp"`
}

// WebhookConfig holds webhook configuration
type WebhookConfig struct {
	URL            string
	Secret         string
	Timeout        time.Duration
	RetryAttempts  int
	RetryDelay     time.Duration
}

// WebhookSender handles sending webhooks to ILE backend
type WebhookSender struct {
	config     *WebhookConfig
	httpClient *http.Client
}

// NewWebhookSender creates a new webhook sender
func NewWebhookSender(config *WebhookConfig) *WebhookSender {
	if config == nil {
		config = &WebhookConfig{
			Timeout:       30 * time.Second,
			RetryAttempts: 3,
			RetryDelay:    2 * time.Second,
		}
	}

	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}

	return &WebhookSender{
		config: config,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
	}
}

// NewWebhookSenderFromEnv creates a webhook sender from environment variables
func NewWebhookSenderFromEnv() *WebhookSender {
	config := &WebhookConfig{
		URL:            os.Getenv("ILE_WEBHOOK_URL"),
		Secret:         os.Getenv("ILE_WEBHOOK_SECRET"),
		Timeout:        30 * time.Second,
		RetryAttempts:  3,
		RetryDelay:     2 * time.Second,
	}

	return NewWebhookSender(config)
}

// SendTransactionCommitted sends a webhook when a transaction is committed
func (s *WebhookSender) SendTransactionCommitted(ctx context.Context, ledgerName string, transaction interface{}) error {
	if s.config.URL == "" {
		return nil // Webhooks not configured
	}

	payload := WebhookPayload{
		Type:      WebhookEventTransactionCommitted,
		Ledger:    ledgerName,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"transaction": transaction,
		},
	}

	return s.send(ctx, payload)
}

// SendBalanceUpdated sends a webhook when a user's balance is updated
func (s *WebhookSender) SendBalanceUpdated(ctx context.Context, ledgerName, userID string, balances map[string]string) error {
	if s.config.URL == "" {
		return nil
	}

	payload := WebhookPayload{
		Type:      WebhookEventBalanceUpdated,
		Ledger:    ledgerName,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"user_id":  userID,
			"balances": balances,
		},
	}

	return s.send(ctx, payload)
}

// SendAccountUpdated sends a webhook when an account is updated
func (s *WebhookSender) SendAccountUpdated(ctx context.Context, ledgerName, accountAddress string) error {
	if s.config.URL == "" {
		return nil
	}

	payload := WebhookPayload{
		Type:      WebhookEventAccountUpdated,
		Ledger:    ledgerName,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"account": accountAddress,
		},
	}

	return s.send(ctx, payload)
}

func (s *WebhookSender) send(ctx context.Context, payload WebhookPayload) error {
	// Marshal payload
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal webhook payload: %w", err)
	}

	// Create signature if secret is configured
	var signature string
	if s.config.Secret != "" {
		signature = s.generateSignature(data)
	}

	// Retry logic
	var lastErr error
	for attempt := 0; attempt <= s.config.RetryAttempts; attempt++ {
		if attempt > 0 {
			// Wait before retrying
			select {
			case <-time.After(s.config.RetryDelay * time.Duration(attempt)):
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		err := s.sendRequest(ctx, data, signature)
		if err == nil {
			return nil
		}

		lastErr = err
		logging.FromContext(ctx).Error(fmt.Sprintf("webhook attempt %d/%d failed: %v", attempt+1, s.config.RetryAttempts+1, err))
	}

	return fmt.Errorf("webhook failed after %d attempts: %w", s.config.RetryAttempts+1, lastErr)
}

func (s *WebhookSender) sendRequest(ctx context.Context, data []byte, signature string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.config.URL, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Formance-Ledger-ILE/1.0")

	if signature != "" {
		req.Header.Set("X-Webhook-Signature", signature)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook returned non-success status: %d", resp.StatusCode)
	}

	return nil
}

func (s *WebhookSender) generateSignature(data []byte) string {
	mac := hmac.New(sha256.New, []byte(s.config.Secret))
	mac.Write(data)
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyWebhookSignature verifies a webhook signature
func VerifyWebhookSignature(secret string, data []byte, signature string) bool {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(data)
	expectedSignature := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(signature), []byte(expectedSignature))
}
