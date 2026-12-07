package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/mukundaparajuli/fixr/payments/internal/service"
	"github.com/voidarchive/nepal-payment-go/core"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, ErrorResponse{Error: message})
}

func parseUUIDString(value string) (uuid.UUID, error) {
	return uuid.Parse(strings.TrimSpace(value))
}

func handleServiceError(w http.ResponseWriter, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrInsufficientBalance),
		errors.Is(err, service.ErrInsufficientBolts),
		errors.Is(err, service.ErrPaymentNotInHeldStatus),
		errors.Is(err, service.ErrInvalidPaymentStatus),
		errors.Is(err, service.ErrWalletFrozen),
		errors.Is(err, service.ErrInvalidRequest),
		errors.Is(err, service.ErrPaymentVerification),
		errors.Is(err, core.ErrAmountMismatch),
		errors.Is(err, core.ErrSignatureMismatch),
		errors.Is(err, core.ErrPaymentFailed):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, service.ErrForbidden):
		writeError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, service.ErrWalletNotFound),
		errors.Is(err, service.ErrTopupNotFound),
		errors.Is(err, service.ErrPaymentNotFound),
		errors.Is(err, service.ErrPayoutNotFound),
		errors.Is(err, service.ErrExchangeRateNotFound),
		errors.Is(err, pgx.ErrNoRows):
		writeError(w, http.StatusNotFound, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, fallback)
	}
}
