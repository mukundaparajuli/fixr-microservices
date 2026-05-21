package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mukundaparajuli/fixr/payments/internal/config/model"
)

type PayoutRepository struct {
	db *pgxpool.Pool
}

func NewPayoutRepository(db *pgxpool.Pool) *PayoutRepository {
	return &PayoutRepository{db: db}
}

// CreatePayoutRequest creates a new payout request
func (r *PayoutRepository) CreatePayoutRequest(ctx context.Context, payout *model.PayoutRequest) (*model.PayoutRequest, error) {
	payout.ID = uuid.New()

	query := `
		INSERT INTO payout_requests (id, wallet_id, bolts_requested, npr_amount, bank_account, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
		RETURNING id, wallet_id, bolts_requested, npr_amount, bank_account, status, failure_reason, processed_at, completed_at, created_at, updated_at
	`

	err := r.db.QueryRow(ctx, query, payout.ID, payout.WalletID, payout.BoltsRequested, payout.NPRAmount, payout.BankAccount, payout.Status).
		Scan(&payout.ID, &payout.WalletID, &payout.BoltsRequested, &payout.NPRAmount, &payout.BankAccount, &payout.Status, &payout.FailureReason, &payout.ProcessedAt, &payout.CompletedAt, &payout.CreatedAt, &payout.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create payout request: %w", err)
	}

	return payout, nil
}

// GetPayoutByID retrieves a payout request by ID
func (r *PayoutRepository) GetPayoutByID(ctx context.Context, payoutID uuid.UUID) (*model.PayoutRequest, error) {
	payout := &model.PayoutRequest{}

	query := `
		SELECT id, wallet_id, bolts_requested, npr_amount, bank_account, status, failure_reason, processed_at, completed_at, created_at, updated_at
		FROM payout_requests
		WHERE id = $1
	`

	err := r.db.QueryRow(ctx, query, payoutID).
		Scan(&payout.ID, &payout.WalletID, &payout.BoltsRequested, &payout.NPRAmount, &payout.BankAccount, &payout.Status, &payout.FailureReason, &payout.ProcessedAt, &payout.CompletedAt, &payout.CreatedAt, &payout.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to get payout request: %w", err)
	}

	return payout, nil
}

// GetPayoutHistoryByWallet retrieves payout history for a wallet
func (r *PayoutRepository) GetPayoutHistoryByWallet(ctx context.Context, walletID uuid.UUID) ([]model.PayoutRequest, error) {
	query := `
		SELECT id, wallet_id, bolts_requested, npr_amount, bank_account, status, failure_reason, processed_at, completed_at, created_at, updated_at
		FROM payout_requests
		WHERE wallet_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, walletID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payout history: %w", err)
	}
	defer rows.Close()

	var payouts []model.PayoutRequest
	for rows.Next() {
		var payout model.PayoutRequest
		err := rows.Scan(&payout.ID, &payout.WalletID, &payout.BoltsRequested, &payout.NPRAmount, &payout.BankAccount, &payout.Status, &payout.FailureReason, &payout.ProcessedAt, &payout.CompletedAt, &payout.CreatedAt, &payout.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan payout: %w", err)
		}
		payouts = append(payouts, payout)
	}

	return payouts, nil
}

// UpdatePayoutStatus updates the status of a payout request
func (r *PayoutRepository) UpdatePayoutStatus(ctx context.Context, payoutID uuid.UUID, status string, failureReason string) error {
	query := `
		UPDATE payout_requests
		SET status = $1, failure_reason = $2, updated_at = NOW()
		WHERE id = $3
	`

	result, err := r.db.Exec(ctx, query, status, failureReason, payoutID)
	if err != nil {
		return fmt.Errorf("failed to update payout status: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("payout request not found")
	}

	return nil
}

// MarkPayoutAsProcessing marks a payout as processing
func (r *PayoutRepository) MarkPayoutAsProcessing(ctx context.Context, payoutID uuid.UUID) error {
	query := `
		UPDATE payout_requests
		SET status = 'processing', processed_at = NOW(), updated_at = NOW()
		WHERE id = $1
	`

	result, err := r.db.Exec(ctx, query, payoutID)
	if err != nil {
		return fmt.Errorf("failed to mark payout as processing: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("payout request not found")
	}

	return nil
}

// MarkPayoutAsCompleted marks a payout as completed
func (r *PayoutRepository) MarkPayoutAsCompleted(ctx context.Context, payoutID uuid.UUID) error {
	query := `
		UPDATE payout_requests
		SET status = 'completed', completed_at = NOW(), updated_at = NOW()
		WHERE id = $1
	`

	result, err := r.db.Exec(ctx, query, payoutID)
	if err != nil {
		return fmt.Errorf("failed to mark payout as completed: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("payout request not found")
	}

	return nil
}
