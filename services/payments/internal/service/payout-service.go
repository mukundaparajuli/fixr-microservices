package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/mukundaparajuli/fixr/payments/internal/config/model"
	"github.com/mukundaparajuli/fixr/payments/internal/dto"
	"github.com/mukundaparajuli/fixr/payments/internal/repository"
)

type PayoutService struct {
	payoutRepo *repository.PayoutRepository
	walletRepo *repository.WalletRepository
	rateRepo   *repository.ExchangeRateRepository
	txRepo     *repository.BoltTransactionRepository
}

func NewPayoutService(
	payoutRepo *repository.PayoutRepository,
	walletRepo *repository.WalletRepository,
	rateRepo *repository.ExchangeRateRepository,
	txRepo *repository.BoltTransactionRepository,
) *PayoutService {
	return &PayoutService{
		payoutRepo: payoutRepo,
		walletRepo: walletRepo,
		rateRepo:   rateRepo,
		txRepo:     txRepo,
	}
}

// CreatePayoutRequest creates a new payout request
func (s *PayoutService) CreatePayoutRequest(ctx context.Context, walletID uuid.UUID, req *dto.CreatePayoutRequest) (*dto.PayoutDetailResponse, error) {
	// Get wallet to verify balance
	wallet, err := s.walletRepo.GetWalletByID(ctx, walletID)
	if err != nil {
		return nil, fmt.Errorf("failed to get wallet: %w", err)
	}

	if wallet.BoltsBalance < req.BoltsAmount {
		return nil, fmt.Errorf("insufficient bolts balance")
	}

	// Get current exchange rate
	rate, err := s.rateRepo.GetLatestExchangeRate(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get exchange rate: %w", err)
	}

	// Calculate NPR amount
	nprAmount := req.BoltsAmount * rate.NPRPerBolt

	// Create payout request
	payout := &model.PayoutRequest{
		WalletID:       walletID,
		BoltsRequested: req.BoltsAmount,
		NPRAmount:      nprAmount,
		BankAccount:    req.BankAccount,
		Status:         "pending",
	}

	payout, err = s.payoutRepo.CreatePayoutRequest(ctx, payout)
	if err != nil {
		return nil, fmt.Errorf("failed to create payout request: %w", err)
	}

	// Deduct bolts from wallet
	if err := s.walletRepo.DeductBolts(ctx, walletID, req.BoltsAmount); err != nil {
		return nil, fmt.Errorf("failed to deduct bolts: %w", err)
	}

	// Create transaction record
	tx := &model.BoltTransaction{
		WalletID:    walletID,
		Type:        "payout",
		Direction:   "out",
		Amount:      req.BoltsAmount,
		ReferenceID: payout.ID,
	}
	if _, err := s.txRepo.CreateTransaction(ctx, tx); err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	return &dto.PayoutDetailResponse{
		ID:          payout.ID,
		BoltsAmount: payout.BoltsRequested,
		NPRAmount:   payout.NPRAmount,
		BankAccount: payout.BankAccount,
		Status:      payout.Status,
		CreatedAt:   payout.CreatedAt.String(),
		UpdatedAt:   payout.UpdatedAt.String(),
	}, nil
}

// GetPayoutHistory retrieves payout history for a wallet
func (s *PayoutService) GetPayoutHistory(ctx context.Context, walletID uuid.UUID) (*dto.PayoutHistoryResponse, error) {
	payouts, err := s.payoutRepo.GetPayoutHistoryByWallet(ctx, walletID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payout history: %w", err)
	}

	var result []dto.PayoutRequest
	for _, payout := range payouts {
		result = append(result, dto.PayoutRequest{
			ID:             payout.ID,
			WalletID:       payout.WalletID,
			BoltsRequested: payout.BoltsRequested,
			NPRAmount:      payout.NPRAmount,
			BankAccount:    payout.BankAccount,
			Status:         payout.Status,
			FailureReason:  payout.FailureReason,
			ProcessedAt:    (*string)(nil),
			CompletedAt:    (*string)(nil),
			CreatedAt:      payout.CreatedAt.String(),
			UpdatedAt:      payout.UpdatedAt.String(),
		})
	}

	return &dto.PayoutHistoryResponse{
		Payouts: result,
	}, nil
}

// GetPayoutDetail retrieves a single payout detail
func (s *PayoutService) GetPayoutDetail(ctx context.Context, payoutID uuid.UUID) (*dto.PayoutDetailResponse, error) {
	payout, err := s.payoutRepo.GetPayoutByID(ctx, payoutID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payout: %w", err)
	}

	return &dto.PayoutDetailResponse{
		ID:            payout.ID,
		BoltsAmount:   payout.BoltsRequested,
		NPRAmount:     payout.NPRAmount,
		BankAccount:   payout.BankAccount,
		Status:        payout.Status,
		FailureReason: payout.FailureReason,
		CreatedAt:     payout.CreatedAt.String(),
		UpdatedAt:     payout.UpdatedAt.String(),
	}, nil
}

// ProcessPayout marks payout as processing
func (s *PayoutService) ProcessPayout(ctx context.Context, payoutID uuid.UUID) error {
	return s.payoutRepo.MarkPayoutAsProcessing(ctx, payoutID)
}

// CompletePayout marks payout as completed
func (s *PayoutService) CompletePayout(ctx context.Context, payoutID uuid.UUID) error {
	return s.payoutRepo.MarkPayoutAsCompleted(ctx, payoutID)
}

// FailPayout marks payout as failed
func (s *PayoutService) FailPayout(ctx context.Context, payoutID uuid.UUID, reason string) error {
	return s.payoutRepo.UpdatePayoutStatus(ctx, payoutID, "failed", reason)
}
