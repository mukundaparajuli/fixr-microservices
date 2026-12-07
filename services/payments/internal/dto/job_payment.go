package dto

import "github.com/google/uuid"

// JobPayment represents payment for a job
type JobPayment struct {
	ID              uuid.UUID `json:"id"`
	RequestID       uuid.UUID `json:"request_id"`
	RequesterWallet uuid.UUID `json:"requester_wallet"`
	FixrWallet      uuid.UUID `json:"fixr_wallet"`
	BoltsAmount     float64   `json:"bolts_amount"`
	Status          string    `json:"status"` // pending, held, completed, refunded
	CreatedAt       string    `json:"created_at"`
	UpdatedAt       string    `json:"updated_at"`
}

type HoldPaymentRequest struct {
	RequestID   uuid.UUID `json:"request_id" validate:"required"`
	FixrID      uuid.UUID `json:"fixr_id"`
	BoltsAmount float64   `json:"bolts_amount" validate:"required,gt=0"`
}

type ReleasePaymentRequest struct {
	PaymentID uuid.UUID `json:"payment_id"`
	RequestID uuid.UUID `json:"request_id"`
}

type RefundPaymentRequest struct {
	PaymentID uuid.UUID `json:"payment_id"`
	RequestID uuid.UUID `json:"request_id"`
	Reason    string    `json:"reason"`
}

type GetPaymentStatusResponse struct {
	ID        uuid.UUID `json:"id"`
	Status    string    `json:"status"`
	Amount    float64   `json:"bolts_amount"`
	CreatedAt string    `json:"created_at"`
	UpdatedAt string    `json:"updated_at"`
}
