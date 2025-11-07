package ile

import (
	"math/big"
	"testing"
)

func TestTransactionValidator_ValidateTransactionType(t *testing.T) {
	accountService := NewAccountService()
	validator := NewTransactionValidator(accountService)

	tests := []struct {
		name    string
		txType  string
		wantErr bool
	}{
		{
			name:    "valid deposit",
			txType:  TransactionTypeDeposit,
			wantErr: false,
		},
		{
			name:    "valid withdrawal",
			txType:  TransactionTypeWithdrawal,
			wantErr: false,
		},
		{
			name:    "valid p2p transfer",
			txType:  TransactionTypeP2PSend,
			wantErr: false,
		},
		{
			name:    "invalid type",
			txType:  "invalid_type",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.ValidateTransactionType(tt.txType)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateTransactionType() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestTransactionValidator_ValidateCurrency(t *testing.T) {
	accountService := NewAccountService()
	validator := NewTransactionValidator(accountService)

	tests := []struct {
		name     string
		currency string
		wantErr  bool
	}{
		{
			name:     "valid USDC",
			currency: "USDC",
			wantErr:  false,
		},
		{
			name:     "valid NGN",
			currency: "NGN",
			wantErr:  false,
		},
		{
			name:     "lowercase currency",
			currency: "usd",
			wantErr:  false,
		},
		{
			name:     "invalid currency",
			currency: "XXX",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.ValidateCurrency(tt.currency)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateCurrency() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestTransactionValidator_ValidateAmount(t *testing.T) {
	accountService := NewAccountService()
	validator := NewTransactionValidator(accountService)

	tests := []struct {
		name     string
		amount   *big.Int
		currency string
		txType   string
		wantErr  bool
	}{
		{
			name:     "valid USDC amount",
			amount:   big.NewInt(1000000), // $1
			currency: "USDC",
			txType:   TransactionTypeDeposit,
			wantErr:  false,
		},
		{
			name:     "amount below minimum",
			amount:   big.NewInt(100), // Less than $1
			currency: "USDC",
			txType:   TransactionTypeDeposit,
			wantErr:  true,
		},
		{
			name:     "zero amount",
			amount:   big.NewInt(0),
			currency: "USDC",
			txType:   TransactionTypeDeposit,
			wantErr:  true,
		},
		{
			name:     "negative amount",
			amount:   big.NewInt(-1000),
			currency: "USDC",
			txType:   TransactionTypeDeposit,
			wantErr:  true,
		},
		{
			name:     "withdrawal above maximum NGN",
			amount:   big.NewInt(200000000), // ₦2,000,000
			currency: "NGN",
			txType:   TransactionTypeWithdrawal,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.ValidateAmount(tt.amount, tt.currency, tt.txType)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateAmount() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestTransactionValidator_ValidatePosting(t *testing.T) {
	accountService := NewAccountService()
	validator := NewTransactionValidator(accountService)

	tests := []struct {
		name        string
		source      string
		destination string
		asset       string
		amount      *big.Int
		wantErr     bool
	}{
		{
			name:        "valid posting",
			source:      "external:circle",
			destination: "users:user123",
			asset:       "USDC",
			amount:      big.NewInt(1000000),
			wantErr:     false,
		},
		{
			name:        "same source and destination",
			source:      "users:user123",
			destination: "users:user123",
			asset:       "USDC",
			amount:      big.NewInt(1000000),
			wantErr:     true,
		},
		{
			name:        "empty source",
			source:      "",
			destination: "users:user123",
			asset:       "USDC",
			amount:      big.NewInt(1000000),
			wantErr:     true,
		},
		{
			name:        "invalid currency",
			source:      "external:circle",
			destination: "users:user123",
			asset:       "XXX",
			amount:      big.NewInt(1000000),
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.ValidatePosting(tt.source, tt.destination, tt.asset, tt.amount)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidatePosting() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestIsValidTransactionType(t *testing.T) {
	tests := []struct {
		name   string
		txType string
		want   bool
	}{
		{
			name:   "valid deposit",
			txType: TransactionTypeDeposit,
			want:   true,
		},
		{
			name:   "valid withdrawal",
			txType: TransactionTypeWithdrawal,
			want:   true,
		},
		{
			name:   "invalid type",
			txType: "invalid",
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsValidTransactionType(tt.txType)
			if got != tt.want {
				t.Errorf("IsValidTransactionType() = %v, want %v", got, tt.want)
			}
		})
	}
}
