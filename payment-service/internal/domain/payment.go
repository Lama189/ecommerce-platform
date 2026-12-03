package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

type PaymentStatus string

const (
	PaymentStatusCompleted PaymentStatus = "COMPLETED"
	PaymentStatusFailed    PaymentStatus = "FAILED"
	PaymentStatusRefunded  PaymentStatus = "REFUNDED"
)

type Payment struct {
	ID                uuid.UUID
	OrderID           uuid.UUID
	Amount            int64
	Currency          string
	Status            PaymentStatus
	ProviderReference string
	FailureReason     string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func NormalizeCurrency(c string) (string, error) {
	c = strings.ToUpper(strings.TrimSpace(c))
	if len(c) != 3 {
		return "", ErrInvalidCurrency
	}
	return c, nil
}
