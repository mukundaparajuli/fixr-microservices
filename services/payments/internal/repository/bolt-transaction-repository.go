package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mukundaparajuli/fixr/payments/internal/config/model"
)

type BoltTransactionRepository struct {
	db *pgxpool.Pool
}

func NewBoltTransactionRepository(db *pgxpool.Pool) *BoltTransactionRepository {
	return &BoltTransactionRepository{db: db}
}

// CreateTransaction creates a new bolt transaction
func (r *BoltTransactionRepository) CreateTransaction(ctx context.Context, tx *model.BoltTransaction) (*model.BoltTransaction, error) {
	tx.ID = uuid.New()

	query := `
		INSERT INTO bolt_transactions (id, wallet_id, type, direction, amount, reference_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW())
		RETURNING id, wallet_id, type, direction, amount, reference_id, created_at
	`

	err := r.db.QueryRow(ctx, query, tx.ID, tx.WalletID, tx.Type, tx.Direction, tx.Amount, tx.ReferenceID).
		Scan(&tx.ID, &tx.WalletID, &tx.Type, &tx.Direction, &tx.Amount, &tx.ReferenceID, &tx.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	return tx, nil
}

// GetTransactionsByWallet retrieves transactions for a wallet
func (r *BoltTransactionRepository) GetTransactionsByWallet(ctx context.Context, walletID uuid.UUID) ([]model.BoltTransaction, error) {
	query := `
		SELECT id, wallet_id, type, direction, amount, reference_id, created_at
		FROM bolt_transactions
		WHERE wallet_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, walletID)
	if err != nil {
		return nil, fmt.Errorf("failed to get transactions: %w", err)
	}
	defer rows.Close()

	var txs []model.BoltTransaction
	for rows.Next() {
		var tx model.BoltTransaction
		err := rows.Scan(&tx.ID, &tx.WalletID, &tx.Type, &tx.Direction, &tx.Amount, &tx.ReferenceID, &tx.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan transaction: %w", err)
		}
		txs = append(txs, tx)
	}

	return txs, nil
}

// GetTransactionByID retrieves a transaction by ID
func (r *BoltTransactionRepository) GetTransactionByID(ctx context.Context, txID uuid.UUID) (*model.BoltTransaction, error) {
	tx := &model.BoltTransaction{}

	query := `
		SELECT id, wallet_id, type, direction, amount, reference_id, created_at
		FROM bolt_transactions
		WHERE id = $1
	`

	err := r.db.QueryRow(ctx, query, txID).
		Scan(&tx.ID, &tx.WalletID, &tx.Type, &tx.Direction, &tx.Amount, &tx.ReferenceID, &tx.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}

	return tx, nil
}
