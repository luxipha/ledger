package ile

import (
	"testing"
)

func TestAccountService_GetUserAccount(t *testing.T) {
	service := NewAccountService()

	tests := []struct {
		name   string
		userID string
		want   string
	}{
		{
			name:   "simple user ID",
			userID: "user123",
			want:   "users:user123",
		},
		{
			name:   "MongoDB ObjectID",
			userID: "507f1f77bcf86cd799439011",
			want:   "users:507f1f77bcf86cd799439011",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := service.GetUserAccount(tt.userID)
			if got != tt.want {
				t.Errorf("GetUserAccount() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAccountService_GetExternalSource(t *testing.T) {
	service := NewAccountService()

	tests := []struct {
		name     string
		provider string
		want     string
	}{
		{
			name:     "Circle provider",
			provider: "circle",
			want:     "external:circle",
		},
		{
			name:     "Flutterwave provider",
			provider: "flutterwave",
			want:     "external:flutterwave",
		},
		{
			name:     "Paystack provider",
			provider: "paystack",
			want:     "external:paystack",
		},
		{
			name:     "Custom provider",
			provider: "stripe",
			want:     "external:stripe",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := service.GetExternalSource(tt.provider)
			if got != tt.want {
				t.Errorf("GetExternalSource() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAccountService_ValidateAccountAccess(t *testing.T) {
	service := NewAccountService()

	tests := []struct {
		name           string
		userID         string
		accountAddress string
		want           bool
	}{
		{
			name:           "valid access",
			userID:         "user123",
			accountAddress: "users:user123",
			want:           true,
		},
		{
			name:           "invalid access",
			userID:         "user123",
			accountAddress: "users:user456",
			want:           false,
		},
		{
			name:           "external account",
			userID:         "user123",
			accountAddress: "external:circle",
			want:           false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := service.ValidateAccountAccess(tt.userID, tt.accountAddress)
			if got != tt.want {
				t.Errorf("ValidateAccountAccess() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAccountService_ExtractUserID(t *testing.T) {
	service := NewAccountService()

	tests := []struct {
		name           string
		accountAddress string
		wantUserID     string
		wantOk         bool
	}{
		{
			name:           "valid user account",
			accountAddress: "users:user123",
			wantUserID:     "user123",
			wantOk:         true,
		},
		{
			name:           "external account",
			accountAddress: "external:circle",
			wantUserID:     "",
			wantOk:         false,
		},
		{
			name:           "platform account",
			accountAddress: "platform:fees",
			wantUserID:     "",
			wantOk:         false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotUserID, gotOk := service.ExtractUserID(tt.accountAddress)
			if gotUserID != tt.wantUserID {
				t.Errorf("ExtractUserID() userID = %v, want %v", gotUserID, tt.wantUserID)
			}
			if gotOk != tt.wantOk {
				t.Errorf("ExtractUserID() ok = %v, want %v", gotOk, tt.wantOk)
			}
		})
	}
}
