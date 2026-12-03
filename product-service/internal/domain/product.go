package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

type Product struct {
	ID            uuid.UUID
	SKU           string
	Name          string
	Description   string
	Price         int64
	Currency      string
	StockQuantity int32
	Active        bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func NormalizeCurrency(c string) (string, error) {
	c = strings.ToUpper(strings.TrimSpace(c))
	if len(c) != 3 {
		return "", ErrInvalidCurrency
	}
	return c, nil
}
