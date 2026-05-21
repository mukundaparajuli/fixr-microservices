package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mukundaparajuli/fixr/payments/internal/config/model"
)

type ExchangeRateRepository struct {
	db *pgxpool.Pool
}

func NewExchangeRateRepository(db *pgxpool.Pool) *ExchangeRateRepository {
	return &ExchangeRateRepository{db: db}
}

// CreateExchangeRate creates a new exchange rate
func (r *ExchangeRateRepository) CreateExchangeRate(ctx context.Context, nprPerBolt float64) (*model.ExchangeRate, error) {
	rate := &model.ExchangeRate{
		ID:         uuid.New(),
		NPRPerBolt: nprPerBolt,
	}

	query := `
		INSERT INTO bolt_exchange_rates (id, npr_per_bolt, created_at)
		VALUES ($1, $2, NOW())
		RETURNING id, npr_per_bolt, created_at
	`

	err := r.db.QueryRow(ctx, query, rate.ID, rate.NPRPerBolt).
		Scan(&rate.ID, &rate.NPRPerBolt, &rate.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create exchange rate: %w", err)
	}

	return rate, nil
}

// GetLatestExchangeRate retrieves the latest exchange rate
func (r *ExchangeRateRepository) GetLatestExchangeRate(ctx context.Context) (*model.ExchangeRate, error) {
	rate := &model.ExchangeRate{}

	query := `
		SELECT id, npr_per_bolt, created_at
		FROM bolt_exchange_rates
		ORDER BY created_at DESC
		LIMIT 1
	`

	err := r.db.QueryRow(ctx, query).
		Scan(&rate.ID, &rate.NPRPerBolt, &rate.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to get latest exchange rate: %w", err)
	}

	return rate, nil
}

// GetExchangeRateHistory retrieves exchange rate history
func (r *ExchangeRateRepository) GetExchangeRateHistory(ctx context.Context) ([]model.ExchangeRate, error) {
	query := `
		SELECT id, npr_per_bolt, created_at
		FROM bolt_exchange_rates
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get exchange rate history: %w", err)
	}
	defer rows.Close()

	var rates []model.ExchangeRate
	for rows.Next() {
		var rate model.ExchangeRate
		err := rows.Scan(&rate.ID, &rate.NPRPerBolt, &rate.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan exchange rate: %w", err)
		}
		rates = append(rates, rate)
	}

	return rates, nil
}
