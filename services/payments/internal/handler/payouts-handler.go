package handler

import "net/http"

type PayoutsHandler struct {
	// Add any dependencies like services or repositories here
}

func NewPayoutsHandler() *PayoutsHandler {
	return &PayoutsHandler{
		// Initialize dependencies here
	}
}

// fixr submits payout request
func (h *PayoutsHandler) CreatePayoutRequest(w http.ResponseWriter, r *http.Request) {
	// Implement logic to create payout request here
}

// my payout history
func (h *PayoutsHandler) GetPayoutHistory(w http.ResponseWriter, r *http.Request) {
	// Implement logic to get payout history here
}

// single payout detail
func (h *PayoutsHandler) GetPayoutDetail(w http.ResponseWriter, r *http.Request) {
	// Implement logic to get single payout detail here
}
