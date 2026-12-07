package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/mukundaparajuli/fixr/payments/internal/dto"
	"github.com/mukundaparajuli/fixr/payments/internal/service"
)

type JobPaymentsHandler struct {
	jobPaymentService *service.JobPaymentService
}

func NewJobPaymentsHandler(jobPaymentService *service.JobPaymentService) *JobPaymentsHandler {
	return &JobPaymentsHandler{
		jobPaymentService: jobPaymentService,
	}
}

// HoldPayment holds bolts when user accepts a fixr request
func (h *JobPaymentsHandler) HoldPayment(w http.ResponseWriter, r *http.Request) {
	var req dto.HoldPaymentRequest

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

	requesterWallet, err := parseUUIDString(walletIDVal.(string))
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid wallet id")
		return
	}

	if req.FixrID == uuid.Nil {
		writeError(w, http.StatusBadRequest, "fixr_id is required")
		return
	}

	resp, err := h.jobPaymentService.HoldPayment(r.Context(), req.RequestID, requesterWallet, req.FixrID, req.BoltsAmount)
	if err != nil {
		handleServiceError(w, err, "failed to hold payment")
		return
	}

	writeJSON(w, http.StatusCreated, resp)
}

// ReleasePayment releases bolts to fixr on job completion
func (h *JobPaymentsHandler) ReleasePayment(w http.ResponseWriter, r *http.Request) {
	var req dto.ReleasePaymentRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if !h.authorizeRequester(w, r, req.PaymentID) {
		return
	}

	err := h.jobPaymentService.ReleasePayment(r.Context(), req.PaymentID)
	if err != nil {
		handleServiceError(w, err, "failed to release payment")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "payment released successfully"})
}

// RefundPayment refunds bolts to user on cancellation
func (h *JobPaymentsHandler) RefundPayment(w http.ResponseWriter, r *http.Request) {
	var req dto.RefundPaymentRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if !h.authorizeRequester(w, r, req.PaymentID) {
		return
	}

	err := h.jobPaymentService.RefundPayment(r.Context(), req.PaymentID)
	if err != nil {
		handleServiceError(w, err, "failed to refund payment")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "payment refunded successfully"})
}

// GetPaymentStatus gets payment status for a request
func (h *JobPaymentsHandler) GetPaymentStatus(w http.ResponseWriter, r *http.Request) {
	requestIDStr := chi.URLParam(r, "request_id")
	requestID, err := parseUUIDString(requestIDStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid request_id")
		return
	}

	status, err := h.jobPaymentService.GetPaymentStatus(r.Context(), requestID)
	if err != nil {
		handleServiceError(w, err, "failed to get payment status")
		return
	}

	writeJSON(w, http.StatusOK, status)
}

// authorizeRequester allows only the paying wallet's owner (or an admin) to
// release or refund a held payment.
func (h *JobPaymentsHandler) authorizeRequester(w http.ResponseWriter, r *http.Request, paymentID uuid.UUID) bool {
	if accountType, _ := r.Context().Value("account_type").(string); accountType == "admin" {
		return true
	}
	walletVal, _ := r.Context().Value("wallet_id").(string)
	walletID, err := parseUUIDString(walletVal)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid wallet id")
		return false
	}
	if err := h.jobPaymentService.EnsureRequester(r.Context(), paymentID, walletID); err != nil {
		handleServiceError(w, err, "failed to authorize payment action")
		return false
	}
	return true
}
