package dto

import "github.com/google/uuid"

// BoltTransaction represents a movement of bolts between wallets
type BoltTransaction struct {
	ID          uuid.UUID `json:"id"`
	WalletID    uuid.UUID `json:"wallet_id"`
	Type        string    `json:"type"`        // topup, payment, refund, payout
	Direction   string    `json:"direction"`   // in, out
	Amount      float64   `json:"amount"`
	ReferenceID uuid.UUID `json:"reference_id"` // ID of topup, job_payment, etc
	CreatedAt   string    `json:"created_at"`
}

type BoltTransactionResponse struct {
	ID          uuid.UUID `json:"id"`
	Amount      float64   `json:"amount"`
	Type        string    `json:"type"`
	Direction   string    `json:"direction"`
	ReferenceID uuid.UUID `json:"reference_id"`
	CreatedAt   string    `json:"created_at"`
}
