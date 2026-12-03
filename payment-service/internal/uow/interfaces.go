package uow

import (
	"context"

	"github.com/Lama189/ecommerce-platform/payment-service/internal/domain"
	"github.com/google/uuid"
)

type UnitOfWork interface {
	Payments() PaymentRepository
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
