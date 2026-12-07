package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/mukundaparajuli/fixr/payments/internal/dto"
	"github.com/mukundaparajuli/fixr/payments/internal/middleware"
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

// InitiateTopup initiates a top-up request.
func (h *TopupHandler) InitiateTopup(w http.ResponseWriter, r *http.Request) {
	var req dto.InitiateTopupRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	userIDVal := r.Context().Value("user_id")
	userID, err := parseUUIDString(asString(userIDVal))
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid user id")
		return
	}

	walletID, ok := middleware.WalletIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "wallet not resolved")
		return
	}

	resp, err := h.topupService.InitiateTopup(r.Context(), userID, walletID, &req)
	if err != nil {
		handleServiceError(w, err, "failed to initiate topup")
		return
	}

	writeJSON(w, http.StatusCreated, resp)
}

// VerifyTopup verifies a topup after the gateway redirects the customer back.
// This endpoint is public because gateway callbacks do not carry a JWT; the
// provider's signature is what authenticates the callback.
func (h *TopupHandler) VerifyTopup(w http.ResponseWriter, r *http.Request) {
	params := make(map[string]string)
	for key, values := range r.URL.Query() {
		if len(values) > 0 {
			params[key] = values[0]
		}
	}

	var body map[string]any
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&body)
		for key, value := range body {
			params[key] = fmt.Sprint(value)
		}
	}

	topupID := firstNonEmpty(params["topup_id"], params["purchase_order_id"], params["transaction_uuid"])
	gateway := firstNonEmpty(params["gateway"], params["product_code"])
	if topupID == "" {
		writeError(w, http.StatusBadRequest, "topup_id is required")
		return
	}

	parsedTopupID, err := parseUUIDString(topupID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid topup_id")
		return
	}

	// eSewa identifies itself with product_code; normalize to the gateway name.
	if strings.EqualFold(gateway, "EPAYTEST") || strings.Contains(strings.ToLower(gateway), "esewa") {
		gateway = "esewa"
	}
	if strings.Contains(strings.ToLower(gateway), "khalti") {
		gateway = "khalti"
	}

	if err := h.topupService.VerifyTopup(r.Context(), parsedTopupID, gateway, params); err != nil {
		handleServiceError(w, err, "failed to verify topup")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "topup verified successfully"})
}

// GetTopup retrieves a specific topup by ID.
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

// GetTopupHistory retrieves topup history for the user.
func (h *TopupHandler) GetTopupHistory(w http.ResponseWriter, r *http.Request) {
	userID, err := parseUUIDString(asString(r.Context().Value("user_id")))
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

// CreateTopup is an alias for InitiateTopup.
func (h *TopupHandler) CreateTopup(w http.ResponseWriter, r *http.Request) {
	h.InitiateTopup(w, r)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func asString(value any) string {
	text, _ := value.(string)
	return text
}
