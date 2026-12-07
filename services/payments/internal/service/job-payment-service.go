package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/mukundaparajuli/fixr/payments/internal/config/model"
	"github.com/mukundaparajuli/fixr/payments/internal/dto"
	"github.com/mukundaparajuli/fixr/payments/internal/repository"
)

type JobPaymentService struct {
	jobPaymentRepo *repository.JobPaymentRepository
	walletRepo     *repository.WalletRepository
	txRepo         *repository.BoltTransactionRepository
}

func NewJobPaymentService(
	jobPaymentRepo *repository.JobPaymentRepository,
	walletRepo *repository.WalletRepository,
	txRepo *repository.BoltTransactionRepository,
) *JobPaymentService {
	return &JobPaymentService{
		jobPaymentRepo: jobPaymentRepo,
		walletRepo:     walletRepo,
		txRepo:         txRepo,
	}
}

// HoldPayment holds payment for a job request.
func (s *JobPaymentService) HoldPayment(
	ctx context.Context,
	requestID uuid.UUID,
	requesterWallet uuid.UUID,
	fixrUserID uuid.UUID,
	boltsAmount float64,
) (*dto.GetPaymentStatusResponse, error) {
	if boltsAmount <= 0 {
		return nil, fmt.Errorf("%w: bolts_amount must be greater than zero", ErrInvalidRequest)
	}

	wallet, err := s.walletRepo.GetWalletByID(ctx, requesterWallet)
	if err != nil {
		if isNotFound(err) {
			return nil, ErrWalletNotFound
		}
		return nil, fmt.Errorf("failed to get requester wallet: %w", err)
	}
	if wallet.IsFrozen {
		return nil, ErrWalletFrozen
	}
	if wallet.BoltsBalance < boltsAmount {
		return nil, ErrInsufficientBolts
	}

	fixrWallet, err := s.walletRepo.GetWalletByUserID(ctx, fixrUserID)
	if err != nil {
		if isNotFound(err) {
			return nil, fmt.Errorf("%w: fixr wallet not found", ErrWalletNotFound)
		}
		return nil, fmt.Errorf("failed to get fixr wallet: %w", err)
	}
	if fixrWallet.ID == requesterWallet {
		return nil, fmt.Errorf("%w: requester and fixr wallets must differ", ErrInvalidRequest)
	}

	payment := &model.JobPayment{
		RequestID:       requestID,
		RequesterWallet: requesterWallet,
		FixrWallet:      fixrWallet.ID,
		BoltsAmount:     boltsAmount,
		Status:          "held",
	}

	payment, err = s.jobPaymentRepo.CreateJobPayment(ctx, payment)
	if err != nil {
		return nil, fmt.Errorf("failed to create job payment: %w", err)
	}

	if err := s.walletRepo.DeductBolts(ctx, requesterWallet, boltsAmount); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInsufficientBolts, err)
	}

	tx := &model.BoltTransaction{
		WalletID:    requesterWallet,
		Type:        "payment",
		Direction:   "out",
		Amount:      boltsAmount,
		ReferenceID: payment.ID,
	}
	if _, err := s.txRepo.CreateTransaction(ctx, tx); err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	return paymentStatus(payment), nil
}

// ReleasePayment releases payment to fixr on job completion.
func (s *JobPaymentService) ReleasePayment(ctx context.Context, paymentID uuid.UUID) error {
	payment, err := s.getPayment(ctx, paymentID)
	if err != nil {
		return err
	}

	if payment.Status != "held" {
		return ErrPaymentNotInHeldStatus
	}

	if err := s.jobPaymentRepo.UpdateJobPaymentStatus(ctx, paymentID, "completed"); err != nil {
		return fmt.Errorf("failed to update payment status: %w", err)
	}

	if err := s.walletRepo.AddBolts(ctx, payment.FixrWallet, payment.BoltsAmount); err != nil {
		return fmt.Errorf("failed to add bolts to fixr wallet: %w", err)
	}

	tx := &model.BoltTransaction{
		WalletID:    payment.FixrWallet,
		Type:        "payment",
		Direction:   "in",
		Amount:      payment.BoltsAmount,
		ReferenceID: paymentID,
	}
	if _, err := s.txRepo.CreateTransaction(ctx, tx); err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}

	return nil
}

// RefundPayment refunds payment to requester on cancellation.
func (s *JobPaymentService) RefundPayment(ctx context.Context, paymentID uuid.UUID) error {
	payment, err := s.getPayment(ctx, paymentID)
	if err != nil {
		return err
	}

	if payment.Status != "held" {
		return ErrPaymentNotInHeldStatus
	}

	if err := s.jobPaymentRepo.UpdateJobPaymentStatus(ctx, paymentID, "refunded"); err != nil {
		return fmt.Errorf("failed to update payment status: %w", err)
	}

	if err := s.walletRepo.AddBolts(ctx, payment.RequesterWallet, payment.BoltsAmount); err != nil {
		return fmt.Errorf("failed to add bolts back to requester wallet: %w", err)
	}

	tx := &model.BoltTransaction{
		WalletID:    payment.RequesterWallet,
		Type:        "refund",
		Direction:   "in",
		Amount:      payment.BoltsAmount,
		ReferenceID: paymentID,
	}
	if _, err := s.txRepo.CreateTransaction(ctx, tx); err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}

	return nil
}

// GetPaymentStatus retrieves payment status for a request.
func (s *JobPaymentService) GetPaymentStatus(ctx context.Context, requestID uuid.UUID) (*dto.GetPaymentStatusResponse, error) {
	payment, err := s.jobPaymentRepo.GetJobPaymentByRequestID(ctx, requestID)
	if err != nil {
		if isNotFound(err) {
			return nil, ErrPaymentNotFound
		}
		return nil, fmt.Errorf("failed to get payment: %w", err)
	}

	return paymentStatus(payment), nil
}

// ResolvePaymentID returns the supplied payment ID or looks one up by request ID.
func (s *JobPaymentService) ResolvePaymentID(ctx context.Context, paymentID, requestID uuid.UUID) (uuid.UUID, error) {
	if paymentID != uuid.Nil {
		if _, err := s.getPayment(ctx, paymentID); err != nil {
			return uuid.Nil, err
		}
		return paymentID, nil
	}

	if requestID == uuid.Nil {
		return uuid.Nil, fmt.Errorf("%w: payment_id or request_id is required", ErrInvalidRequest)
	}

	payment, err := s.jobPaymentRepo.GetJobPaymentByRequestID(ctx, requestID)
	if err != nil {
		if isNotFound(err) {
			return uuid.Nil, ErrPaymentNotFound
		}
		return uuid.Nil, fmt.Errorf("failed to get payment: %w", err)
	}

	return payment.ID, nil
}

func (s *JobPaymentService) getPayment(ctx context.Context, paymentID uuid.UUID) (*model.JobPayment, error) {
	payment, err := s.jobPaymentRepo.GetJobPaymentByID(ctx, paymentID)
	if err != nil {
		if isNotFound(err) {
			return nil, ErrPaymentNotFound
		}
		return nil, fmt.Errorf("failed to get payment: %w", err)
	}
	return payment, nil
}

func paymentStatus(payment *model.JobPayment) *dto.GetPaymentStatusResponse {
	return &dto.GetPaymentStatusResponse{
		ID:        payment.ID,
		Status:    payment.Status,
		Amount:    payment.BoltsAmount,
		CreatedAt: payment.CreatedAt.String(),
		UpdatedAt: payment.UpdatedAt.String(),
	}
}

// EnsureRequester verifies the wallet is the one that funded the payment.
func (s *JobPaymentService) EnsureRequester(ctx context.Context, paymentID, walletID uuid.UUID) error {
	payment, err := s.getPayment(ctx, paymentID)
	if err != nil {
		return err
	}
	if payment.RequesterWallet != walletID {
		return ErrForbidden
	}
	return nil
}
