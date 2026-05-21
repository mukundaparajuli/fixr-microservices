package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/mukundaparajuli/fixr/payments/internal/dto"
	"github.com/mukundaparajuli/fixr/payments/internal/service"
)

type PayoutsHandler struct {
	payoutService *service.PayoutService
}

func NewPayoutsHandler(payoutService *service.PayoutService) *PayoutsHandler {
	return &PayoutsHandler{
		payoutService: payoutService,
	}
}

// CreatePayoutRequest creates a payout request from fixr
func (h *PayoutsHandler) CreatePayoutRequest(w http.ResponseWriter, r *http.Request) {
	var req dto.CreatePayoutRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Get wallet ID from context
	walletIDVal := r.Context().Value("wallet_id")
	if walletIDVal == nil {
		writeError(w, http.StatusUnauthorized, "user not authenticated")
		return
	}

	walletID, err := parseUUIDString(walletIDVal.(string))
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid wallet id")
		return
	}

	resp, err := h.payoutService.CreatePayoutRequest(r.Context(), walletID, &req)
	if err != nil {
		handleServiceError(w, err, "failed to create payout request")
		return
	}

	writeJSON(w, http.StatusCreated, resp)
}

// GetPayoutHistory retrieves payout history for the user
func (h *PayoutsHandler) GetPayoutHistory(w http.ResponseWriter, r *http.Request) {
	// Get wallet ID from context
	walletIDVal := r.Context().Value("wallet_id")
	if walletIDVal == nil {
		writeError(w, http.StatusUnauthorized, "user not authenticated")
		return
	}

	walletID, err := parseUUIDString(walletIDVal.(string))
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid wallet id")
		return
	}

	resp, err := h.payoutService.GetPayoutHistory(r.Context(), walletID)
	if err != nil {
		handleServiceError(w, err, "failed to get payout history")
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

// GetPayoutDetail retrieves a single payout detail by ID
func (h *PayoutsHandler) GetPayoutDetail(w http.ResponseWriter, r *http.Request) {
	payoutIDStr := chi.URLParam(r, "id")
	payoutID, err := parseUUIDString(payoutIDStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid payout id")
		return
	}

	resp, err := h.payoutService.GetPayoutDetail(r.Context(), payoutID)
	if err != nil {
		handleServiceError(w, err, "failed to get payout detail")
		return
	}

	writeJSON(w, http.StatusOK, resp)
}
