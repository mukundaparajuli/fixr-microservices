package service

import "errors"

var (
	ErrInsufficientBalance    = errors.New("insufficient balance")
	ErrInsufficientBolts      = errors.New("insufficient bolts")
	ErrWalletNotFound         = errors.New("wallet not found")
	ErrWalletFrozen           = errors.New("wallet is frozen")
	ErrTopupNotFound          = errors.New("topup not found")
	ErrPaymentNotFound        = errors.New("payment not found")
	ErrPayoutNotFound         = errors.New("payout not found")
	ErrPaymentNotInHeldStatus = errors.New("payment is not in held status")
	ErrInvalidPaymentStatus   = errors.New("invalid payment status")
	ErrExchangeRateNotFound   = errors.New("exchange rate not found")
	ErrInvalidRequest         = errors.New("invalid request")
	ErrPaymentVerification    = errors.New("payment verification failed")
	ErrForbidden              = errors.New("forbidden")
)
