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

// HoldPayment holds payment for a job request
func (s *JobPaymentService) HoldPayment(ctx context.Context, requestID uuid.UUID, requesterWallet, fixrWallet uuid.UUID, boltsAmount float64) (*dto.GetPaymentStatusResponse, error) {
	// Verify requester has sufficient balance
	wallet, err := s.walletRepo.GetWalletByID(ctx, requesterWallet)
	if err != nil {
		return nil, fmt.Errorf("failed to get requester wallet: %w", err)
	}

	if wallet.BoltsBalance < boltsAmount {
		return nil, fmt.Errorf("insufficient balance")
	}

	// Create job payment record
	payment := &model.JobPayment{
		RequestID:       requestID,
		RequesterWallet: requesterWallet,
		FixrWallet:      fixrWallet,
		BoltsAmount:     boltsAmount,
		Status:          "held",
	}

	payment, err = s.jobPaymentRepo.CreateJobPayment(ctx, payment)
	if err != nil {
		return nil, fmt.Errorf("failed to create job payment: %w", err)
	}

	// Deduct bolts from requester wallet
	if err := s.walletRepo.DeductBolts(ctx, requesterWallet, boltsAmount); err != nil {
		return nil, fmt.Errorf("failed to deduct bolts: %w", err)
	}

	// Create transaction records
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

	return &dto.GetPaymentStatusResponse{
		ID:        payment.ID,
		Status:    payment.Status,
		Amount:    payment.BoltsAmount,
		CreatedAt: payment.CreatedAt.String(),
		UpdatedAt: payment.UpdatedAt.String(),
	}, nil
}

// ReleasePayment releases payment to fixr on job completion
func (s *JobPaymentService) ReleasePayment(ctx context.Context, paymentID uuid.UUID) error {
	// Get payment
	payment, err := s.jobPaymentRepo.GetJobPaymentByID(ctx, paymentID)
	if err != nil {
		return fmt.Errorf("failed to get payment: %w", err)
	}

	if payment.Status != "held" {
		return fmt.Errorf("payment is not in held status")
	}

	// Update payment status to completed
	if err := s.jobPaymentRepo.UpdateJobPaymentStatus(ctx, paymentID, "completed"); err != nil {
		return fmt.Errorf("failed to update payment status: %w", err)
	}

	// Add bolts to fixr wallet
	if err := s.walletRepo.AddBolts(ctx, payment.FixrWallet, payment.BoltsAmount); err != nil {
		return fmt.Errorf("failed to add bolts to fixr wallet: %w", err)
	}

	// Create transaction record for fixr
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

// RefundPayment refunds payment to requester on cancellation
func (s *JobPaymentService) RefundPayment(ctx context.Context, paymentID uuid.UUID) error {
	// Get payment
	payment, err := s.jobPaymentRepo.GetJobPaymentByID(ctx, paymentID)
	if err != nil {
		return fmt.Errorf("failed to get payment: %w", err)
	}

	if payment.Status != "held" {
		return fmt.Errorf("payment is not in held status, cannot refund")
	}

	// Update payment status to refunded
	if err := s.jobPaymentRepo.UpdateJobPaymentStatus(ctx, paymentID, "refunded"); err != nil {
		return fmt.Errorf("failed to update payment status: %w", err)
	}

	// Add bolts back to requester wallet
	if err := s.walletRepo.AddBolts(ctx, payment.RequesterWallet, payment.BoltsAmount); err != nil {
		return fmt.Errorf("failed to add bolts back to requester wallet: %w", err)
	}

	// Create transaction record for refund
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

// GetPaymentStatus retrieves payment status for a request
func (s *JobPaymentService) GetPaymentStatus(ctx context.Context, requestID uuid.UUID) (*dto.GetPaymentStatusResponse, error) {
	payment, err := s.jobPaymentRepo.GetJobPaymentByRequestID(ctx, requestID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment: %w", err)
	}

	return &dto.GetPaymentStatusResponse{
		ID:        payment.ID,
		Status:    payment.Status,
		Amount:    payment.BoltsAmount,
		CreatedAt: payment.CreatedAt.String(),
		UpdatedAt: payment.UpdatedAt.String(),
	}, nil
}
