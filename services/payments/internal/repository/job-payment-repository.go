package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mukundaparajuli/fixr/payments/internal/config/model"
)

type JobPaymentRepository struct {
	db *pgxpool.Pool
}

func NewJobPaymentRepository(db *pgxpool.Pool) *JobPaymentRepository {
	return &JobPaymentRepository{db: db}
}

// CreateJobPayment creates a new job payment
func (r *JobPaymentRepository) CreateJobPayment(ctx context.Context, payment *model.JobPayment) (*model.JobPayment, error) {
	payment.ID = uuid.New()

	query := `
		INSERT INTO job_payments (id, request_id, requester_wallet, fixr_wallet, bolts_amount, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
		RETURNING id, request_id, requester_wallet, fixr_wallet, bolts_amount, status, created_at, updated_at
	`

	err := r.db.QueryRow(ctx, query, payment.ID, payment.RequestID, payment.RequesterWallet, payment.FixrWallet, payment.BoltsAmount, payment.Status).
		Scan(&payment.ID, &payment.RequestID, &payment.RequesterWallet, &payment.FixrWallet, &payment.BoltsAmount, &payment.Status, &payment.CreatedAt, &payment.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create job payment: %w", err)
	}

	return payment, nil
}

// GetJobPaymentByID retrieves a job payment by ID
func (r *JobPaymentRepository) GetJobPaymentByID(ctx context.Context, paymentID uuid.UUID) (*model.JobPayment, error) {
	payment := &model.JobPayment{}

	query := `
		SELECT id, request_id, requester_wallet, fixr_wallet, bolts_amount, status, created_at, updated_at
		FROM job_payments
		WHERE id = $1
	`

	err := r.db.QueryRow(ctx, query, paymentID).
		Scan(&payment.ID, &payment.RequestID, &payment.RequesterWallet, &payment.FixrWallet, &payment.BoltsAmount, &payment.Status, &payment.CreatedAt, &payment.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to get job payment: %w", err)
	}

	return payment, nil
}

// GetJobPaymentByRequestID retrieves a job payment by request ID
func (r *JobPaymentRepository) GetJobPaymentByRequestID(ctx context.Context, requestID uuid.UUID) (*model.JobPayment, error) {
	payment := &model.JobPayment{}

	query := `
		SELECT id, request_id, requester_wallet, fixr_wallet, bolts_amount, status, created_at, updated_at
		FROM job_payments
		WHERE request_id = $1
	`

	err := r.db.QueryRow(ctx, query, requestID).
		Scan(&payment.ID, &payment.RequestID, &payment.RequesterWallet, &payment.FixrWallet, &payment.BoltsAmount, &payment.Status, &payment.CreatedAt, &payment.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to get job payment: %w", err)
	}

	return payment, nil
}

// UpdateJobPaymentStatus updates the status of a job payment
func (r *JobPaymentRepository) UpdateJobPaymentStatus(ctx context.Context, paymentID uuid.UUID, status string) error {
	query := `
		UPDATE job_payments
		SET status = $1, updated_at = NOW()
		WHERE id = $2
	`

	result, err := r.db.Exec(ctx, query, status, paymentID)
	if err != nil {
		return fmt.Errorf("failed to update job payment status: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("job payment not found")
	}

	return nil
}
