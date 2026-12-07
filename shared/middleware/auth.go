package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

// Context keys shared by every service. The string values are deliberately
// untyped string constants so handlers can keep using ctx.Value("user_id")
// while new code can use the helpers below.
const (
	UserIDContextKey      = "user_id"
	EmailContextKey       = "email"
	AccountTypeContextKey = "account_type"
)

// AdminAccountType is the account type allowed to access admin endpoints.
const AdminAccountType = "admin"

type authError struct {
	Error string `json:"error"`
}

type AuthMiddleware struct {
	secret string
}

func NewAuthMiddleware(secret string) *AuthMiddleware {
	return &AuthMiddleware{secret: secret}
}

// Authenticate validates the Bearer token and stores the caller's identity in
// the request context. It responds with 401 for any missing/invalid token.
func (m *AuthMiddleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			writeAuthError(w, http.StatusUnauthorized, "missing authorization header")
			return
		}

		parts := strings.Fields(authHeader)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			writeAuthError(w, http.StatusUnauthorized, "invalid authorization header format")
			return
		}

		claims := jwt.MapClaims{}
		token, err := jwt.ParseWithClaims(
			parts[1],
			claims,
			func(token *jwt.Token) (any, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, errors.New("unexpected signing method")
				}
				return []byte(m.secret), nil
			},
			jwt.WithValidMethods([]string{
				jwt.SigningMethodHS256.Alg(),
				jwt.SigningMethodHS384.Alg(),
				jwt.SigningMethodHS512.Alg(),
			}),
		)
		if err != nil || !token.Valid {
			writeAuthError(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}

		userID, ok := claims["sub"].(string)
		if !ok || strings.TrimSpace(userID) == "" {
			writeAuthError(w, http.StatusUnauthorized, "invalid token claims")
			return
		}

		ctx := context.WithValue(r.Context(), UserIDContextKey, userID)
		if email, ok := claims["email"].(string); ok && email != "" {
			ctx = context.WithValue(ctx, EmailContextKey, email)
		}
		if accountType, ok := claims["account_type"].(string); ok && accountType != "" {
			ctx = context.WithValue(ctx, AccountTypeContextKey, accountType)
		}

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireAccountTypes must run after Authenticate and restricts access to the
// supplied account types.
func RequireAccountTypes(accountTypes ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]struct{}, len(accountTypes))
	for _, accountType := range accountTypes {
		allowed[strings.ToLower(strings.TrimSpace(accountType))] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			accountType, ok := AccountTypeFromContext(r.Context())
			if !ok {
				writeAuthError(w, http.StatusForbidden, "forbidden")
				return
			}

			if _, ok := allowed[strings.ToLower(accountType)]; !ok {
				writeAuthError(w, http.StatusForbidden, "forbidden")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func UserIDFromContext(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(UserIDContextKey).(string)
	return userID, ok && userID != ""
}

func EmailFromContext(ctx context.Context) (string, bool) {
	email, ok := ctx.Value(EmailContextKey).(string)
	return email, ok && email != ""
}

func AccountTypeFromContext(ctx context.Context) (string, bool) {
	accountType, ok := ctx.Value(AccountTypeContextKey).(string)
	return accountType, ok && accountType != ""
}

func writeAuthError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(authError{Error: message})
}
