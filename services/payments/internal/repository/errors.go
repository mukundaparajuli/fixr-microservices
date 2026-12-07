package repository

import "errors"

// ErrNotFound is returned when an update targets a row that does not exist.
var ErrNotFound = errors.New("record not found")

// ErrInsufficientBolts is returned when a wallet has insufficient funds.
var ErrInsufficientBolts = errors.New("insufficient bolts")
