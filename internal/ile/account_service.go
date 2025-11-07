package ile

import (
	"fmt"
	"strings"
)

// Account prefix constants for ILE Platform
const (
	UserAccountPrefix    = "users:"
	ExternalCircle       = "external:circle"
	ExternalFlutterwave  = "external:flutterwave"
	ExternalPaystack     = "external:paystack"
	PlatformFees         = "platform:fees"
	PlatformReserves     = "platform:reserves"
)

// AccountService manages ILE platform account addressing
type AccountService struct{}

// NewAccountService creates a new ILE account service
func NewAccountService() *AccountService {
	return &AccountService{}
}

// GetUserAccount returns the Formance account address for a user ID
// Maps MongoDB User._id to Formance account: users:{userId}
func (s *AccountService) GetUserAccount(userID string) string {
	return fmt.Sprintf("%s%s", UserAccountPrefix, userID)
}

// GetExternalSource returns the account address for an external payment provider
func (s *AccountService) GetExternalSource(provider string) string {
	provider = strings.ToLower(provider)
	switch provider {
	case "circle":
		return ExternalCircle
	case "flutterwave":
		return ExternalFlutterwave
	case "paystack":
		return ExternalPaystack
	default:
		return fmt.Sprintf("external:%s", provider)
	}
}

// GetPlatformAccount returns platform-specific account addresses
func (s *AccountService) GetPlatformAccount(accountType string) string {
	switch strings.ToLower(accountType) {
	case "fees":
		return PlatformFees
	case "reserves":
		return PlatformReserves
	default:
		return fmt.Sprintf("platform:%s", accountType)
	}
}

// ValidateAccountAccess checks if a user has access to an account
func (s *AccountService) ValidateAccountAccess(userID, accountAddress string) bool {
	expectedAccount := s.GetUserAccount(userID)
	return accountAddress == expectedAccount
}

// IsUserAccount checks if an account address is a user account
func (s *AccountService) IsUserAccount(accountAddress string) bool {
	return strings.HasPrefix(accountAddress, UserAccountPrefix)
}

// IsExternalAccount checks if an account address is an external source
func (s *AccountService) IsExternalAccount(accountAddress string) bool {
	return strings.HasPrefix(accountAddress, "external:")
}

// IsPlatformAccount checks if an account address is a platform account
func (s *AccountService) IsPlatformAccount(accountAddress string) bool {
	return strings.HasPrefix(accountAddress, "platform:")
}

// ExtractUserID extracts the user ID from a user account address
func (s *AccountService) ExtractUserID(accountAddress string) (string, bool) {
	if !s.IsUserAccount(accountAddress) {
		return "", false
	}
	return strings.TrimPrefix(accountAddress, UserAccountPrefix), true
}

// GetAccountMetadata returns default metadata for ILE accounts
func (s *AccountService) GetAccountMetadata(accountType, identifier string) map[string]any {
	metadata := make(map[string]any)
	metadata["platform"] = "ile"
	metadata["account_type"] = accountType

	switch accountType {
	case "user":
		metadata["user_id"] = identifier
	case "external":
		metadata["provider"] = identifier
	case "platform":
		metadata["purpose"] = identifier
	}

	return metadata
}
