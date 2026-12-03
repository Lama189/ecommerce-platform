package domain

import (
	"time"

	"github.com/google/uuid"
)

type LedgerAccount string

const (
	LedgerAccountGatewayClearing LedgerAccount = "GATEWAY_CLEARING"
	LedgerAccountMerchantRevenue LedgerAccount = "MERCHANT_REVENUE"
)

type EntryType string

const (
	EntryTypeDebit  EntryType = "DEBIT"
	EntryTypeCredit EntryType = "CREDIT"
)

type LedgerEntry struct {
	ID            uuid.UUID
	TransactionID uuid.UUID
	PaymentID     uuid.UUID
	Account       LedgerAccount
	EntryType     EntryType
	Amount        int64
	Currency      string
	CreatedAt     time.Time
}

func NewChargeLedgerEntries(paymentID uuid.UUID, amount int64, currency string) []*LedgerEntry {
	txID := uuid.New()
	now := time.Now().UTC()
	return []*LedgerEntry{
		{
			ID:            uuid.New(),
			TransactionID: txID,
			PaymentID:     paymentID,
			Account:       LedgerAccountGatewayClearing,
			EntryType:     EntryTypeDebit,
			Amount:        amount,
			Currency:      currency,
			CreatedAt:     now,
		},
		{
			ID:            uuid.New(),
			TransactionID: txID,
			PaymentID:     paymentID,
			Account:       LedgerAccountMerchantRevenue,
			EntryType:     EntryTypeCredit,
			Amount:        amount,
			Currency:      currency,
			CreatedAt:     now,
		},
	}
}

func NewRefundLedgerEntries(paymentID uuid.UUID, amount int64, currency string) []*LedgerEntry {
	txID := uuid.New()
	now := time.Now().UTC()
	return []*LedgerEntry{
		{
			ID:            uuid.New(),
			TransactionID: txID,
			PaymentID:     paymentID,
			Account:       LedgerAccountMerchantRevenue,
			EntryType:     EntryTypeDebit,
			Amount:        amount,
			Currency:      currency,
			CreatedAt:     now,
		},
		{
			ID:            uuid.New(),
			TransactionID: txID,
			PaymentID:     paymentID,
			Account:       LedgerAccountGatewayClearing,
			EntryType:     EntryTypeCredit,
			Amount:        amount,
			Currency:      currency,
			CreatedAt:     now,
		},
	}
}
