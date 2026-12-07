package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/mukundaparajuli/fixr/payments/internal/config/model"
	"github.com/mukundaparajuli/fixr/payments/internal/dto"
	"github.com/mukundaparajuli/fixr/payments/internal/repository"
)

type WalletService struct {
	walletRepo *repository.WalletRepository
	txRepo     *repository.BoltTransactionRepository
}

func NewWalletService(walletRepo *repository.WalletRepository, txRepo *repository.BoltTransactionRepository) *WalletService {
	return &WalletService{
		walletRepo: walletRepo,
		txRepo:     txRepo,
	}
}

// GetWallet retrieves a user's wallet.
func (s *WalletService) GetWallet(ctx context.Context, userID uuid.UUID) (*dto.GetWalletResponse, error) {
	wallet, err := s.walletRepo.GetWalletByUserID(ctx, userID)
	if err != nil {
		if isNotFound(err) {
			return nil, ErrWalletNotFound
		}
		return nil, fmt.Errorf("failed to get wallet: %w", err)
	}

	return walletResponse(wallet), nil
}

// GetOrCreateWallet returns the user's wallet, creating it on first use.
func (s *WalletService) GetOrCreateWallet(ctx context.Context, userID uuid.UUID) (*model.Wallet, error) {
	wallet, err := s.walletRepo.GetWalletByUserID(ctx, userID)
	if err == nil {
		return wallet, nil
	}

	if !isNotFound(err) {
		return nil, fmt.Errorf("failed to get wallet: %w", err)
	}

	wallet, err = s.walletRepo.CreateWallet(ctx, userID)
	if err != nil {
		// A concurrent request may have created the wallet first.
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			wallet, err = s.walletRepo.GetWalletByUserID(ctx, userID)
			if err == nil {
				return wallet, nil
			}
		}
		return nil, fmt.Errorf("failed to create wallet: %w", err)
	}

	return wallet, nil
}

// CreateWallet creates a new wallet for a user.
func (s *WalletService) CreateWallet(ctx context.Context, userID uuid.UUID) (*dto.Wallet, error) {
	wallet, err := s.walletRepo.CreateWallet(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to create wallet: %w", err)
	}

	return &dto.Wallet{
		ID:           wallet.ID,
		UserID:       wallet.UserID,
		BoltsBalance: wallet.BoltsBalance,
		IsFrozen:     wallet.IsFrozen,
		CreatedAt:    wallet.CreatedAt.String(),
		UpdatedAt:    wallet.UpdatedAt.String(),
	}, nil
}

// AddBolts adds bolts to a wallet.
func (s *WalletService) AddBolts(ctx context.Context, walletID uuid.UUID, amount float64, txType, referenceID string) error {
	if err := s.walletRepo.AddBolts(ctx, walletID, amount); err != nil {
		if isNotFound(err) {
			return ErrWalletNotFound
		}
		return fmt.Errorf("failed to add bolts: %w", err)
	}

	reference, err := uuid.Parse(referenceID)
	if err != nil {
		return fmt.Errorf("invalid reference id: %w", err)
	}

	tx := &model.BoltTransaction{
		WalletID:    walletID,
		Type:        txType,
		Direction:   "in",
		Amount:      amount,
		ReferenceID: reference,
	}

	if _, err := s.txRepo.CreateTransaction(ctx, tx); err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}

	return nil
}

// DeductBolts deducts bolts from a wallet.
func (s *WalletService) DeductBolts(ctx context.Context, walletID uuid.UUID, amount float64, txType, referenceID string) error {
	if err := s.walletRepo.DeductBolts(ctx, walletID, amount); err != nil {
		return fmt.Errorf("%w: %v", ErrInsufficientBolts, err)
	}

	reference, err := uuid.Parse(referenceID)
	if err != nil {
		return fmt.Errorf("invalid reference id: %w", err)
	}

	tx := &model.BoltTransaction{
		WalletID:    walletID,
		Type:        txType,
		Direction:   "out",
		Amount:      amount,
		ReferenceID: reference,
	}

	if _, err := s.txRepo.CreateTransaction(ctx, tx); err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}

	return nil
}

// FreezeWalletByUserID freezes a wallet identified by its owner.
func (s *WalletService) FreezeWalletByUserID(ctx context.Context, userID uuid.UUID) error {
	wallet, err := s.walletRepo.GetWalletByUserID(ctx, userID)
	if err != nil {
		if isNotFound(err) {
			return ErrWalletNotFound
		}
		return fmt.Errorf("failed to get wallet: %w", err)
	}

	if err := s.walletRepo.FreezeWallet(ctx, wallet.ID); err != nil {
		return fmt.Errorf("failed to freeze wallet: %w", err)
	}
	return nil
}

// UnfreezeWalletByUserID unfreezes a wallet identified by its owner.
func (s *WalletService) UnfreezeWalletByUserID(ctx context.Context, userID uuid.UUID) error {
	wallet, err := s.walletRepo.GetWalletByUserID(ctx, userID)
	if err != nil {
		if isNotFound(err) {
			return ErrWalletNotFound
		}
		return fmt.Errorf("failed to get wallet: %w", err)
	}

	if err := s.walletRepo.UnfreezeWallet(ctx, wallet.ID); err != nil {
		return fmt.Errorf("failed to unfreeze wallet: %w", err)
	}
	return nil
}

// FreezeWallet freezes a wallet by wallet ID.
func (s *WalletService) FreezeWallet(ctx context.Context, walletID uuid.UUID) error {
	if err := s.walletRepo.FreezeWallet(ctx, walletID); err != nil {
		return fmt.Errorf("failed to freeze wallet: %w", err)
	}
	return nil
}

// UnfreezeWallet unfreezes a wallet by wallet ID.
func (s *WalletService) UnfreezeWallet(ctx context.Context, walletID uuid.UUID) error {
	if err := s.walletRepo.UnfreezeWallet(ctx, walletID); err != nil {
		return fmt.Errorf("failed to unfreeze wallet: %w", err)
	}
	return nil
}

func walletResponse(wallet *model.Wallet) *dto.GetWalletResponse {
	return &dto.GetWalletResponse{
		ID:      wallet.ID,
		Balance: wallet.BoltsBalance,
		Frozen:  wallet.IsFrozen,
	}
}
