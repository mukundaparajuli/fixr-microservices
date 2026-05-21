package dto

import "github.com/google/uuid"

// TopupTransaction represents a topup request
type TopupTransaction struct {
	ID           uuid.UUID `json:"id"`
	WalletID     uuid.UUID `json:"wallet_id"`
	UserID       uuid.UUID `json:"user_id"`
	NPRAmount    float64   `json:"npr_amount"`
	BoltsCreated float64   `json:"bolts_created"`
	Gateway      string    `json:"gateway"` // khalti or esewa
	GatewayTxnID string    `json:"gateway_txn_id"`
	Status       string    `json:"status"` // pending, completed, failed
	CreatedAt    string    `json:"created_at"`
	UpdatedAt    string    `json:"updated_at"`
}

type InitiateTopupRequest struct {
	AmountNPR float64 `json:"amount_npr" validate:"required,gt=0"`
	Gateway   string  `json:"gateway" validate:"required,oneof=khalti esewa"`
}

type InitiateTopupResponse struct {
	TopupID    uuid.UUID              `json:"topup_id"`
	IsFormPOST bool                   `json:"is_form_post"`
	TargetURL  string                 `json:"target_url"`
	FormFields map[string]interface{} `json:"form_fields,omitempty"`
}

type VerifyTopupRequest struct {
	TopupID      uuid.UUID `json:"topup_id" validate:"required"`
	GatewayTxnID string    `json:"gateway_txn_id" validate:"required"`
	Status       string    `json:"status" validate:"required"`
}

type TopupHistoryResponse struct {
	Topups []TopupTransaction `json:"topups"`
}
