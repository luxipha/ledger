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
)

// InternalTransferRequest represents a P2P transfer between users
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

// BulkTransferRequest represents a batch of transfers
type BulkTransferRequest struct {
	Transfers []InternalTransferRequest `json:"transfers"`
}

// internalTransfer handles P2P transfers between users
// POST /{ledger}/ile/transfers/internal
func internalTransfer(w http.ResponseWriter, r *http.Request) {
	common.WithBody(w, r, func(req InternalTransferRequest) {
		// Validate request
		if req.FromUserID == "" {
			api.BadRequest(w, common.ErrValidation, fmt.Errorf("from_user_id is required"))
			return
		}
		if req.ToUserID == "" {
			api.BadRequest(w, common.ErrValidation, fmt.Errorf("to_user_id is required"))
			return
		}
		if req.FromUserID == req.ToUserID {
			api.BadRequest(w, common.ErrValidation, fmt.Errorf("cannot transfer to yourself"))
			return
		}

		accountService := ile.NewAccountService()
		validator := ile.NewTransactionValidator(accountService)

		// Validate currency
		if err := validator.ValidateCurrency(req.Currency); err != nil {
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
		if err := validator.ValidateAmount(amount, req.Currency, ile.TransactionTypeP2PSend); err != nil {
			api.BadRequest(w, common.ErrValidation, err)
			return
		}

		// Get account addresses
		fromAccount := accountService.GetUserAccount(req.FromUserID)
		toAccount := accountService.GetUserAccount(req.ToUserID)

		// Validate posting
		if err := validator.ValidatePosting(fromAccount, toAccount, req.Currency, amount); err != nil {
			api.BadRequest(w, common.ErrValidation, err)
			return
		}

		// Create metadata
		txMetadata := metadata.Metadata{
			"platform":     "ile",
			"type":         "p2p_transfer",
			"from_user_id": req.FromUserID,
			"to_user_id":   req.ToUserID,
			"description":  fmt.Sprintf("P2P transfer from %s to %s", req.FromUserID, req.ToUserID),
		}
		if req.ChatID != "" {
			txMetadata["chat_id"] = req.ChatID
		}
		if req.Message != "" {
			txMetadata["message"] = req.Message
		}
		for k, v := range req.Metadata {
			txMetadata[k] = v
		}

		// Create transaction
		txReq := bulking.TransactionRequest{
			Postings: ledger.Postings{
				ledger.NewPosting(fromAccount, toAccount, req.Currency, amount),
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

// bulkTransfer handles multiple transfers in a batch
// POST /{ledger}/ile/transfers/bulk
func bulkTransfer(w http.ResponseWriter, r *http.Request) {
	common.WithBody(w, r, func(req BulkTransferRequest) {
		if len(req.Transfers) == 0 {
			api.BadRequest(w, common.ErrValidation, fmt.Errorf("at least one transfer is required"))
			return
		}

		if len(req.Transfers) > 100 {
			api.BadRequest(w, common.ErrBulkSizeExceeded, fmt.Errorf("maximum 100 transfers per batch"))
			return
		}

		accountService := ile.NewAccountService()
		validator := ile.NewTransactionValidator(accountService)
		l := common.LedgerFromContext(r.Context())

		results := make([]map[string]interface{}, 0, len(req.Transfers))
		failed := 0

		for i, transfer := range req.Transfers {
			// Validate individual transfer
			if transfer.FromUserID == "" || transfer.ToUserID == "" {
				results = append(results, map[string]interface{}{
					"index":   i,
					"success": false,
					"error":   "missing user IDs",
				})
				failed++
				continue
			}

			// Validate currency
			if err := validator.ValidateCurrency(transfer.Currency); err != nil {
				results = append(results, map[string]interface{}{
					"index":   i,
					"success": false,
					"error":   err.Error(),
				})
				failed++
				continue
			}

			// Parse amount
			amount, ok := new(big.Int).SetString(transfer.Amount, 10)
			if !ok || amount.Sign() <= 0 {
				results = append(results, map[string]interface{}{
					"index":   i,
					"success": false,
					"error":   "invalid amount",
				})
				failed++
				continue
			}

			// Get accounts
			fromAccount := accountService.GetUserAccount(transfer.FromUserID)
			toAccount := accountService.GetUserAccount(transfer.ToUserID)

			// Create metadata
			txMetadata := metadata.Metadata{
				"platform":     "ile",
				"type":         "p2p_transfer",
				"from_user_id": transfer.FromUserID,
				"to_user_id":   transfer.ToUserID,
				"batch_index":  i,
			}
			for k, v := range transfer.Metadata {
				txMetadata[k] = v
			}

			// Create transaction
			txReq := bulking.TransactionRequest{
				Postings: ledger.Postings{
					ledger.NewPosting(fromAccount, toAccount, transfer.Currency, amount),
				},
				Reference: transfer.Reference,
				Metadata:  txMetadata,
				Timestamp: gotime.Time{Time: time.Now()},
			}

			createTx, err := txReq.ToCore()
			if err != nil {
				results = append(results, map[string]interface{}{
					"index":   i,
					"success": false,
					"error":   err.Error(),
				})
				failed++
				continue
			}

			// Execute transaction
			_, res, err := l.CreateTransaction(r.Context(), getCommandParameters(r, *createTx))
			if err != nil {
				results = append(results, map[string]interface{}{
					"index":   i,
					"success": false,
					"error":   err.Error(),
				})
				failed++
				continue
			}

			results = append(results, map[string]interface{}{
				"index":         i,
				"success":       true,
				"transaction_id": res.Transaction.ID,
			})
		}

		api.Ok(w, map[string]interface{}{
			"total":   len(req.Transfers),
			"success": len(req.Transfers) - failed,
			"failed":  failed,
			"results": results,
		})
	})
}
