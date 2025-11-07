package v2

import (
	"fmt"
	"math/big"
	"net/http"

	"github.com/formancehq/go-libs/v3/api"
	"github.com/formancehq/ledger/internal/api/common"
	"github.com/formancehq/ledger/internal/ile"
	"github.com/go-chi/chi/v5"
)

// getUserBalance returns the balance for a specific user and currency
// GET /{ledger}/ile/users/{userID}/balance/{currency}
func getUserBalance(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userID")
	currency := chi.URLParam(r, "currency")

	if userID == "" {
		api.BadRequest(w, common.ErrValidation, fmt.Errorf("user ID is required"))
		return
	}

	if currency == "" {
		api.BadRequest(w, common.ErrValidation, fmt.Errorf("currency is required"))
		return
	}

	// Validate currency
	accountService := ile.NewAccountService()
	validator := ile.NewTransactionValidator(accountService)
	if err := validator.ValidateCurrency(currency); err != nil {
		api.BadRequest(w, common.ErrValidation, err)
		return
	}

	// Get user account address
	accountAddress := accountService.GetUserAccount(userID)

	// Get balances from ledger
	l := common.LedgerFromContext(r.Context())
	account, err := l.GetAccount(r.Context(), accountAddress)
	if err != nil {
		// If account doesn't exist, return zero balance
		api.Ok(w, map[string]interface{}{
			"user_id":  userID,
			"currency": currency,
			"balance":  "0",
			"account":  accountAddress,
		})
		return
	}

	// Get balance for specific asset
	balance := big.NewInt(0)
	if account.Volumes != nil {
		if assetVolume, ok := account.Volumes[currency]; ok {
			balance = assetVolume.Balance()
		}
	}

	api.Ok(w, map[string]interface{}{
		"user_id":  userID,
		"currency": currency,
		"balance":  balance.String(),
		"account":  accountAddress,
	})
}

// getUserBalances returns all balances for a user across all currencies
// GET /{ledger}/ile/users/{userID}/balances
func getUserBalances(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userID")

	if userID == "" {
		api.BadRequest(w, common.ErrValidation, fmt.Errorf("user ID is required"))
		return
	}

	accountService := ile.NewAccountService()
	accountAddress := accountService.GetUserAccount(userID)

	// Get balances from ledger
	l := common.LedgerFromContext(r.Context())
	account, err := l.GetAccount(r.Context(), accountAddress)
	if err != nil {
		// If account doesn't exist, return empty balances
		api.Ok(w, map[string]interface{}{
			"user_id":  userID,
			"account":  accountAddress,
			"balances": map[string]string{},
		})
		return
	}

	// Convert balances to map
	balances := make(map[string]string)
	if account.Volumes != nil {
		for asset, volume := range account.Volumes {
			balances[asset] = volume.Balance().String()
		}
	}

	api.Ok(w, map[string]interface{}{
		"user_id":  userID,
		"account":  accountAddress,
		"balances": balances,
	})
}
