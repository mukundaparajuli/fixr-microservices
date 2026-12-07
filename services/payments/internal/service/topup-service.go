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
	txRepo         *repository.BoltTransactionRepository
	khaltiProvider core.Provider
	esewaProvider  core.Provider
}

func NewTopupService(
	topupRepo *repository.TopupRepository,
	walletRepo *repository.WalletRepository,
	rateRepo *repository.ExchangeRateRepository,
	txRepo *repository.BoltTransactionRepository,
	khaltiProvider core.Provider,
	esewaProvider core.Provider,
) *TopupService {
	return &TopupService{
		topupRepo:      topupRepo,
		walletRepo:     walletRepo,
		rateRepo:       rateRepo,
		txRepo:         txRepo,
		khaltiProvider: khaltiProvider,
		esewaProvider:  esewaProvider,
	}
}

// InitiateTopup initiates a topup request.
func (s *TopupService) InitiateTopup(ctx context.Context, userID, walletID uuid.UUID, req *dto.InitiateTopupRequest) (*dto.InitiateTopupResponse, error) {
	if req == nil || req.AmountNPR <= 0 {
		return nil, fmt.Errorf("%w: amount_npr must be greater than zero", ErrInvalidRequest)
	}

	provider, err := s.provider(req.Gateway)
	if err != nil {
		return nil, err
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

	rate, err := s.rateRepo.GetLatestExchangeRate(ctx)
	if err != nil {
		if isNotFound(err) {
			return nil, ErrExchangeRateNotFound
		}
		return nil, fmt.Errorf("failed to get exchange rate: %w", err)
	}

	boltsToCredit := req.AmountNPR / rate.NPRPerBolt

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

	appURL := os.Getenv("APP_URL")
	if appURL == "" {
		appURL = "http://localhost:8080"
	}

	paymentReq := &core.PaymentRequest{
		Amount:      gatewayAmount(req.Gateway, req.AmountNPR),
		Currency:    "NPR",
		OrderID:     topup.ID.String(),
		Description: "Fixr bolt topup",
		CallbackURL: fmt.Sprintf("%s/payments/topup/verify?gateway=%s", appURL, req.Gateway),
	}

	paymentResp, err := provider.InitiatePayment(ctx, paymentReq)
	if err != nil {
		_ = s.topupRepo.UpdateTopupStatus(ctx, topup.ID, "failed", "")
		return nil, fmt.Errorf("failed to initiate payment: %w", err)
	}

	return &dto.InitiateTopupResponse{
		TopupID:    topup.ID,
		IsFormPOST: paymentResp.IsFormPOST,
		TargetURL:  paymentResp.TargetURL,
		FormFields: convertMapStringToInterface(paymentResp.FormFields),
	}, nil
}

// VerifyTopup verifies the gateway callback and credits the wallet exactly once.
func (s *TopupService) VerifyTopup(ctx context.Context, topupID uuid.UUID, gateway string, params map[string]string) error {
	topup, err := s.topupRepo.GetTopupByID(ctx, topupID)
	if err != nil {
		if isNotFound(err) {
			return ErrTopupNotFound
		}
		return fmt.Errorf("failed to get topup: %w", err)
	}

	if topup.Status == "completed" {
		return nil
	}
	if topup.Status == "failed" {
		return fmt.Errorf("%w: topup already failed", ErrPaymentVerification)
	}

	if gateway == "" {
		gateway = topup.Gateway
	}

	provider, err := s.provider(gateway)
	if err != nil {
		return err
	}

	verifyResp, err := provider.VerifyPayment(ctx, &core.VerifyRequest{
		EncodedParams:    params,
		OriginalOrderID:  topup.ID.String(),
		ExpectedAmount:   gatewayAmount(gateway, topup.NPRAmount),
		ExpectedCurrency: "NPR",
	})
	if err != nil {
		return fmt.Errorf("%w: %v", ErrPaymentVerification, err)
	}

	if verifyResp == nil || !verifyResp.Success || verifyResp.Status != core.StatusComplete {
		_ = s.topupRepo.UpdateTopupStatus(ctx, topup.ID, "failed", gatewayTxnID(verifyResp))
		return ErrPaymentVerification
	}

	if err := s.topupRepo.UpdateTopupStatus(ctx, topup.ID, "completed", gatewayTxnID(verifyResp)); err != nil {
		return fmt.Errorf("failed to update topup status: %w", err)
	}

	if err := s.walletRepo.AddBolts(ctx, topup.WalletID, topup.BoltsCreated); err != nil {
		return fmt.Errorf("failed to add bolts to wallet: %w", err)
	}

	tx := &model.BoltTransaction{
		WalletID:    topup.WalletID,
		Type:        "topup",
		Direction:   "in",
		Amount:      topup.BoltsCreated,
		ReferenceID: topup.ID,
	}
	if _, err := s.txRepo.CreateTransaction(ctx, tx); err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}

	return nil
}

// GetTopup retrieves a topup by ID.
func (s *TopupService) GetTopup(ctx context.Context, topupID uuid.UUID) (*dto.TopupTransaction, error) {
	topup, err := s.topupRepo.GetTopupByID(ctx, topupID)
	if err != nil {
		if isNotFound(err) {
			return nil, ErrTopupNotFound
		}
		return nil, fmt.Errorf("failed to get topup: %w", err)
	}

	return topupDTO(topup), nil
}

// GetTopupHistory retrieves topup history for a user.
func (s *TopupService) GetTopupHistory(ctx context.Context, userID uuid.UUID) ([]dto.TopupTransaction, error) {
	topups, err := s.topupRepo.GetTopupHistory(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get topup history: %w", err)
	}

	result := make([]dto.TopupTransaction, 0, len(topups))
	for _, topup := range topups {
		result = append(result, *topupDTO(&topup))
	}

	return result, nil
}

func (s *TopupService) provider(gateway string) (core.Provider, error) {
	switch gateway {
	case "khalti":
		return s.khaltiProvider, nil
	case "esewa":
		return s.esewaProvider, nil
	default:
		return nil, fmt.Errorf("%w: unsupported gateway %q", ErrInvalidRequest, gateway)
	}
}

// gatewayAmount converts NPR into the unit expected by each provider.
// Khalti expects paisa; eSewa expects rupees.
func gatewayAmount(gateway string, amountNPR float64) int64 {
	if gateway == "khalti" {
		return int64(amountNPR * 100)
	}
	return int64(amountNPR)
}

func gatewayTxnID(resp *core.VerifyResponse) string {
	if resp == nil {
		return ""
	}
	return resp.TransactionID
}

func topupDTO(topup *model.TopupTransaction) *dto.TopupTransaction {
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
	}
}

// convertMapStringToInterface converts map[string]string to map[string]interface{}.
func convertMapStringToInterface(m map[string]string) map[string]interface{} {
	result := make(map[string]interface{}, len(m))
	for k, v := range m {
		result[k] = v
	}
	return result
}
