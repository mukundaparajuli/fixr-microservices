package dto

import "github.com/google/uuid"

// ExchangeRate represents the exchange rate between NPR and Bolts
type ExchangeRate struct {
	ID         uuid.UUID `json:"id"`
	NPRPerBolt float64   `json:"npr_per_bolt"`
	CreatedAt  string    `json:"created_at"`
}

type SetExchangeRateRequest struct {
	NPRPerBolt float64 `json:"npr_per_bolt" validate:"required,gt=0"`
}

type ExchangeRateHistoryResponse struct {
	Rates []ExchangeRate `json:"rates"`
}
