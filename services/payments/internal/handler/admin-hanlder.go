package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/mukundaparajuli/fixr/payments/internal/dto"
	"github.com/mukundaparajuli/fixr/payments/internal/service"
)

type AdminHandler struct {
	walletService       *service.WalletService
	exchangeRateService *service.ExchangeRateService
	payoutService       *service.PayoutService
}

func NewAdminHandler(
	walletService *service.WalletService,
	exchangeRateService *service.ExchangeRateService,
	payoutService *service.PayoutService,
) *AdminHandler {
	return &AdminHandler{
		walletService:       walletService,
		exchangeRateService: exchangeRateService,
		payoutService:       payoutService,
	}
}

// GetWallet retrieves any wallet by user ID
func (h *AdminHandler) GetWallet(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "user_id")
	userID, err := parseUUIDString(userIDStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user_id")
		return
	}

	wallet, err := h.walletService.GetWallet(r.Context(), userID)
	if err != nil {
		handleServiceError(w, err, "failed to get wallet")
		return
	}

	writeJSON(w, http.StatusOK, wallet)
}

// FreezeWallet freezes a wallet
func (h *AdminHandler) FreezeWallet(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "user_id")
	userID, err := parseUUIDString(userIDStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user_id")
		return
	}

	// In a real scenario, you'd fetch the wallet by user ID first
	// For now, we'll use the user ID as the wallet ID (adjust as needed)
	err = h.walletService.FreezeWallet(r.Context(), userID)
	if err != nil {
		handleServiceError(w, err, "failed to freeze wallet")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "wallet frozen successfully"})
}

// UnfreezeWallet unfreezes a wallet
func (h *AdminHandler) UnfreezeWallet(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "user_id")
	userID, err := parseUUIDString(userIDStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user_id")
		return
	}

	// In a real scenario, you'd fetch the wallet by user ID first
	// For now, we'll use the user ID as the wallet ID (adjust as needed)
	err = h.walletService.UnfreezeWallet(r.Context(), userID)
	if err != nil {
		handleServiceError(w, err, "failed to unfreeze wallet")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "wallet unfrozen successfully"})
}

// SetExchangeRate sets a new exchange rate
func (h *AdminHandler) SetExchangeRate(w http.ResponseWriter, r *http.Request) {
	var req dto.SetExchangeRateRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	resp, err := h.exchangeRateService.SetExchangeRate(r.Context(), req.NPRPerBolt)
	if err != nil {
		handleServiceError(w, err, "failed to set exchange rate")
		return
	}

	writeJSON(w, http.StatusCreated, resp)
}

// GetExchangeRateHistory retrieves exchange rate history
func (h *AdminHandler) GetExchangeRateHistory(w http.ResponseWriter, r *http.Request) {
	resp, err := h.exchangeRateService.GetExchangeRateHistory(r.Context())
	if err != nil {
		handleServiceError(w, err, "failed to get exchange rate history")
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

// ProcessPayout marks a payout as processing
func (h *AdminHandler) ProcessPayout(w http.ResponseWriter, r *http.Request) {
	payoutIDStr := chi.URLParam(r, "id")
	payoutID, err := parseUUIDString(payoutIDStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid payout id")
		return
	}

	err = h.payoutService.ProcessPayout(r.Context(), payoutID)
	if err != nil {
		handleServiceError(w, err, "failed to process payout")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "payout marked as processing"})
}

// CompletePayout marks a payout as completed
func (h *AdminHandler) CompletePayout(w http.ResponseWriter, r *http.Request) {
	payoutIDStr := chi.URLParam(r, "id")
	payoutID, err := parseUUIDString(payoutIDStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid payout id")
		return
	}

	err = h.payoutService.CompletePayout(r.Context(), payoutID)
	if err != nil {
		handleServiceError(w, err, "failed to complete payout")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "payout marked as completed"})
}

// FailPayout marks a payout as failed
func (h *AdminHandler) FailPayout(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FailureReason string `json:"failure_reason"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	payoutIDStr := chi.URLParam(r, "id")
	payoutID, err := parseUUIDString(payoutIDStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid payout id")
		return
	}

	err = h.payoutService.FailPayout(r.Context(), payoutID, req.FailureReason)
	if err != nil {
		handleServiceError(w, err, "failed to fail payout")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "payout marked as failed"})
}
