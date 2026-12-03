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
	ErrOrderNotFound      = fmt.Errorf("%w: order not found", ErrNotFound)
	ErrEmptyOrderItems    = fmt.Errorf("%w: order items cannot be empty", ErrInvalidInput)
	ErrInvalidQuantity    = fmt.Errorf("%w: quantity must be positive", ErrInvalidInput)
	ErrProductUnavailable = fmt.Errorf("%w: product is unavailable", ErrPrecondition)
	ErrInsufficientStock  = fmt.Errorf("%w: insufficient stock", ErrPrecondition)
	ErrMixedCurrencies    = fmt.Errorf("%w: all order items must have the same currency", ErrInvalidInput)
)
