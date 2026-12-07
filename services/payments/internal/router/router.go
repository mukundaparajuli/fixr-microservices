package router

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/mukundaparajuli/fixr/payments/internal/handler"
	paymentsmw "github.com/mukundaparajuli/fixr/payments/internal/middleware"
	sharedmiddleware "github.com/mukundaparajuli/fixr/shared/middleware"
)

type RouterDeps struct {
	TopupHandler       *handler.TopupHandler
	WalletHandler      *handler.WalletHandler
	AdminHandler       *handler.AdminHandler
	JobPaymentsHandler *handler.JobPaymentsHandler
	TransactionHandler *handler.TransactionHandler
	PayoutsHandler     *handler.PayoutsHandler
	WalletResolver     *paymentsmw.WalletResolver
	JWTSecret          string
}

func NewRouter(deps RouterDeps) http.Handler {
	r := chi.NewRouter()

	// Global Middlewares
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": "payments"})
	})

	authMiddleware := sharedmiddleware.NewAuthMiddleware(deps.JWTSecret)

	r.Group(func(r chi.Router) {
		r.Use(authMiddleware.Authenticate)
		r.Use(deps.WalletResolver.Resolve)

		// Wallet routes
		r.Route("/wallet", func(r chi.Router) {
			r.Get("/me", deps.WalletHandler.GetWallet)
		})

		// Topup routes
		r.Route("/topup", func(r chi.Router) {
			r.Post("/initiate", deps.TopupHandler.InitiateTopup)
			r.Post("/verify", deps.TopupHandler.VerifyTopup)
			r.Get("/", deps.TopupHandler.GetTopupHistory)
			r.Get("/{id}", deps.TopupHandler.GetTopup)
		})

		// Job payment routes
		r.Route("/job-payments", func(r chi.Router) {
			r.Post("/hold", deps.JobPaymentsHandler.HoldPayment)
			r.Post("/release", deps.JobPaymentsHandler.ReleasePayment)
			r.Post("/refund", deps.JobPaymentsHandler.RefundPayment)
			r.Get("/{request_id}", deps.JobPaymentsHandler.GetPaymentStatus)
		})

		// Payout routes
		r.Route("/payouts", func(r chi.Router) {
			r.Post("/request", deps.PayoutsHandler.CreatePayoutRequest)
			r.Get("/", deps.PayoutsHandler.GetPayoutHistory)
			r.Get("/{id}", deps.PayoutsHandler.GetPayoutDetail)
		})

		// Admin routes
		r.Route("/admin", func(r chi.Router) {
			r.Use(sharedmiddleware.RequireAccountTypes(sharedmiddleware.AdminAccountType))
			r.Get("/wallets/{user_id}", deps.AdminHandler.GetWallet)
			r.Post("/wallets/{user_id}/freeze", deps.AdminHandler.FreezeWallet)
			r.Post("/wallets/{user_id}/unfreeze", deps.AdminHandler.UnfreezeWallet)
			r.Post("/exchange-rates", deps.AdminHandler.SetExchangeRate)
			r.Get("/exchange-rates", deps.AdminHandler.GetExchangeRateHistory)
			r.Post("/payouts/{id}/process", deps.AdminHandler.ProcessPayout)
			r.Post("/payouts/{id}/complete", deps.AdminHandler.CompletePayout)
			r.Post("/payouts/{id}/fail", deps.AdminHandler.FailPayout)
		})

		// Transaction routes
		r.Get("/transactions", deps.TransactionHandler.GetTransactions)
	})
	return r
}
