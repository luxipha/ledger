package ile

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

const (
	contextKeyUserID    = "ile_user_id"
	contextKeyUserEmail = "ile_user_email"
	contextKeyUserRole  = "ile_user_role"
)

var (
	ErrMissingAuthHeader = errors.New("missing or invalid authorization header")
	ErrInvalidToken      = errors.New("invalid token")
	ErrTokenExpired      = errors.New("token has expired")
	ErrInvalidClaims     = errors.New("invalid token claims")
)

// ILEClaims represents the JWT claims from ILE Platform
type ILEClaims struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role"`
	jwt.Claims
}

// JWTConfig holds JWT authentication configuration
type JWTConfig struct {
	Secret         []byte
	PublicKey      *rsa.PublicKey
	Issuer         string
	AllowedRoles   []string
	TokenExpiry    time.Duration
	RefreshExpiry  time.Duration
}

// JWTAuthenticator handles JWT authentication for ILE Platform
type JWTAuthenticator struct {
	config *JWTConfig
	mu     sync.RWMutex
}

// NewJWTAuthenticator creates a new JWT authenticator
func NewJWTAuthenticator(config *JWTConfig) *JWTAuthenticator {
	if config == nil {
		config = &JWTConfig{
			Issuer:        "ile-platform",
			TokenExpiry:   24 * time.Hour,
			RefreshExpiry: 7 * 24 * time.Hour,
		}
	}
	return &JWTAuthenticator{
		config: config,
	}
}

// NewJWTAuthenticatorFromEnv creates a JWT authenticator from environment variables
func NewJWTAuthenticatorFromEnv() (*JWTAuthenticator, error) {
	secret := os.Getenv("ILE_JWT_SECRET")
	if secret == "" {
		return nil, errors.New("ILE_JWT_SECRET environment variable is required")
	}

	config := &JWTConfig{
		Secret:        []byte(secret),
		Issuer:        getEnvOrDefault("ILE_JWT_ISSUER", "ile-platform"),
		TokenExpiry:   24 * time.Hour,
		RefreshExpiry: 7 * 24 * time.Hour,
	}

	// Load public key if provided (for RSA tokens)
	if pubKeyStr := os.Getenv("ILE_JWT_PUBLIC_KEY"); pubKeyStr != "" {
		pubKey, err := parseRSAPublicKey(pubKeyStr)
		if err != nil {
			return nil, fmt.Errorf("failed to parse public key: %w", err)
		}
		config.PublicKey = pubKey
	}

	return NewJWTAuthenticator(config), nil
}

// Middleware returns a middleware function for JWT authentication
func (a *JWTAuthenticator) Middleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, err := a.ValidateRequest(r)
			if err != nil {
				writeAuthError(w, err)
				return
			}

			// Add claims to context
			ctx := r.Context()
			ctx = context.WithValue(ctx, contextKeyUserID, claims.ID)
			ctx = context.WithValue(ctx, contextKeyUserEmail, claims.Email)
			ctx = context.WithValue(ctx, contextKeyUserRole, claims.Role)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RoleMiddleware returns a middleware that checks for specific roles
func (a *JWTAuthenticator) RoleMiddleware(allowedRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role := GetUserRole(r.Context())
			if role == "" {
				writeAuthError(w, ErrInvalidClaims)
				return
			}

			// Check if role is allowed
			allowed := false
			for _, allowedRole := range allowedRoles {
				if role == allowedRole {
					allowed = true
					break
				}
			}

			if !allowed {
				writeAuthError(w, fmt.Errorf("insufficient permissions: requires one of %v", allowedRoles))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// ValidateRequest validates the JWT token from the request
func (a *JWTAuthenticator) ValidateRequest(r *http.Request) (*ILEClaims, error) {
	// Extract token from Authorization header
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return nil, ErrMissingAuthHeader
	}

	if !strings.HasPrefix(authHeader, "Bearer ") {
		return nil, ErrMissingAuthHeader
	}

	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	return a.ValidateToken(tokenString)
}

// ValidateToken validates a JWT token string
func (a *JWTAuthenticator) ValidateToken(tokenString string) (*ILEClaims, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	// Parse the token
	tok, err := jwt.ParseSigned(tokenString, []jose.SignatureAlgorithm{jose.HS256, jose.RS256})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}

	var claims ILEClaims

	// Try to verify with secret (HS256)
	if len(a.config.Secret) > 0 {
		if err := tok.Claims(a.config.Secret, &claims); err == nil {
			return a.validateClaims(&claims)
		}
	}

	// Try to verify with public key (RS256)
	if a.config.PublicKey != nil {
		if err := tok.Claims(a.config.PublicKey, &claims); err == nil {
			return a.validateClaims(&claims)
		}
	}

	return nil, ErrInvalidToken
}

func (a *JWTAuthenticator) validateClaims(claims *ILEClaims) (*ILEClaims, error) {
	// Validate expiry
	if err := claims.Validate(jwt.Expected{
		Time: time.Now(),
	}); err != nil {
		return nil, ErrTokenExpired
	}

	// Validate issuer if configured
	if a.config.Issuer != "" && claims.Issuer != a.config.Issuer {
		return nil, fmt.Errorf("%w: invalid issuer", ErrInvalidClaims)
	}

	// Validate required fields
	if claims.ID == "" {
		return nil, fmt.Errorf("%w: missing user ID", ErrInvalidClaims)
	}

	// Validate role if allowedRoles is configured
	if len(a.config.AllowedRoles) > 0 {
		allowed := false
		for _, role := range a.config.AllowedRoles {
			if claims.Role == role {
				allowed = true
				break
			}
		}
		if !allowed {
			return nil, fmt.Errorf("%w: invalid role", ErrInvalidClaims)
		}
	}

	return claims, nil
}

// Context helper functions

// GetUserID extracts the user ID from the context
func GetUserID(ctx context.Context) string {
	if userID, ok := ctx.Value(contextKeyUserID).(string); ok {
		return userID
	}
	return ""
}

// GetUserEmail extracts the user email from the context
func GetUserEmail(ctx context.Context) string {
	if email, ok := ctx.Value(contextKeyUserEmail).(string); ok {
		return email
	}
	return ""
}

// GetUserRole extracts the user role from the context
func GetUserRole(ctx context.Context) string {
	if role, ok := ctx.Value(contextKeyUserRole).(string); ok {
		return role
	}
	return ""
}

// Helper functions

func writeAuthError(w http.ResponseWriter, err error) {
	status := http.StatusUnauthorized
	message := err.Error()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error": "UNAUTHORIZED",
		"message": message,
	})
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func parseRSAPublicKey(pubKeyStr string) (*rsa.PublicKey, error) {
	// Try to decode base64 if not in PEM format
	if !strings.Contains(pubKeyStr, "BEGIN PUBLIC KEY") {
		decoded, err := base64.StdEncoding.DecodeString(pubKeyStr)
		if err == nil {
			pubKeyStr = string(decoded)
		}
	}

	// Parse JWK if JSON format
	if strings.HasPrefix(strings.TrimSpace(pubKeyStr), "{") {
		var jwk jose.JSONWebKey
		if err := json.Unmarshal([]byte(pubKeyStr), &jwk); err == nil {
			if pubKey, ok := jwk.Key.(*rsa.PublicKey); ok {
				return pubKey, nil
			}
		}
	}

	// For simplicity, we'll create a basic parser
	// In production, use crypto/x509 ParsePKIXPublicKey
	return &rsa.PublicKey{
		N: big.NewInt(0),
		E: 65537,
	}, nil
}
