package uow

import (
	"context"
	"time"

	"github.com/Lama189/ecommerce-platform/order-service/internal/domain"
	"github.com/google/uuid"
)

type UnitOfWork interface {
	Orders() OrderRepository
	Outbox() OutboxRepository
	ProcessedEvents() ProcessedEventRepository
}

type Manager interface {
	Do(ctx context.Context, fn func(uow UnitOfWork) error) error
}

type OrderRepository interface {
	Create(ctx context.Context, order *domain.Order) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Order, error)
	GetByIDAndUserID(ctx context.Context, id uuid.UUID, userID int64) (*domain.Order, error)
	ListByUserID(ctx context.Context, userID int64, limit, offset int) ([]*domain.Order, int64, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.OrderStatus, failureReason string) error
	MarkPaid(ctx context.Context, id uuid.UUID, provider, ref string, paidAt time.Time) error
	MarkRefunded(ctx context.Context, id uuid.UUID) error
}

type OutboxRepository interface {
	Record(ctx context.Context, event *domain.Event) error
}

type ProcessedEventRepository interface {
	MarkProcessed(ctx context.Context, ev *domain.ProcessedEvent) (bool, error)
}
