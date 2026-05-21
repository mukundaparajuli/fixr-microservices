package handler

import (
	"net/http"

	"github.com/mukundaparajuli/fixr/payments/internal/repository"
)

type TransactionHandler struct {
	txRepo *repository.BoltTransactionRepository
}

func NewTransactionHandler(txRepo *repository.BoltTransactionRepository) *TransactionHandler {
	return &TransactionHandler{
		txRepo: txRepo,
	}
}

// GetTransactions retrieves transactions for the current user
func (h *TransactionHandler) GetTransactions(w http.ResponseWriter, r *http.Request) {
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

	txs, err := h.txRepo.GetTransactionsByWallet(r.Context(), walletID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get transactions")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{"transactions": txs})
}
