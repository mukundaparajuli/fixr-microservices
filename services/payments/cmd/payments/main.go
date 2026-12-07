package main

import (
	"fmt"
	"net/http"

	"github.com/mukundaparajuli/fixr/payments/internal/config"
	"github.com/mukundaparajuli/fixr/payments/internal/database"
	"github.com/mukundaparajuli/fixr/payments/internal/handler"
	"github.com/mukundaparajuli/fixr/payments/internal/middleware"
	"github.com/mukundaparajuli/fixr/payments/internal/payment"
	"github.com/mukundaparajuli/fixr/payments/internal/repository"
	"github.com/mukundaparajuli/fixr/payments/internal/router"
	"github.com/mukundaparajuli/fixr/shared/logger"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Printf("Error loading config: %v\n", err)
		return
	}

	log := logger.NewLogger(logger.LoggerConfig{
		ServiceName: cfg.Service.ServiceName,
		Environment: cfg.Primary.Env,
		LogLevel:    cfg.Primary.LogLevel,
	})
	log.Info().Msg("PaymentsService is starting up...")

	// connect to the database
	db, err := database.New(cfg, &log)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer db.Close()
	log.Info().Msg("Successfully connected to the database")

	// Initialize payment providers
	khaltiProvider, err := payment.NewKhaltiProvider()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize Khalti provider")
	}

	esewaProvider, err := payment.NewEsewaProvider()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize Esewa provider")
	}

	// Initialize repositories
	walletRepo := repository.NewWalletRepository(db.Pool)
	topupRepo := repository.NewTopupRepository(db.Pool)
	jobPaymentRepo := repository.NewJobPaymentRepository(db.Pool)
	payoutRepo := repository.NewPayoutRepository(db.Pool)
	exchangeRateRepo := repository.NewExchangeRateRepository(db.Pool)
	txRepo := repository.NewBoltTransactionRepository(db.Pool)

	// Initialize handlers with repositories and providers
	paymentsHandler := handler.NewPaymentsHandler(
		walletRepo,
		topupRepo,
		jobPaymentRepo,
		payoutRepo,
		exchangeRateRepo,
		txRepo,
		khaltiProvider,
		esewaProvider,
	)

	// Initialize router
	router := router.NewRouter(router.RouterDeps{
		TopupHandler:       paymentsHandler.TopupHandler,
		WalletHandler:      paymentsHandler.WalletHandler,
		AdminHandler:       paymentsHandler.AdminHandler,
		JobPaymentsHandler: paymentsHandler.JobPaymentsHandler,
		TransactionHandler: paymentsHandler.TransactionHandler,
		PayoutsHandler:     paymentsHandler.PayoutsHandler,
		WalletResolver:     middleware.NewWalletResolver(paymentsHandler.WalletService),
		JWTSecret:          cfg.JWT.JWTSecret,
	})

	log.Info().Msgf("PaymentsService is running on port %d", cfg.Server.Port)
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: router,
	}

	if err := srv.ListenAndServe(); err != nil {
		log.Fatal().Err(err).Msg("Failed to start server")
	}
}
