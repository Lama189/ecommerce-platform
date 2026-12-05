package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "PENDING"
	PaymentStatusCompleted PaymentStatus = "COMPLETED"
	PaymentStatusFailed    PaymentStatus = "FAILED"
	PaymentStatusRefunded  PaymentStatus = "REFUNDED"
	PaymentStatusCancelled PaymentStatus = "CANCELLED"
)

type PaymentProvider string

const (
	PaymentProviderPayme PaymentProvider = "PAYME"
	PaymentProviderClick PaymentProvider = "CLICK"
)

type Payment struct {
	ID                uuid.UUID
	OrderID           uuid.UUID
	Amount            int64
	Currency          string
	Status            PaymentStatus
	Provider          PaymentProvider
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
