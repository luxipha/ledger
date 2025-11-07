package ile

import (
	"time"
)

// Config holds ILE Platform integration configuration
type Config struct {
	// Platform settings
	Platform PlatformConfig `yaml:"platform" json:"platform"`

	// Account settings
	Accounts AccountsConfig `yaml:"accounts" json:"accounts"`

	// Currency settings
	Currencies []CurrencySettings `yaml:"currencies" json:"currencies"`

	// Business rules
	BusinessRules BusinessRulesConfig `yaml:"business_rules" json:"business_rules"`

	// Authentication
	Auth AuthConfig `yaml:"auth" json:"auth"`

	// Webhook settings
	Webhook WebhookSettings `yaml:"webhook" json:"webhook"`
}

// PlatformConfig holds platform-specific settings
type PlatformConfig struct {
	Name        string `yaml:"name" json:"name"`
	Environment string `yaml:"environment" json:"environment"` // development, staging, production
	Enabled     bool   `yaml:"enabled" json:"enabled"`
}

// AccountsConfig holds account configuration
type AccountsConfig struct {
	UserPrefix      string   `yaml:"user_prefix" json:"user_prefix"`
	ExternalSources []string `yaml:"external_sources" json:"external_sources"`
	Platform        struct {
		Fees     string `yaml:"fees" json:"fees"`
		Reserves string `yaml:"reserves" json:"reserves"`
	} `yaml:"platform" json:"platform"`
}

// CurrencySettings holds currency-specific settings
type CurrencySettings struct {
	Symbol    string `yaml:"symbol" json:"symbol"`
	Precision int    `yaml:"precision" json:"precision"`
	MinAmount string `yaml:"min_amount" json:"min_amount"` // In smallest unit
	MaxAmount string `yaml:"max_amount" json:"max_amount"` // In smallest unit, 0 = no limit
	Enabled   bool   `yaml:"enabled" json:"enabled"`
}

// BusinessRulesConfig holds business rule settings
type BusinessRulesConfig struct {
	DailyLimitUSD     float64 `yaml:"daily_limit_usd" json:"daily_limit_usd"`
	WithdrawalMinNGN  int64   `yaml:"withdrawal_min_ngn" json:"withdrawal_min_ngn"`
	WithdrawalMaxNGN  int64   `yaml:"withdrawal_max_ngn" json:"withdrawal_max_ngn"`
	FeePercentage     float64 `yaml:"fee_percentage" json:"fee_percentage"`
	FeeFixedNGN       int64   `yaml:"fee_fixed_ngn" json:"fee_fixed_ngn"`
	EnableFeeCapture  bool    `yaml:"enable_fee_capture" json:"enable_fee_capture"`
}

// AuthConfig holds authentication configuration
type AuthConfig struct {
	JWTSecret    string        `yaml:"jwt_secret" json:"-"` // Hidden in JSON
	JWTIssuer    string        `yaml:"jwt_issuer" json:"jwt_issuer"`
	JWTExpiry    time.Duration `yaml:"jwt_expiry" json:"jwt_expiry"`
	AllowedRoles []string      `yaml:"allowed_roles" json:"allowed_roles"`
}

// WebhookSettings holds webhook configuration
type WebhookSettings struct {
	URL           string        `yaml:"url" json:"url"`
	Secret        string        `yaml:"secret" json:"-"` // Hidden in JSON
	Enabled       bool          `yaml:"enabled" json:"enabled"`
	Timeout       time.Duration `yaml:"timeout" json:"timeout"`
	RetryAttempts int           `yaml:"retry_attempts" json:"retry_attempts"`
	RetryDelay    time.Duration `yaml:"retry_delay" json:"retry_delay"`
}

// DefaultConfig returns the default ILE configuration
func DefaultConfig() *Config {
	return &Config{
		Platform: PlatformConfig{
			Name:        "ILE Platform",
			Environment: "development",
			Enabled:     true,
		},
		Accounts: AccountsConfig{
			UserPrefix: "users:",
			ExternalSources: []string{
				"external:circle",
				"external:flutterwave",
				"external:paystack",
			},
		},
		Currencies: []CurrencySettings{
			{Symbol: "USDC", Precision: 6, MinAmount: "1000000", MaxAmount: "0", Enabled: true},
			{Symbol: "ETH", Precision: 18, MinAmount: "1000000000000000", MaxAmount: "0", Enabled: true},
			{Symbol: "NGN", Precision: 2, MinAmount: "100", MaxAmount: "100000000", Enabled: true},
			{Symbol: "USD", Precision: 2, MinAmount: "100", MaxAmount: "0", Enabled: true},
			{Symbol: "GBP", Precision: 2, MinAmount: "100", MaxAmount: "0", Enabled: true},
			{Symbol: "EUR", Precision: 2, MinAmount: "100", MaxAmount: "0", Enabled: true},
		},
		BusinessRules: BusinessRulesConfig{
			DailyLimitUSD:     10000,
			WithdrawalMinNGN:  1000,
			WithdrawalMaxNGN:  1000000,
			FeePercentage:     0.005, // 0.5%
			FeeFixedNGN:       50,
			EnableFeeCapture:  true,
		},
		Auth: AuthConfig{
			JWTIssuer:    "ile-platform",
			JWTExpiry:    24 * time.Hour,
			AllowedRoles: []string{"user", "merchant", "developer", "admin"},
		},
		Webhook: WebhookSettings{
			Enabled:       false,
			Timeout:       30 * time.Second,
			RetryAttempts: 3,
			RetryDelay:    2 * time.Second,
		},
	}
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if !c.Platform.Enabled {
		return nil // Skip validation if platform is disabled
	}

	if c.Accounts.UserPrefix == "" {
		return ErrInvalidConfiguration{Field: "accounts.user_prefix", Message: "cannot be empty"}
	}

	if len(c.Currencies) == 0 {
		return ErrInvalidConfiguration{Field: "currencies", Message: "at least one currency must be configured"}
	}

	return nil
}

// ErrInvalidConfiguration represents a configuration error
type ErrInvalidConfiguration struct {
	Field   string
	Message string
}

func (e ErrInvalidConfiguration) Error() string {
	return "invalid configuration for " + e.Field + ": " + e.Message
}
