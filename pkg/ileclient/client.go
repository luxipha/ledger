package ileclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	defaultTimeout = 30 * time.Second
	apiVersion     = "v2"
)

// Client is the ILE Platform Formance Ledger client
type Client struct {
	baseURL    string
	ledgerName string
	apiKey     string
	httpClient *http.Client
}

// NewClient creates a new ILE client
func NewClient(baseURL, ledgerName, apiKey string) *Client {
	return &Client{
		baseURL:    baseURL,
		ledgerName: ledgerName,
		apiKey:     apiKey,
		httpClient: &http.Client{
			Timeout: defaultTimeout,
		},
	}
}

// WithHTTPClient sets a custom HTTP client
func (c *Client) WithHTTPClient(httpClient *http.Client) *Client {
	c.httpClient = httpClient
	return c
}

// BalanceResponse represents a balance query response
type BalanceResponse struct {
	UserID   string `json:"user_id"`
	Currency string `json:"currency"`
	Balance  string `json:"balance"`
	Account  string `json:"account"`
}

// BalancesResponse represents a multi-currency balance response
type BalancesResponse struct {
	UserID   string            `json:"user_id"`
	Account  string            `json:"account"`
	Balances map[string]string `json:"balances"`
}

// TransactionResponse represents a transaction response
type TransactionResponse struct {
	Data map[string]interface{} `json:"data"`
}

// GetUserBalance retrieves the balance for a specific user and currency
func (c *Client) GetUserBalance(ctx context.Context, userID, currency string) (*BalanceResponse, error) {
	path := fmt.Sprintf("/%s/%s/ile/users/%s/balance/%s", apiVersion, c.ledgerName, userID, currency)

	var response struct {
		Data BalanceResponse `json:"data"`
	}

	if err := c.doRequest(ctx, http.MethodGet, path, nil, &response); err != nil {
		return nil, err
	}

	return &response.Data, nil
}

// GetUserBalances retrieves all balances for a user
func (c *Client) GetUserBalances(ctx context.Context, userID string) (*BalancesResponse, error) {
	path := fmt.Sprintf("/%s/%s/ile/users/%s/balances", apiVersion, c.ledgerName, userID)

	var response struct {
		Data BalancesResponse `json:"data"`
	}

	if err := c.doRequest(ctx, http.MethodGet, path, nil, &response); err != nil {
		return nil, err
	}

	return &response.Data, nil
}

// CreditUserRequest represents a credit user request
type CreditUserRequest struct {
	Amount    string                 `json:"amount"`
	Currency  string                 `json:"currency"`
	Type      string                 `json:"type"`
	Provider  string                 `json:"provider"`
	Reference string                 `json:"reference"`
	Metadata  map[string]interface{} `json:"metadata"`
}

// CreditUser credits a user's account
func (c *Client) CreditUser(ctx context.Context, userID string, req CreditUserRequest) (*TransactionResponse, error) {
	path := fmt.Sprintf("/%s/%s/ile/users/%s/credit", apiVersion, c.ledgerName, userID)

	var response struct {
		Data map[string]interface{} `json:"data"`
	}

	if err := c.doRequest(ctx, http.MethodPost, path, req, &response); err != nil {
		return nil, err
	}

	return &TransactionResponse{Data: response.Data}, nil
}

// DebitUserRequest represents a debit user request
type DebitUserRequest struct {
	Amount      string                 `json:"amount"`
	Currency    string                 `json:"currency"`
	Type        string                 `json:"type"`
	Destination string                 `json:"destination"`
	Reference   string                 `json:"reference"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// DebitUser debits a user's account
func (c *Client) DebitUser(ctx context.Context, userID string, req DebitUserRequest) (*TransactionResponse, error) {
	path := fmt.Sprintf("/%s/%s/ile/users/%s/debit", apiVersion, c.ledgerName, userID)

	var response struct {
		Data map[string]interface{} `json:"data"`
	}

	if err := c.doRequest(ctx, http.MethodPost, path, req, &response); err != nil {
		return nil, err
	}

	return &TransactionResponse{Data: response.Data}, nil
}

// InternalTransferRequest represents an internal transfer request
type InternalTransferRequest struct {
	FromUserID string                 `json:"from_user_id"`
	ToUserID   string                 `json:"to_user_id"`
	Amount     string                 `json:"amount"`
	Currency   string                 `json:"currency"`
	ChatID     string                 `json:"chat_id,omitempty"`
	Message    string                 `json:"message,omitempty"`
	Reference  string                 `json:"reference"`
	Metadata   map[string]interface{} `json:"metadata"`
}

// InternalTransfer performs a P2P transfer between users
func (c *Client) InternalTransfer(ctx context.Context, req InternalTransferRequest) (*TransactionResponse, error) {
	path := fmt.Sprintf("/%s/%s/ile/transfers/internal", apiVersion, c.ledgerName)

	var response struct {
		Data map[string]interface{} `json:"data"`
	}

	if err := c.doRequest(ctx, http.MethodPost, path, req, &response); err != nil {
		return nil, err
	}

	return &TransactionResponse{Data: response.Data}, nil
}

// BulkTransferRequest represents a bulk transfer request
type BulkTransferRequest struct {
	Transfers []InternalTransferRequest `json:"transfers"`
}

// BulkTransferResponse represents a bulk transfer response
type BulkTransferResponse struct {
	Total   int                      `json:"total"`
	Success int                      `json:"success"`
	Failed  int                      `json:"failed"`
	Results []map[string]interface{} `json:"results"`
}

// BulkTransfer performs multiple transfers in a batch
func (c *Client) BulkTransfer(ctx context.Context, req BulkTransferRequest) (*BulkTransferResponse, error) {
	path := fmt.Sprintf("/%s/%s/ile/transfers/bulk", apiVersion, c.ledgerName)

	var response struct {
		Data BulkTransferResponse `json:"data"`
	}

	if err := c.doRequest(ctx, http.MethodPost, path, req, &response); err != nil {
		return nil, err
	}

	return &response.Data, nil
}

// HistoryParams represents query parameters for transaction history
type HistoryParams struct {
	Limit    int
	Type     string
	Currency string
	Cursor   string
}

// HistoryResponse represents a transaction history response
type HistoryResponse struct {
	UserID  string                   `json:"user_id"`
	Account string                   `json:"account"`
	History []map[string]interface{} `json:"history"`
	Count   int                      `json:"count"`
	HasMore bool                     `json:"has_more"`
	Cursor  interface{}              `json:"cursor,omitempty"`
}

// GetTransactionHistory retrieves transaction history for a user
func (c *Client) GetTransactionHistory(ctx context.Context, userID string, params HistoryParams) (*HistoryResponse, error) {
	path := fmt.Sprintf("/%s/%s/ile/users/%s/history", apiVersion, c.ledgerName, userID)

	// Build query parameters
	query := url.Values{}
	if params.Limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", params.Limit))
	}
	if params.Type != "" {
		query.Set("type", params.Type)
	}
	if params.Currency != "" {
		query.Set("currency", params.Currency)
	}
	if params.Cursor != "" {
		query.Set("cursor", params.Cursor)
	}

	if len(query) > 0 {
		path = path + "?" + query.Encode()
	}

	var response struct {
		Data HistoryResponse `json:"data"`
	}

	if err := c.doRequest(ctx, http.MethodGet, path, nil, &response); err != nil {
		return nil, err
	}

	return &response.Data, nil
}

// doRequest performs an HTTP request
func (c *Client) doRequest(ctx context.Context, method, path string, body interface{}, result interface{}) error {
	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(data)
	}

	fullURL := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, method, fullURL, reqBody)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to perform request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("request failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	if result != nil {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}
