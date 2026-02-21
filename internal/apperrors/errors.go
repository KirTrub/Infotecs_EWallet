package apperrors

import "errors"

var (
	ErrWalletNotFound    = errors.New("wallet not found")
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrInvalidAmount     = errors.New("Invalid amount")
	ErrSameWallets       = errors.New("Wallets are the same")
	ErrInternal          = errors.New("internal error")
)
