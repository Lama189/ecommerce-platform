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
	ErrProductNotFound        = fmt.Errorf("%w: product not found", ErrNotFound)
	ErrProductAlreadyExists   = fmt.Errorf("%w: product with this sku already exists", ErrAlreadyExists)
	ErrProductInactive        = fmt.Errorf("%w: product is inactive", ErrPrecondition)
	ErrInsufficientStock      = fmt.Errorf("%w: insufficient stock", ErrPrecondition)
	ErrReservationNotFound    = fmt.Errorf("%w: reservation not found", ErrNotFound)
	ErrInvalidCurrency        = fmt.Errorf("%w: currency must be a 3-letter ISO code", ErrInvalidInput)
	ErrNegativePrice          = fmt.Errorf("%w: price cannot be negative", ErrInvalidInput)
	ErrInvalidQuantity        = fmt.Errorf("%w: quantity must be positive", ErrInvalidInput)
	ErrInvalidStateTransition = fmt.Errorf("%w: invalid reservation state transition", ErrConflict)
)
