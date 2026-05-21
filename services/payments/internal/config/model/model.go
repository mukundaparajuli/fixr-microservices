package model

import (
	"time"

	"github.com/google/uuid"
)

// Wallet represents a user's wallet in the database
type Wallet struct {
	ID           uuid.UUID `db:"id"`
	UserID       uuid.UUID `db:"user_id"`
	BoltsBalance float64   `db:"bolts_balance"`
	IsFrozen     bool      `db:"is_frozen"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}

// TopupTransaction represents a topup in the database
type TopupTransaction struct {
	ID           uuid.UUID `db:"id"`
	WalletID     uuid.UUID `db:"wallet_id"`
	UserID       uuid.UUID `db:"user_id"`
	NPRAmount    float64   `db:"npr_amount"`
	BoltsCreated float64   `db:"bolts_created"`
	Gateway      string    `db:"gateway"`
	GatewayTxnID string    `db:"gateway_txn_id"`
	Status       string    `db:"status"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}

// BoltTransaction represents a bolt transaction in the database
type BoltTransaction struct {
	ID          uuid.UUID `db:"id"`
	WalletID    uuid.UUID `db:"wallet_id"`
	Type        string    `db:"type"`
	Direction   string    `db:"direction"`
	Amount      float64   `db:"amount"`
	ReferenceID uuid.UUID `db:"reference_id"`
	CreatedAt   time.Time `db:"created_at"`
}

// JobPayment represents a job payment in the database
type JobPayment struct {
	ID              uuid.UUID `db:"id"`
	RequestID       uuid.UUID `db:"request_id"`
	RequesterWallet uuid.UUID `db:"requester_wallet"`
	FixrWallet      uuid.UUID `db:"fixr_wallet"`
	BoltsAmount     float64   `db:"bolts_amount"`
	Status          string    `db:"status"`
	CreatedAt       time.Time `db:"created_at"`
	UpdatedAt       time.Time `db:"updated_at"`
}

// PayoutRequest represents a payout request in the database
type PayoutRequest struct {
	ID             uuid.UUID  `db:"id"`
	WalletID       uuid.UUID  `db:"wallet_id"`
	BoltsRequested float64    `db:"bolts_requested"`
	NPRAmount      float64    `db:"npr_amount"`
	BankAccount    string     `db:"bank_account"`
	Status         string     `db:"status"`
	FailureReason  string     `db:"failure_reason"`
	ProcessedAt    *time.Time `db:"processed_at"`
	CompletedAt    *time.Time `db:"completed_at"`
	CreatedAt      time.Time  `db:"created_at"`
	UpdatedAt      time.Time  `db:"updated_at"`
}

// ExchangeRate represents the exchange rate in the database
type ExchangeRate struct {
	ID         uuid.UUID `db:"id"`
	NPRPerBolt float64   `db:"npr_per_bolt"`
	CreatedAt  time.Time `db:"created_at"`
}
