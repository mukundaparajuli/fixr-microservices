package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/mukundaparajuli/fixr/payments/internal/dto"
	"github.com/mukundaparajuli/fixr/payments/internal/service"
)

type TopupHandler struct {
	topupService *service.TopupService
}

func NewTopupHandler(topupService *service.TopupService) *TopupHandler {
	return &TopupHandler{
		topupService: topupService,
	}
}

// InitiateTopup initiates a top-up request
func (h *TopupHandler) InitiateTopup(w http.ResponseWriter, r *http.Request) {
	var req dto.InitiateTopupRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Get user ID and wallet ID from context
	userIDVal := r.Context().Value("user_id")
	walletIDVal := r.Context().Value("wallet_id")

	if userIDVal == nil || walletIDVal == nil {
		writeError(w, http.StatusUnauthorized, "user not authenticated")
		return
	}

	userID, err := parseUUIDString(userIDVal.(string))
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid user id")
		return
	}

	walletID, err := parseUUIDString(walletIDVal.(string))
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid wallet id")
		return
	}

	resp, err := h.topupService.InitiateTopup(r.Context(), userID, walletID, &req)
	if err != nil {
		handleServiceError(w, err, "failed to initiate topup")
		return
	}

	writeJSON(w, http.StatusCreated, resp)
}

// VerifyTopup verifies a topup after payment is made
func (h *TopupHandler) VerifyTopup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TopupID      string `json:"topup_id"`
		GatewayTxnID string `json:"gateway_txn_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	topupID, err := parseUUIDString(req.TopupID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid topup_id")
		return
	}

	gateway := r.URL.Query().Get("gateway")
	if strings.TrimSpace(gateway) == "" {
		writeError(w, http.StatusBadRequest, "gateway is required")
		return
	}

	err = h.topupService.VerifyTopup(r.Context(), topupID, gateway, req.GatewayTxnID)
	if err != nil {
		handleServiceError(w, err, "failed to verify topup")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "topup verified successfully"})
}

// GetTopup retrieves a specific topup by ID
func (h *TopupHandler) GetTopup(w http.ResponseWriter, r *http.Request) {
	topupIDStr := chi.URLParam(r, "id")
	topupID, err := parseUUIDString(topupIDStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid topup id")
		return
	}

	topup, err := h.topupService.GetTopup(r.Context(), topupID)
	if err != nil {
		handleServiceError(w, err, "failed to get topup")
		return
	}

	writeJSON(w, http.StatusOK, topup)
}

// GetTopupHistory retrieves topup history for the user
func (h *TopupHandler) GetTopupHistory(w http.ResponseWriter, r *http.Request) {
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

	topups, err := h.topupService.GetTopupHistory(r.Context(), userID)
	if err != nil {
		handleServiceError(w, err, "failed to get topup history")
		return
	}

	writeJSON(w, http.StatusOK, dto.TopupHistoryResponse{Topups: topups})
}

// CreateTopup is an alias for InitiateTopup for the router
func (h *TopupHandler) CreateTopup(w http.ResponseWriter, r *http.Request) {
	h.InitiateTopup(w, r)
}
