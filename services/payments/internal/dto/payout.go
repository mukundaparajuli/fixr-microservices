package dto

import "github.com/google/uuid"

// PayoutRequest represents a payout request from a fixr
type PayoutRequest struct {
	ID             uuid.UUID `json:"id"`
	WalletID       uuid.UUID `json:"wallet_id"`
	BoltsRequested float64   `json:"bolts_requested"`
	NPRAmount      float64   `json:"npr_amount"`
	BankAccount    string    `json:"bank_account"`
	Status         string    `json:"status"` // pending, processing, completed, failed
	FailureReason  string    `json:"failure_reason,omitempty"`
	ProcessedAt    *string   `json:"processed_at,omitempty"`
	CompletedAt    *string   `json:"completed_at,omitempty"`
	CreatedAt      string    `json:"created_at"`
	UpdatedAt      string    `json:"updated_at"`
}

type CreatePayoutRequest struct {
	BoltsAmount float64 `json:"bolts_amount" validate:"required,gt=0"`
	BankAccount string  `json:"bank_account" validate:"required"`
}

type PayoutHistoryResponse struct {
	Payouts []PayoutRequest `json:"payouts"`
}

type PayoutDetailResponse struct {
	ID            uuid.UUID `json:"id"`
	BoltsAmount   float64   `json:"bolts_amount"`
	NPRAmount     float64   `json:"npr_amount"`
	BankAccount   string    `json:"bank_account"`
	Status        string    `json:"status"`
	FailureReason string    `json:"failure_reason,omitempty"`
	CreatedAt     string    `json:"created_at"`
	UpdatedAt     string    `json:"updated_at"`
}
