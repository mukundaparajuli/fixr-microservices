package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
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

	// Get fixr wallet from context or request
	fixrWalletVal := r.Context().Value("fixr_wallet_id")
	var fixrWallet interface{}
	if fixrWalletVal != nil {
		fixrWallet = fixrWalletVal
	} else {
		// Try to get from request header or body
		fixrWallet = r.Header.Get("X-Fixr-Wallet-ID")
	}

	if fixrWallet == nil || fixrWallet == "" {
		writeError(w, http.StatusBadRequest, "fixr_wallet_id is required")
		return
	}

	fixrWalletID, err := parseUUIDString(fixrWallet.(string))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid fixr wallet id")
		return
	}

	resp, err := h.jobPaymentService.HoldPayment(r.Context(), req.RequestID, requesterWallet, fixrWalletID, req.BoltsAmount)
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
