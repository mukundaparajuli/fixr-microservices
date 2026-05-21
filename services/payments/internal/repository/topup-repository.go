package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mukundaparajuli/fixr/payments/internal/config/model"
)

type TopupRepository struct {
	db *pgxpool.Pool
}

func NewTopupRepository(db *pgxpool.Pool) *TopupRepository {
	return &TopupRepository{db: db}
}

// CreateTopup creates a new topup transaction
func (r *TopupRepository) CreateTopup(ctx context.Context, topup *model.TopupTransaction) (*model.TopupTransaction, error) {
	topup.ID = uuid.New()

	query := `
		INSERT INTO topup_transactions (id, wallet_id, user_id, npr_amount, bolts_created, gateway, gateway_txn_id, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW(), NOW())
		RETURNING id, wallet_id, user_id, npr_amount, bolts_created, gateway, gateway_txn_id, status, created_at, updated_at
	`

	err := r.db.QueryRow(ctx, query, topup.ID, topup.WalletID, topup.UserID, topup.NPRAmount, topup.BoltsCreated, topup.Gateway, topup.GatewayTxnID, topup.Status).
		Scan(&topup.ID, &topup.WalletID, &topup.UserID, &topup.NPRAmount, &topup.BoltsCreated, &topup.Gateway, &topup.GatewayTxnID, &topup.Status, &topup.CreatedAt, &topup.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create topup: %w", err)
	}

	return topup, nil
}

// GetTopupByID retrieves a topup by ID
func (r *TopupRepository) GetTopupByID(ctx context.Context, topupID uuid.UUID) (*model.TopupTransaction, error) {
	topup := &model.TopupTransaction{}

	query := `
		SELECT id, wallet_id, user_id, npr_amount, bolts_created, gateway, gateway_txn_id, status, created_at, updated_at
		FROM topup_transactions
		WHERE id = $1
	`

	err := r.db.QueryRow(ctx, query, topupID).
		Scan(&topup.ID, &topup.WalletID, &topup.UserID, &topup.NPRAmount, &topup.BoltsCreated, &topup.Gateway, &topup.GatewayTxnID, &topup.Status, &topup.CreatedAt, &topup.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to get topup: %w", err)
	}

	return topup, nil
}

// UpdateTopupStatus updates the status of a topup
func (r *TopupRepository) UpdateTopupStatus(ctx context.Context, topupID uuid.UUID, status, gatewayTxnID string) error {
	query := `
		UPDATE topup_transactions
		SET status = $1, gateway_txn_id = $2, updated_at = NOW()
		WHERE id = $3
	`

	result, err := r.db.Exec(ctx, query, status, gatewayTxnID, topupID)
	if err != nil {
		return fmt.Errorf("failed to update topup status: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("topup not found")
	}

	return nil
}

// GetTopupHistory retrieves topup history for a user
func (r *TopupRepository) GetTopupHistory(ctx context.Context, userID uuid.UUID) ([]model.TopupTransaction, error) {
	query := `
		SELECT id, wallet_id, user_id, npr_amount, bolts_created, gateway, gateway_txn_id, status, created_at, updated_at
		FROM topup_transactions
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get topup history: %w", err)
	}
	defer rows.Close()

	var topups []model.TopupTransaction
	for rows.Next() {
		var topup model.TopupTransaction
		err := rows.Scan(&topup.ID, &topup.WalletID, &topup.UserID, &topup.NPRAmount, &topup.BoltsCreated, &topup.Gateway, &topup.GatewayTxnID, &topup.Status, &topup.CreatedAt, &topup.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan topup: %w", err)
		}
		topups = append(topups, topup)
	}

	return topups, nil
}

// GetTopupByGatewayTxnID retrieves a topup by gateway transaction ID
func (r *TopupRepository) GetTopupByGatewayTxnID(ctx context.Context, gatewayTxnID string) (*model.TopupTransaction, error) {
	topup := &model.TopupTransaction{}

	query := `
		SELECT id, wallet_id, user_id, npr_amount, bolts_created, gateway, gateway_txn_id, status, created_at, updated_at
		FROM topup_transactions
		WHERE gateway_txn_id = $1
	`

	err := r.db.QueryRow(ctx, query, gatewayTxnID).
		Scan(&topup.ID, &topup.WalletID, &topup.UserID, &topup.NPRAmount, &topup.BoltsCreated, &topup.Gateway, &topup.GatewayTxnID, &topup.Status, &topup.CreatedAt, &topup.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to get topup by gateway txn id: %w", err)
	}

	return topup, nil
}
