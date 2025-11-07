package ile

import (
	"errors"
	"fmt"
	"math/big"
	"strings"
)

var (
	ErrInvalidTransactionType = errors.New("invalid transaction type")
	ErrInvalidCurrency        = errors.New("invalid currency")
	ErrInvalidAmount          = errors.New("invalid amount")
	ErrAmountTooSmall         = errors.New("amount is below minimum threshold")
	ErrAmountTooLarge         = errors.New("amount exceeds maximum limit")
)

// Transaction types from ILE Platform
const (
	TransactionTypeDeposit     = "deposit"
	TransactionTypeWithdrawal  = "withdrawal"
	TransactionTypeP2PSend     = "p2p_send"
	TransactionTypeP2PReceive  = "p2p_receive"
	TransactionTypeInvestment  = "investment"
	TransactionTypeDividend    = "dividend"
	TransactionTypeFee         = "fee"
	TransactionTypeBonus       = "bonus"
	TransactionTypeSale        = "sale"
)

// Currency configurations
type CurrencyConfig struct {
	Symbol    string
	Precision int
	Name      string
	MinAmount *big.Int // Minimum amount in smallest unit
	MaxAmount *big.Int // Maximum amount in smallest unit (0 = no limit)
}

var (
	// SupportedCurrencies based on ILE Platform requirements
	SupportedCurrencies = map[string]*CurrencyConfig{
		"USDC": {
			Symbol:    "USDC",
			Precision: 6,
			Name:      "USD Coin",
			MinAmount: big.NewInt(1000000),             // $1 minimum
			MaxAmount: big.NewInt(0),                   // no max
		},
		"ETH": {
			Symbol:    "ETH",
			Precision: 18,
			Name:      "Ethereum",
			MinAmount: big.NewInt(1000000000000000),    // 0.001 ETH minimum
			MaxAmount: big.NewInt(0),                   // no max
		},
		"NGN": {
			Symbol:    "NGN",
			Precision: 2,
			Name:      "Nigerian Naira",
			MinAmount: big.NewInt(100),                 // ₦1 minimum
			MaxAmount: big.NewInt(100000000),           // ₦1,000,000 maximum for withdrawals
		},
		"USD": {
			Symbol:    "USD",
			Precision: 2,
			Name:      "US Dollar",
			MinAmount: big.NewInt(100),                 // $1 minimum
			MaxAmount: big.NewInt(0),                   // no max
		},
		"GBP": {
			Symbol:    "GBP",
			Precision: 2,
			Name:      "British Pound",
			MinAmount: big.NewInt(100),                 // £1 minimum
			MaxAmount: big.NewInt(0),                   // no max
		},
		"EUR": {
			Symbol:    "EUR",
			Precision: 2,
			Name:      "Euro",
			MinAmount: big.NewInt(100),                 // €1 minimum
			MaxAmount: big.NewInt(0),                   // no max
		},
	}

	// ValidTransactionTypes for ILE Platform
	ValidTransactionTypes = []string{
		TransactionTypeDeposit,
		TransactionTypeWithdrawal,
		TransactionTypeP2PSend,
		TransactionTypeP2PReceive,
		TransactionTypeInvestment,
		TransactionTypeDividend,
		TransactionTypeFee,
		TransactionTypeBonus,
		TransactionTypeSale,
	}
)

// TransactionValidator validates ILE platform transactions
type TransactionValidator struct {
	accountService *AccountService
}

// NewTransactionValidator creates a new transaction validator
func NewTransactionValidator(accountService *AccountService) *TransactionValidator {
	return &TransactionValidator{
		accountService: accountService,
	}
}

// ValidateTransactionType validates the transaction type
func (v *TransactionValidator) ValidateTransactionType(txType string) error {
	for _, validType := range ValidTransactionTypes {
		if txType == validType {
			return nil
		}
	}
	return fmt.Errorf("%w: %s", ErrInvalidTransactionType, txType)
}

// ValidateCurrency validates the currency code
func (v *TransactionValidator) ValidateCurrency(currency string) error {
	currency = strings.ToUpper(currency)
	if _, ok := SupportedCurrencies[currency]; !ok {
		return fmt.Errorf("%w: %s", ErrInvalidCurrency, currency)
	}
	return nil
}

// ValidateAmount validates the amount for a given currency and transaction type
func (v *TransactionValidator) ValidateAmount(amount *big.Int, currency, txType string) error {
	if amount == nil || amount.Sign() <= 0 {
		return fmt.Errorf("%w: amount must be positive", ErrInvalidAmount)
	}

	currency = strings.ToUpper(currency)
	config, ok := SupportedCurrencies[currency]
	if !ok {
		return fmt.Errorf("%w: %s", ErrInvalidCurrency, currency)
	}

	// Check minimum amount
	if config.MinAmount != nil && amount.Cmp(config.MinAmount) < 0 {
		return fmt.Errorf("%w: minimum is %s %s", ErrAmountTooSmall, config.MinAmount.String(), currency)
	}

	// Check maximum amount (only for certain transaction types)
	if txType == TransactionTypeWithdrawal && config.MaxAmount != nil && config.MaxAmount.Sign() > 0 {
		if amount.Cmp(config.MaxAmount) > 0 {
			return fmt.Errorf("%w: maximum withdrawal is %s %s", ErrAmountTooLarge, config.MaxAmount.String(), currency)
		}
	}

	return nil
}

// ValidatePosting validates a transaction posting
func (v *TransactionValidator) ValidatePosting(source, destination, asset string, amount *big.Int) error {
	// Validate currency
	if err := v.ValidateCurrency(asset); err != nil {
		return err
	}

	// Validate amount is positive
	if amount == nil || amount.Sign() <= 0 {
		return fmt.Errorf("%w: amount must be positive", ErrInvalidAmount)
	}

	// Validate source and destination are different
	if source == destination {
		return errors.New("source and destination must be different")
	}

	// Validate source is not empty
	if strings.TrimSpace(source) == "" {
		return errors.New("source account is required")
	}

	// Validate destination is not empty
	if strings.TrimSpace(destination) == "" {
		return errors.New("destination account is required")
	}

	return nil
}

// GetCurrencyConfig returns the configuration for a currency
func GetCurrencyConfig(currency string) (*CurrencyConfig, error) {
	currency = strings.ToUpper(currency)
	config, ok := SupportedCurrencies[currency]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrInvalidCurrency, currency)
	}
	return config, nil
}

// IsValidTransactionType checks if a transaction type is valid
func IsValidTransactionType(txType string) bool {
	for _, validType := range ValidTransactionTypes {
		if txType == validType {
			return true
		}
	}
	return false
}
