package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/mukundaparajuli/fixr/payments/internal/service"
	sharedmiddleware "github.com/mukundaparajuli/fixr/shared/middleware"
)

const (
	WalletIDContextKey     = "wallet_id"
	WalletFrozenContextKey = "wallet_frozen"
)

type WalletResolver struct {
	walletService *service.WalletService
}

func NewWalletResolver(walletService *service.WalletService) *WalletResolver {
	return &WalletResolver{walletService: walletService}
}

// Resolve ensures the authenticated user has a wallet and exposes the wallet
// ID (plus frozen state) to downstream handlers.
func (m *WalletResolver) Resolve(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rawUserID, ok := sharedmiddleware.UserIDFromContext(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "user not authenticated")
			return
		}

		userID, err := uuid.Parse(strings.TrimSpace(rawUserID))
		if err != nil {
			writeError(w, http.StatusUnauthorized, "invalid user id")
			return
		}

		wallet, err := m.walletService.GetOrCreateWallet(r.Context(), userID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to resolve wallet")
			return
		}

		ctx := context.WithValue(r.Context(), WalletIDContextKey, wallet.ID.String())
		ctx = context.WithValue(ctx, WalletFrozenContextKey, wallet.IsFrozen)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireActiveWallet blocks writes for frozen wallets.
func RequireActiveWallet(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		frozen, _ := r.Context().Value(WalletFrozenContextKey).(bool)
		if frozen {
			writeError(w, http.StatusForbidden, "wallet is frozen")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func WalletIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	rawWalletID, ok := ctx.Value(WalletIDContextKey).(string)
	if !ok {
		return uuid.Nil, false
	}

	walletID, err := uuid.Parse(rawWalletID)
	if err != nil {
		return uuid.Nil, false
	}

	return walletID, true
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
