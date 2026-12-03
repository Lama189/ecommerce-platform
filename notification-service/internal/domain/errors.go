package domain

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidInput = errors.New("invalid input")
)

var (
	ErrInvalidOrderEvent = fmt.Errorf("%w: invalid order event", ErrInvalidInput)
)
