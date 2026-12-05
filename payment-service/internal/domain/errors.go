package domain

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrAlreadyExists = errors.New("already exists")
	ErrConflict      = errors.New("conflict")
	ErrInvalidInput  = errors.New("invalid input")
	ErrForbidden     = errors.New("permission denied")
	ErrPrecondition  = errors.New("failed precondition")
)

var (
	ErrPaymentNotFound      = fmt.Errorf("%w: payment not found", ErrNotFound)
	ErrInvalidAmount        = fmt.Errorf("%w: amount must be positive", ErrInvalidInput)
	ErrInvalidCurrency      = fmt.Errorf("%w: currency must be a 3-letter ISO code", ErrInvalidInput)
	ErrInvalidLedgerAccount = fmt.Errorf("%w: invalid ledger account", ErrInvalidInput)
	ErrPaymentCannotRefund  = fmt.Errorf("%w: only completed payment can be refunded", ErrPrecondition)
	ErrOrderNotPayable      = fmt.Errorf("%w: order cannot be paid", ErrPrecondition)
	ErrProviderNotConfig    = fmt.Errorf("%w: payment provider is not configured", ErrPrecondition)
)
