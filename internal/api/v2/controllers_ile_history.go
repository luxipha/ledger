package v2

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/formancehq/go-libs/v3/api"
	"github.com/formancehq/ledger/internal/api/common"
	"github.com/formancehq/ledger/internal/ile"
	ledgerstore "github.com/formancehq/ledger/internal/storage/ledger"
	"github.com/go-chi/chi/v5"
)

// getUserTransactionHistory returns transaction history for a user
// GET /{ledger}/ile/users/{userID}/history
func getUserTransactionHistory(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userID")
	if userID == "" {
		api.BadRequest(w, common.ErrValidation, fmt.Errorf("user ID is required"))
		return
	}

	accountService := ile.NewAccountService()
	accountAddress := accountService.GetUserAccount(userID)

	// Parse query parameters
	limit := 50
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
			if limit > 100 {
				limit = 100
			}
		}
	}

	// Get transaction type filter if provided
	txType := r.URL.Query().Get("type")
	if txType != "" && !ile.IsValidTransactionType(txType) {
		api.BadRequest(w, common.ErrValidation, fmt.Errorf("invalid transaction type: %s", txType))
		return
	}

	// Get currency filter if provided
	currency := r.URL.Query().Get("currency")
	if currency != "" {
		validator := ile.NewTransactionValidator(accountService)
		if err := validator.ValidateCurrency(currency); err != nil {
			api.BadRequest(w, common.ErrValidation, err)
			return
		}
	}

	// Build query options
	queryOpts := ledgerstore.NewGetTransactionsQuery(ledgerstore.PITFilterWithVolumes{})
	queryOpts = queryOpts.WithPageSize(uint64(limit))

	// Add account filter - transactions where account is source OR destination
	queryOpts = queryOpts.WithAccountFilter(accountAddress)

	// Add metadata filters if provided
	if txType != "" {
		queryOpts = queryOpts.WithMetadataFilter(map[string]string{
			"type": txType,
		})
	}

	// Get transactions
	l := common.LedgerFromContext(r.Context())
	cursor, err := l.GetTransactions(r.Context(), *queryOpts)
	if err != nil {
		common.HandleCommonPaginationErrors(w, r, err)
		return
	}

	// Format response to match ILE ledger entry structure
	history := make([]map[string]interface{}, 0)
	for _, tx := range cursor.Data {
		// Determine if user was sender or receiver
		direction := "unknown"
		counterparty := ""

		for _, posting := range tx.Postings {
			if posting.Source == accountAddress {
				direction = "debit"
				counterparty = posting.Destination
			} else if posting.Destination == accountAddress {
				direction = "credit"
				counterparty = posting.Source
			}

			// Filter by currency if specified
			if currency != "" && posting.Asset != currency {
				continue
			}

			entry := map[string]interface{}{
				"transaction_id": tx.ID,
				"type":           tx.Metadata["type"],
				"amount":         posting.Amount.String(),
				"currency":       posting.Asset,
				"direction":      direction,
				"counterparty":   counterparty,
				"timestamp":      tx.Timestamp,
				"reference":      tx.Reference,
				"description":    tx.Metadata["description"],
				"metadata":       tx.Metadata,
			}

			// Add ILE-specific metadata
			if provider, ok := tx.Metadata["provider"]; ok {
				entry["provider"] = provider
			}
			if chatID, ok := tx.Metadata["chat_id"]; ok {
				entry["chat_id"] = chatID
			}
			if message, ok := tx.Metadata["message"]; ok {
				entry["message"] = message
			}

			history = append(history, entry)
		}
	}

	response := map[string]interface{}{
		"user_id":  userID,
		"account":  accountAddress,
		"history":  history,
		"count":    len(history),
	}

	// Add cursor for pagination if available
	if cursor.HasMore {
		response["has_more"] = true
		if cursor.Next != nil {
			response["cursor"] = cursor.Next
		}
	}

	api.Ok(w, response)
}

// getUserTransactionsByType returns transactions filtered by type
// GET /{ledger}/ile/users/{userID}/history/{type}
func getUserTransactionsByType(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userID")
	txType := chi.URLParam(r, "type")

	if userID == "" {
		api.BadRequest(w, common.ErrValidation, fmt.Errorf("user ID is required"))
		return
	}

	if !ile.IsValidTransactionType(txType) {
		api.BadRequest(w, common.ErrValidation, fmt.Errorf("invalid transaction type: %s", txType))
		return
	}

	// Add type to query params and call main history handler
	q := r.URL.Query()
	q.Set("type", txType)
	r.URL.RawQuery = q.Encode()

	getUserTransactionHistory(w, r)
}
