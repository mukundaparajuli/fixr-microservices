package service

import (
	"context"
	"fmt"
	"time"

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

// CreatePayoutRequest creates a new payout request.
func (s *PayoutService) CreatePayoutRequest(ctx context.Context, walletID uuid.UUID, req *dto.CreatePayoutRequest) (*dto.PayoutDetailResponse, error) {
	if req == nil || req.BoltsAmount <= 0 {
		return nil, fmt.Errorf("%w: bolts_amount must be greater than zero", ErrInvalidRequest)
	}

	wallet, err := s.walletRepo.GetWalletByID(ctx, walletID)
	if err != nil {
		if isNotFound(err) {
			return nil, ErrWalletNotFound
		}
		return nil, fmt.Errorf("failed to get wallet: %w", err)
	}
	if wallet.IsFrozen {
		return nil, ErrWalletFrozen
	}
	if wallet.BoltsBalance < req.BoltsAmount {
		return nil, ErrInsufficientBolts
	}

	rate, err := s.rateRepo.GetLatestExchangeRate(ctx)
	if err != nil {
		if isNotFound(err) {
			return nil, ErrExchangeRateNotFound
		}
		return nil, fmt.Errorf("failed to get exchange rate: %w", err)
	}

	nprAmount := req.BoltsAmount * rate.NPRPerBolt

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

	if err := s.walletRepo.DeductBolts(ctx, walletID, req.BoltsAmount); err != nil {
		if isNotFound(err) {
			return nil, ErrInsufficientBolts
		}
		return nil, fmt.Errorf("%w: %v", ErrInsufficientBolts, err)
	}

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

	return payoutDetail(payout), nil
}

// GetPayoutHistory retrieves payout history for a wallet.
func (s *PayoutService) GetPayoutHistory(ctx context.Context, walletID uuid.UUID) (*dto.PayoutHistoryResponse, error) {
	payouts, err := s.payoutRepo.GetPayoutHistoryByWallet(ctx, walletID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payout history: %w", err)
	}

	result := make([]dto.PayoutRequest, 0, len(payouts))
	for _, payout := range payouts {
		result = append(result, dto.PayoutRequest{
			ID:             payout.ID,
			WalletID:       payout.WalletID,
			BoltsRequested: payout.BoltsRequested,
			NPRAmount:      payout.NPRAmount,
			BankAccount:    payout.BankAccount,
			Status:         payout.Status,
			FailureReason:  payout.FailureReason,
			ProcessedAt:    timeString(payout.ProcessedAt),
			CompletedAt:    timeString(payout.CompletedAt),
			CreatedAt:      payout.CreatedAt.String(),
			UpdatedAt:      payout.UpdatedAt.String(),
		})
	}

	return &dto.PayoutHistoryResponse{Payouts: result}, nil
}

// GetPayoutDetail retrieves a single payout detail.
func (s *PayoutService) GetPayoutDetail(ctx context.Context, payoutID uuid.UUID) (*dto.PayoutDetailResponse, error) {
	payout, err := s.payoutRepo.GetPayoutByID(ctx, payoutID)
	if err != nil {
		if isNotFound(err) {
			return nil, ErrPayoutNotFound
		}
		return nil, fmt.Errorf("failed to get payout: %w", err)
	}

	return payoutDetail(payout), nil
}

// ProcessPayout marks payout as processing.
func (s *PayoutService) ProcessPayout(ctx context.Context, payoutID uuid.UUID) error {
	if err := s.payoutRepo.MarkPayoutAsProcessing(ctx, payoutID); err != nil {
		if isNotFound(err) {
			return ErrPayoutNotFound
		}
		return fmt.Errorf("failed to process payout: %w", err)
	}
	return nil
}

// CompletePayout marks payout as completed.
func (s *PayoutService) CompletePayout(ctx context.Context, payoutID uuid.UUID) error {
	if err := s.payoutRepo.MarkPayoutAsCompleted(ctx, payoutID); err != nil {
		if isNotFound(err) {
			return ErrPayoutNotFound
		}
		return fmt.Errorf("failed to complete payout: %w", err)
	}
	return nil
}

// FailPayout marks payout as failed.
func (s *PayoutService) FailPayout(ctx context.Context, payoutID uuid.UUID, reason string) error {
	if err := s.payoutRepo.UpdatePayoutStatus(ctx, payoutID, "failed", reason); err != nil {
		if isNotFound(err) {
			return ErrPayoutNotFound
		}
		return fmt.Errorf("failed to fail payout: %w", err)
	}
	return nil
}

func payoutDetail(payout *model.PayoutRequest) *dto.PayoutDetailResponse {
	return &dto.PayoutDetailResponse{
		ID:            payout.ID,
		BoltsAmount:   payout.BoltsRequested,
		NPRAmount:     payout.NPRAmount,
		BankAccount:   payout.BankAccount,
		Status:        payout.Status,
		FailureReason: payout.FailureReason,
		CreatedAt:     payout.CreatedAt.String(),
		UpdatedAt:     payout.UpdatedAt.String(),
	}
}

func timeString(value *time.Time) *string {
	if value == nil {
		return nil
	}
	formatted := value.String()
	return &formatted
}
