package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mukundaparajuli/fixr/payments/internal/config/model"
)

type WalletRepository struct {
	db *pgxpool.Pool
}

func NewWalletRepository(db *pgxpool.Pool) *WalletRepository {
	return &WalletRepository{db: db}
}

// CreateWallet creates a new wallet for a user
func (r *WalletRepository) CreateWallet(ctx context.Context, userID uuid.UUID) (*model.Wallet, error) {
	wallet := &model.Wallet{
		ID:           uuid.New(),
		UserID:       userID,
		BoltsBalance: 0,
		IsFrozen:     false,
	}

	query := `
		INSERT INTO wallets (id, user_id, bolts_balance, is_frozen, created_at, updated_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW())
		RETURNING id, user_id, bolts_balance, is_frozen, created_at, updated_at
	`

	err := r.db.QueryRow(ctx, query, wallet.ID, wallet.UserID, wallet.BoltsBalance, wallet.IsFrozen).
		Scan(&wallet.ID, &wallet.UserID, &wallet.BoltsBalance, &wallet.IsFrozen, &wallet.CreatedAt, &wallet.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create wallet: %w", err)
	}

	return wallet, nil
}

// GetWalletByUserID retrieves a wallet by user ID
func (r *WalletRepository) GetWalletByUserID(ctx context.Context, userID uuid.UUID) (*model.Wallet, error) {
	wallet := &model.Wallet{}

	query := `
		SELECT id, user_id, bolts_balance, is_frozen, created_at, updated_at
		FROM wallets
		WHERE user_id = $1
	`

	err := r.db.QueryRow(ctx, query, userID).
		Scan(&wallet.ID, &wallet.UserID, &wallet.BoltsBalance, &wallet.IsFrozen, &wallet.CreatedAt, &wallet.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to get wallet: %w", err)
	}

	return wallet, nil
}

// GetWalletByID retrieves a wallet by ID
func (r *WalletRepository) GetWalletByID(ctx context.Context, walletID uuid.UUID) (*model.Wallet, error) {
	wallet := &model.Wallet{}

	query := `
		SELECT id, user_id, bolts_balance, is_frozen, created_at, updated_at
		FROM wallets
		WHERE id = $1
	`

	err := r.db.QueryRow(ctx, query, walletID).
		Scan(&wallet.ID, &wallet.UserID, &wallet.BoltsBalance, &wallet.IsFrozen, &wallet.CreatedAt, &wallet.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to get wallet: %w", err)
	}

	return wallet, nil
}

// AddBolts adds bolts to wallet
func (r *WalletRepository) AddBolts(ctx context.Context, walletID uuid.UUID, amount float64) error {
	query := `
		UPDATE wallets
		SET bolts_balance = bolts_balance + $1, updated_at = NOW()
		WHERE id = $2
	`

	result, err := r.db.Exec(ctx, query, amount, walletID)
	if err != nil {
		return fmt.Errorf("failed to add bolts: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("wallet not found")
	}

	return nil
}

// DeductBolts deducts bolts from wallet
func (r *WalletRepository) DeductBolts(ctx context.Context, walletID uuid.UUID, amount float64) error {
	query := `
		UPDATE wallets
		SET bolts_balance = bolts_balance - $1, updated_at = NOW()
		WHERE id = $2 AND bolts_balance >= $1
	`

	result, err := r.db.Exec(ctx, query, amount, walletID)
	if err != nil {
		return fmt.Errorf("failed to deduct bolts: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("insufficient balance or wallet not found")
	}

	return nil
}

// FreezeWallet freezes a wallet
func (r *WalletRepository) FreezeWallet(ctx context.Context, walletID uuid.UUID) error {
	query := `
		UPDATE wallets
		SET is_frozen = true, updated_at = NOW()
		WHERE id = $1
	`

	result, err := r.db.Exec(ctx, query, walletID)
	if err != nil {
		return fmt.Errorf("failed to freeze wallet: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("wallet not found")
	}

	return nil
}

// UnfreezeWallet unfreezes a wallet
func (r *WalletRepository) UnfreezeWallet(ctx context.Context, walletID uuid.UUID) error {
	query := `
		UPDATE wallets
		SET is_frozen = false, updated_at = NOW()
		WHERE id = $1
	`

	result, err := r.db.Exec(ctx, query, walletID)
	if err != nil {
		return fmt.Errorf("failed to unfreeze wallet: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("wallet not found")
	}

	return nil
}
