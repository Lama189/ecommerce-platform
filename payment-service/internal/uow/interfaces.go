package uow

import (
	"context"

	"github.com/Lama189/ecommerce-platform/payment-service/internal/domain"
	"github.com/google/uuid"
)

type UnitOfWork interface {
	Payments() PaymentRepository
	Transactions() TransactionRepository
	Ledger() LedgerRepository
	Outbox() OutboxRepository
	ProcessedCommands() ProcessedCommandRepository
}

type Manager interface {
	Do(ctx context.Context, fn func(uow UnitOfWork) error) error
}

type PaymentRepository interface {
	Create(ctx context.Context, payment *domain.Payment) error
	GetByOrderID(ctx context.Context, orderID uuid.UUID) (*domain.Payment, error)
	UpdateStatus(ctx context.Context, payment *domain.Payment) error
}

type TransactionRepository interface {
	Add(ctx context.Context, tx *domain.PaymentTransaction) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.PaymentTransaction, error)
	GetByProviderExternalID(ctx context.Context, provider domain.PaymentProvider, externalID string) (*domain.PaymentTransaction, error)
	GetByProviderExternalIDForUpdate(ctx context.Context, provider domain.PaymentProvider, externalID string) (*domain.PaymentTransaction, error)
	HasActiveTransaction(ctx context.Context, orderID uuid.UUID, provider domain.PaymentProvider, minCreateTimeMs int64) (bool, error)
	ListPaymeByPeriod(ctx context.Context, fromMs, toMs int64) ([]*domain.PaymentTransaction, error)
	Update(ctx context.Context, tx *domain.PaymentTransaction) error
	UpdateFiscalData(ctx context.Context, id uuid.UUID, fiscalData map[string]any) error
	GetPaymeKey(ctx context.Context) (*domain.PaymeKey, error)
	UpsertPaymeKey(ctx context.Context, key *domain.PaymeKey) error
}

type LedgerRepository interface {
	CreateBatch(ctx context.Context, entries []*domain.LedgerEntry) error
	BalanceOf(ctx context.Context, account domain.LedgerAccount) (int64, error)
	TotalBalance(ctx context.Context) (int64, error)
}

type OutboxRepository interface {
	Record(ctx context.Context, event *domain.Event) error
}

type ProcessedCommandRepository interface {
	MarkProcessed(ctx context.Context, cmd *domain.ProcessedCommand) (bool, error)
}
