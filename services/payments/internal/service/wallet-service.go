package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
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

// GetWallet retrieves a user's wallet
func (s *WalletService) GetWallet(ctx context.Context, userID uuid.UUID) (*dto.GetWalletResponse, error) {
	wallet, err := s.walletRepo.GetWalletByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get wallet: %w", err)
	}

	return &dto.GetWalletResponse{
		ID:      wallet.ID,
		Balance: wallet.BoltsBalance,
		Frozen:  wallet.IsFrozen,
	}, nil
}

// CreateWallet creates a new wallet for a user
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

// AddBolts adds bolts to a wallet
func (s *WalletService) AddBolts(ctx context.Context, walletID uuid.UUID, amount float64, txType, referenceID string) error {
	// Update wallet balance
	if err := s.walletRepo.AddBolts(ctx, walletID, amount); err != nil {
		return fmt.Errorf("failed to add bolts: %w", err)
	}

	// Create bolt transaction record
	tx := &model.BoltTransaction{
		WalletID:    walletID,
		Type:        txType,
		Direction:   "in",
		Amount:      amount,
		ReferenceID: uuid.MustParse(referenceID),
	}

	if _, err := s.txRepo.CreateTransaction(ctx, tx); err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}

	return nil
}

// DeductBolts deducts bolts from a wallet
func (s *WalletService) DeductBolts(ctx context.Context, walletID uuid.UUID, amount float64, txType, referenceID string) error {
	// Update wallet balance
	if err := s.walletRepo.DeductBolts(ctx, walletID, amount); err != nil {
		return fmt.Errorf("failed to deduct bolts: %w", err)
	}

	// Create bolt transaction record
	tx := &model.BoltTransaction{
		WalletID:    walletID,
		Type:        txType,
		Direction:   "out",
		Amount:      amount,
		ReferenceID: uuid.MustParse(referenceID),
	}

	if _, err := s.txRepo.CreateTransaction(ctx, tx); err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}

	return nil
}

// FreezeWallet freezes a wallet
func (s *WalletService) FreezeWallet(ctx context.Context, walletID uuid.UUID) error {
	if err := s.walletRepo.FreezeWallet(ctx, walletID); err != nil {
		return fmt.Errorf("failed to freeze wallet: %w", err)
	}
	return nil
}

// UnfreezeWallet unfreezes a wallet
func (s *WalletService) UnfreezeWallet(ctx context.Context, walletID uuid.UUID) error {
	if err := s.walletRepo.UnfreezeWallet(ctx, walletID); err != nil {
		return fmt.Errorf("failed to unfreeze wallet: %w", err)
	}
	return nil
}
