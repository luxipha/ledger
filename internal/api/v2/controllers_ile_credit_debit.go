package v2

import (
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"time"

	"github.com/formancehq/go-libs/v3/api"
	"github.com/formancehq/go-libs/v3/metadata"
	gotime "github.com/formancehq/go-libs/v3/time"
	"github.com/formancehq/ledger/internal/api/bulking"
	"github.com/formancehq/ledger/internal/api/common"
	ledger "github.com/formancehq/ledger/internal"
	"github.com/formancehq/ledger/internal/ile"
	ledgercontroller "github.com/formancehq/ledger/internal/controller/ledger"
	ledgerstore "github.com/formancehq/ledger/internal/storage/ledger"
	"github.com/go-chi/chi/v5"
)

// CreditUserRequest represents a request to credit a user's account
type CreditUserRequest struct {
	Amount    string                 `json:"amount"`
	Currency  string                 `json:"currency"`
	Type      string                 `json:"type"`      // deposit, bonus, dividend
	Provider  string                 `json:"provider"`  // circle, flutterwave, paystack
	Reference string                 `json:"reference"`
	Metadata  map[string]interface{} `json:"metadata"`
}

// DebitUserRequest represents a request to debit a user's account
type DebitUserRequest struct {
	Amount      string                 `json:"amount"`
	Currency    string                 `json:"currency"`
	Type        string                 `json:"type"`        // withdrawal, fee
	Destination string                 `json:"destination"` // external destination or platform account
	Reference   string                 `json:"reference"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// creditUser credits a user's account from an external source
// POST /{ledger}/ile/users/{userID}/credit
func creditUser(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userID")
	if userID == "" {
		api.BadRequest(w, common.ErrValidation, fmt.Errorf("user ID is required"))
		return
	}

	common.WithBody(w, r, func(req CreditUserRequest) {
		// Validate request
		accountService := ile.NewAccountService()
		validator := ile.NewTransactionValidator(accountService)

		// Validate currency
		if err := validator.ValidateCurrency(req.Currency); err != nil {
			api.BadRequest(w, common.ErrValidation, err)
			return
		}

		// Validate transaction type
		if err := validator.ValidateTransactionType(req.Type); err != nil {
			api.BadRequest(w, common.ErrValidation, err)
			return
		}

		// Parse amount
		amount, ok := new(big.Int).SetString(req.Amount, 10)
		if !ok || amount.Sign() <= 0 {
			api.BadRequest(w, common.ErrValidation, fmt.Errorf("invalid amount: %s", req.Amount))
			return
		}

		// Validate amount
		if err := validator.ValidateAmount(amount, req.Currency, req.Type); err != nil {
			api.BadRequest(w, common.ErrValidation, err)
			return
		}

		// Get account addresses
		userAccount := accountService.GetUserAccount(userID)
		sourceAccount := accountService.GetExternalSource(req.Provider)

		// Validate posting
		if err := validator.ValidatePosting(sourceAccount, userAccount, req.Currency, amount); err != nil {
			api.BadRequest(w, common.ErrValidation, err)
			return
		}

		// Create metadata
		txMetadata := metadata.Metadata{
			"platform":    "ile",
			"type":        req.Type,
			"provider":    req.Provider,
			"user_id":     userID,
			"description": fmt.Sprintf("%s from %s", req.Type, req.Provider),
		}
		for k, v := range req.Metadata {
			txMetadata[k] = v
		}

		// Create transaction
		txReq := bulking.TransactionRequest{
			Postings: ledger.Postings{
				ledger.NewPosting(sourceAccount, userAccount, req.Currency, amount),
			},
			Reference: req.Reference,
			Metadata:  txMetadata,
			Timestamp: gotime.Time{Time: time.Now()},
		}

		createTx, err := txReq.ToCore()
		if err != nil {
			api.BadRequest(w, common.ErrValidation, err)
			return
		}

		// Execute transaction
		l := common.LedgerFromContext(r.Context())
		_, res, err := l.CreateTransaction(r.Context(), getCommandParameters(r, *createTx))
		if err != nil {
			switch {
			case errors.Is(err, &ledgercontroller.ErrInsufficientFunds{}):
				api.BadRequest(w, common.ErrInsufficientFund, err)
			case errors.Is(err, ledgerstore.ErrTransactionReferenceConflict{}):
				api.WriteErrorResponse(w, http.StatusConflict, common.ErrConflict, err)
			default:
				common.HandleCommonWriteErrors(w, r, err)
			}
			return
		}

		api.Ok(w, renderTransaction(r, res.Transaction))
	})
}

// debitUser debits a user's account to an external destination
// POST /{ledger}/ile/users/{userID}/debit
func debitUser(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userID")
	if userID == "" {
		api.BadRequest(w, common.ErrValidation, fmt.Errorf("user ID is required"))
		return
	}

	common.WithBody(w, r, func(req DebitUserRequest) {
		// Validate request
		accountService := ile.NewAccountService()
		validator := ile.NewTransactionValidator(accountService)

		// Validate currency
		if err := validator.ValidateCurrency(req.Currency); err != nil {
			api.BadRequest(w, common.ErrValidation, err)
			return
		}

		// Validate transaction type
		if err := validator.ValidateTransactionType(req.Type); err != nil {
			api.BadRequest(w, common.ErrValidation, err)
			return
		}

		// Parse amount
		amount, ok := new(big.Int).SetString(req.Amount, 10)
		if !ok || amount.Sign() <= 0 {
			api.BadRequest(w, common.ErrValidation, fmt.Errorf("invalid amount: %s", req.Amount))
			return
		}

		// Validate amount
		if err := validator.ValidateAmount(amount, req.Currency, req.Type); err != nil {
			api.BadRequest(w, common.ErrValidation, err)
			return
		}

		// Get account addresses
		userAccount := accountService.GetUserAccount(userID)
		var destAccount string
		if req.Destination != "" {
			destAccount = req.Destination
		} else {
			// Default to platform fees account
			destAccount = accountService.GetPlatformAccount("fees")
		}

		// Validate posting
		if err := validator.ValidatePosting(userAccount, destAccount, req.Currency, amount); err != nil {
			api.BadRequest(w, common.ErrValidation, err)
			return
		}

		// Create metadata
		txMetadata := metadata.Metadata{
			"platform":    "ile",
			"type":        req.Type,
			"user_id":     userID,
			"destination": destAccount,
			"description": fmt.Sprintf("%s to %s", req.Type, destAccount),
		}
		for k, v := range req.Metadata {
			txMetadata[k] = v
		}

		// Create transaction
		txReq := bulking.TransactionRequest{
			Postings: ledger.Postings{
				ledger.NewPosting(userAccount, destAccount, req.Currency, amount),
			},
			Reference: req.Reference,
			Metadata:  txMetadata,
			Timestamp: gotime.Time{Time: time.Now()},
		}

		createTx, err := txReq.ToCore()
		if err != nil {
			api.BadRequest(w, common.ErrValidation, err)
			return
		}

		// Execute transaction
		l := common.LedgerFromContext(r.Context())
		_, res, err := l.CreateTransaction(r.Context(), getCommandParameters(r, *createTx))
		if err != nil {
			switch {
			case errors.Is(err, &ledgercontroller.ErrInsufficientFunds{}):
				api.BadRequest(w, common.ErrInsufficientFund, err)
			case errors.Is(err, ledgerstore.ErrTransactionReferenceConflict{}):
				api.WriteErrorResponse(w, http.StatusConflict, common.ErrConflict, err)
			default:
				common.HandleCommonWriteErrors(w, r, err)
			}
			return
		}

		api.Ok(w, renderTransaction(r, res.Transaction))
	})
}
