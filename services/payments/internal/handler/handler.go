package handler

type PaymentsHandler struct {
	WalletHandler      *WalletHandler
	TopupHandler       *TopupHandler
	JobPaymentsHandler *JobPaymentsHandler
	AdminHandler       *AdminHandler
	TransactionHandler *TransactionHandler
	PayoutsHandler     *PayoutsHandler
}

func NewPaymentsHandler() *PaymentsHandler {
	return &PaymentsHandler{
		WalletHandler:      NewWalletHandler(),
		TopupHandler:       NewTopupHandler(),
		JobPaymentsHandler: NewJobPaymentsHandler(),
		AdminHandler:       NewAdminHandler(),
		TransactionHandler: NewTransactionHandler(),
		PayoutsHandler:     NewPayoutsHandler(),
	}
}
