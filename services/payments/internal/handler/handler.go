package handler

import (
	"github.com/mukundaparajuli/fixr/payments/internal/repository"
	"github.com/mukundaparajuli/fixr/payments/internal/service"
	"github.com/voidarchive/nepal-payment-go/core"
)

type PaymentsHandler struct {
	WalletHandler      *WalletHandler
	TopupHandler       *TopupHandler
	JobPaymentsHandler *JobPaymentsHandler
	AdminHandler       *AdminHandler
	TransactionHandler *TransactionHandler
	PayoutsHandler     *PayoutsHandler
	WalletService      *service.WalletService
}

func NewPaymentsHandler(
	walletRepo *repository.WalletRepository,
	topupRepo *repository.TopupRepository,
	jobPaymentRepo *repository.JobPaymentRepository,
	payoutRepo *repository.PayoutRepository,
	exchangeRateRepo *repository.ExchangeRateRepository,
	txRepo *repository.BoltTransactionRepository,
	khaltiProvider core.Provider,
	esewaProvider core.Provider,
) *PaymentsHandler {
	// Initialize services
	walletService := service.NewWalletService(walletRepo, txRepo)
	topupService := service.NewTopupService(topupRepo, walletRepo, exchangeRateRepo, txRepo, khaltiProvider, esewaProvider)
	jobPaymentService := service.NewJobPaymentService(jobPaymentRepo, walletRepo, txRepo)
	payoutService := service.NewPayoutService(payoutRepo, walletRepo, exchangeRateRepo, txRepo)
	exchangeRateService := service.NewExchangeRateService(exchangeRateRepo)

	return &PaymentsHandler{
		WalletHandler:      NewWalletHandler(walletService),
		TopupHandler:       NewTopupHandler(topupService),
		JobPaymentsHandler: NewJobPaymentsHandler(jobPaymentService),
		AdminHandler:       NewAdminHandler(walletService, exchangeRateService, payoutService),
		TransactionHandler: NewTransactionHandler(txRepo),
		PayoutsHandler:     NewPayoutsHandler(payoutService),
		WalletService:      walletService,
	}
}
