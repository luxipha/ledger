package ile

import (
	"sync"
)

// Metrics interface for ILE Platform monitoring
// This is a placeholder implementation. In production, integrate with
// Prometheus or your preferred metrics system.
type MetricsCollector interface {
	RecordTransfer(txType, currency, status string, amount float64)
	RecordAPIRequest(method, endpoint, status string, duration float64)
	RecordWebhook(eventType, status string)
	RecordTransactionError(errorType, txType string)
	RecordAuthError(errorType string)
	UpdateUserBalance(currency string, balance float64)
	UpdateActiveUsers(count float64)
}

// DefaultMetricsCollector is a no-op implementation
type DefaultMetricsCollector struct {
	mu                 sync.RWMutex
	transferCounts     map[string]int64
	apiRequestCounts   map[string]int64
	webhookCounts      map[string]int64
	transactionErrors  map[string]int64
	authErrors         map[string]int64
}

// NewDefaultMetricsCollector creates a new default metrics collector
func NewDefaultMetricsCollector() *DefaultMetricsCollector {
	return &DefaultMetricsCollector{
		transferCounts:    make(map[string]int64),
		apiRequestCounts:  make(map[string]int64),
		webhookCounts:     make(map[string]int64),
		transactionErrors: make(map[string]int64),
		authErrors:        make(map[string]int64),
	}
}

func (m *DefaultMetricsCollector) RecordTransfer(txType, currency, status string, amount float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := txType + ":" + currency + ":" + status
	m.transferCounts[key]++
}

func (m *DefaultMetricsCollector) RecordAPIRequest(method, endpoint, status string, duration float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := method + ":" + endpoint + ":" + status
	m.apiRequestCounts[key]++
}

func (m *DefaultMetricsCollector) RecordWebhook(eventType, status string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := eventType + ":" + status
	m.webhookCounts[key]++
}

func (m *DefaultMetricsCollector) RecordTransactionError(errorType, txType string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := errorType + ":" + txType
	m.transactionErrors[key]++
}

func (m *DefaultMetricsCollector) RecordAuthError(errorType string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.authErrors[errorType]++
}

func (m *DefaultMetricsCollector) UpdateUserBalance(currency string, balance float64) {
	// No-op in default implementation
}

func (m *DefaultMetricsCollector) UpdateActiveUsers(count float64) {
	// No-op in default implementation
}

// GetStats returns current metrics stats (useful for debugging)
func (m *DefaultMetricsCollector) GetStats() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return map[string]interface{}{
		"transfer_counts":    copyMap(m.transferCounts),
		"api_request_counts": copyMap(m.apiRequestCounts),
		"webhook_counts":     copyMap(m.webhookCounts),
		"transaction_errors": copyMap(m.transactionErrors),
		"auth_errors":        copyMap(m.authErrors),
	}
}

func copyMap(src map[string]int64) map[string]int64 {
	dst := make(map[string]int64, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

// Global metrics collector instance
var globalMetrics MetricsCollector = NewDefaultMetricsCollector()

// Convenience functions for recording metrics using the global collector

// RecordTransfer records a transfer metric
func RecordTransfer(txType, currency, status string, amount float64) {
	globalMetrics.RecordTransfer(txType, currency, status, amount)
}

// RecordAPIRequest records an API request metric
func RecordAPIRequest(method, endpoint, status string, duration float64) {
	globalMetrics.RecordAPIRequest(method, endpoint, status, duration)
}

// RecordWebhook records a webhook metric
func RecordWebhook(eventType, status string) {
	globalMetrics.RecordWebhook(eventType, status)
}

// RecordTransactionError records a transaction error metric
func RecordTransactionError(errorType, txType string) {
	globalMetrics.RecordTransactionError(errorType, txType)
}

// RecordAuthError records an authentication error metric
func RecordAuthError(errorType string) {
	globalMetrics.RecordAuthError(errorType)
}

// UpdateUserBalance updates the user balance metric
func UpdateUserBalance(currency string, balance float64) {
	globalMetrics.UpdateUserBalance(currency, balance)
}

// UpdateActiveUsers updates the active users metric
func UpdateActiveUsers(count float64) {
	globalMetrics.UpdateActiveUsers(count)
}

// SetMetricsCollector sets a custom metrics collector
func SetMetricsCollector(collector MetricsCollector) {
	globalMetrics = collector
}
