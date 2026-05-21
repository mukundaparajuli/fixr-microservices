package handler

import (
	"net/http"

	"github.com/mukundaparajuli/fixr/payments/internal/service"
)

type WalletHandler struct {
	walletService *service.WalletService
}

func NewWalletHandler(walletService *service.WalletService) *WalletHandler {
	return &WalletHandler{
		walletService: walletService,
	}
}

// GetWallet retrieves the current user's wallet
func (h *WalletHandler) GetWallet(w http.ResponseWriter, r *http.Request) {
	userIDVal := r.Context().Value("user_id")
	if userIDVal == nil {
		writeError(w, http.StatusUnauthorized, "user not authenticated")
		return
	}

	userID, err := parseUUIDString(userIDVal.(string))
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid user id")
		return
	}

	wallet, err := h.walletService.GetWallet(r.Context(), userID)
	if err != nil {
		handleServiceError(w, err, "failed to get wallet")
		return
	}

	writeJSON(w, http.StatusOK, wallet)
}
