package dto

import "github.com/google/uuid"

// Wallet represents a user's wallet
type Wallet struct {
	ID           uuid.UUID `json:"id"`
	UserID       uuid.UUID `json:"user_id"`
	BoltsBalance float64   `json:"bolts_balance"`
	IsFrozen     bool      `json:"is_frozen"`
	CreatedAt    string    `json:"created_at"`
	UpdatedAt    string    `json:"updated_at"`
}

type GetWalletResponse struct {
	ID      uuid.UUID `json:"id"`
	Balance float64   `json:"balance"`
	Frozen  bool      `json:"frozen"`
}
