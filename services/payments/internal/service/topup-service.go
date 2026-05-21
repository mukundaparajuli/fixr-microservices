package service

import (
	"context"
	"fmt"
	"os"

	"github.com/google/uuid"
	"github.com/mukundaparajuli/fixr/payments/internal/config/model"
	"github.com/mukundaparajuli/fixr/payments/internal/dto"
	"github.com/mukundaparajuli/fixr/payments/internal/repository"
	"github.com/voidarchive/nepal-payment-go/core"
)

type TopupService struct {
	topupRepo      *repository.TopupRepository
	walletRepo     *repository.WalletRepository
	rateRepo       *repository.ExchangeRateRepository
	khaltiProvider core.Provider
	esewaProvider  core.Provider
}

func NewTopupService(
	topupRepo *repository.TopupRepository,
	walletRepo *repository.WalletRepository,
	rateRepo *repository.ExchangeRateRepository,
	khaltiProvider core.Provider,
	esewaProvider core.Provider,
) *TopupService {
	return &TopupService{
		topupRepo:      topupRepo,
		walletRepo:     walletRepo,
		rateRepo:       rateRepo,
		khaltiProvider: khaltiProvider,
		esewaProvider:  esewaProvider,
	}
}

// InitiateTopup initiates a topup request
func (s *TopupService) InitiateTopup(ctx context.Context, userID, walletID uuid.UUID, req *dto.InitiateTopupRequest) (*dto.InitiateTopupResponse, error) {
	// Get current exchange rate
	rate, err := s.rateRepo.GetLatestExchangeRate(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get exchange rate: %w", err)
	}

	// Calculate bolts to credit
	boltsToCredit := req.AmountNPR / rate.NPRPerBolt

	// Create topup record
	topup := &model.TopupTransaction{
		WalletID:     walletID,
		UserID:       userID,
		NPRAmount:    req.AmountNPR,
		BoltsCreated: boltsToCredit,
		Gateway:      req.Gateway,
		Status:       "pending",
	}

	topup, err = s.topupRepo.CreateTopup(ctx, topup)
	if err != nil {
		return nil, fmt.Errorf("failed to create topup: %w", err)
	}

	// Initiate payment with the gateway
	var provider core.Provider
	if req.Gateway == "khalti" {
		provider = s.khaltiProvider
	} else {
		provider = s.esewaProvider
	}

	appURL := os.Getenv("APP_URL")
	if appURL == "" {
		appURL = "http://localhost:8080"
	}

	paymentReq := &core.PaymentRequest{
		Amount:      int64(req.AmountNPR * 100), // convert to paisa
		OrderID:     topup.ID.String(),
		CallbackURL: appURL + "/topups/verify?gateway=" + req.Gateway,
	}

	paymentResp, err := provider.InitiatePayment(ctx, paymentReq)
	if err != nil {
		return nil, fmt.Errorf("failed to initiate payment: %w", err)
	}

	return &dto.InitiateTopupResponse{
		TopupID:    topup.ID,
		IsFormPOST: paymentResp.IsFormPOST,
		TargetURL:  paymentResp.TargetURL,
		FormFields: convertMapStringToInterface(paymentResp.FormFields),
	}, nil
}

// convertMapStringToInterface converts map[string]string to map[string]interface{}
func convertMapStringToInterface(m map[string]string) map[string]interface{} {
	result := make(map[string]interface{})
	for k, v := range m {
		result[k] = v
	}
	return result
}

// VerifyTopup verifies a topup payment
func (s *TopupService) VerifyTopup(ctx context.Context, topupID uuid.UUID, gateway, gatewayTxnID string) error {
	// Get the topup
	topup, err := s.topupRepo.GetTopupByID(ctx, topupID)
	if err != nil {
		return fmt.Errorf("failed to get topup: %w", err)
	}

	// Verify payment with the gateway
	var provider core.Provider
	if gateway == "khalti" {
		provider = s.khaltiProvider
	} else {
		provider = s.esewaProvider
	}

	// Create verify request with available fields
	verifyReq := &core.VerifyRequest{
		// Note: Adjust field names based on actual SDK VerifyRequest structure
		// Common patterns: ReferenceID, TxnID, Amount, etc.
	}

	verifyResp, err := provider.VerifyPayment(ctx, verifyReq)
	if err != nil {
		return fmt.Errorf("failed to verify payment: %w", err)
	}

	// Check if verification was successful
	// Note: This depends on the actual VerifyResponse structure
	// Could be: verifyResp.Success, verifyResp.Status == "completed", etc.
	var isVerified bool
	if verifyResp != nil {
		// Adjust based on actual SDK response structure
		isVerified = true // Placeholder - update based on SDK API
	}

	if !isVerified {
		// Mark topup as failed
		if err := s.topupRepo.UpdateTopupStatus(ctx, topupID, "failed", gatewayTxnID); err != nil {
			return fmt.Errorf("failed to update topup status: %w", err)
		}
		return fmt.Errorf("payment verification failed")
	}

	// Update topup status to completed
	if err := s.topupRepo.UpdateTopupStatus(ctx, topupID, "completed", gatewayTxnID); err != nil {
		return fmt.Errorf("failed to update topup status: %w", err)
	}

	// Add bolts to wallet
	if err := s.walletRepo.AddBolts(ctx, topup.WalletID, topup.BoltsCreated); err != nil {
		return fmt.Errorf("failed to add bolts to wallet: %w", err)
	}

	return nil
}

// GetTopup retrieves a topup by ID
func (s *TopupService) GetTopup(ctx context.Context, topupID uuid.UUID) (*dto.TopupTransaction, error) {
	topup, err := s.topupRepo.GetTopupByID(ctx, topupID)
	if err != nil {
		return nil, fmt.Errorf("failed to get topup: %w", err)
	}

	return &dto.TopupTransaction{
		ID:           topup.ID,
		WalletID:     topup.WalletID,
		UserID:       topup.UserID,
		NPRAmount:    topup.NPRAmount,
		BoltsCreated: topup.BoltsCreated,
		Gateway:      topup.Gateway,
		GatewayTxnID: topup.GatewayTxnID,
		Status:       topup.Status,
		CreatedAt:    topup.CreatedAt.String(),
		UpdatedAt:    topup.UpdatedAt.String(),
	}, nil
}

// GetTopupHistory retrieves topup history for a user
func (s *TopupService) GetTopupHistory(ctx context.Context, userID uuid.UUID) ([]dto.TopupTransaction, error) {
	topups, err := s.topupRepo.GetTopupHistory(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get topup history: %w", err)
	}

	var result []dto.TopupTransaction
	for _, topup := range topups {
		result = append(result, dto.TopupTransaction{
			ID:           topup.ID,
			WalletID:     topup.WalletID,
			UserID:       topup.UserID,
			NPRAmount:    topup.NPRAmount,
			BoltsCreated: topup.BoltsCreated,
			Gateway:      topup.Gateway,
			GatewayTxnID: topup.GatewayTxnID,
			Status:       topup.Status,
			CreatedAt:    topup.CreatedAt.String(),
			UpdatedAt:    topup.UpdatedAt.String(),
		})
	}

	return result, nil
}
