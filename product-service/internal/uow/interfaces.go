package uow

import (
	"context"

	"github.com/Lama189/ecommerce-platform/product-service/internal/domain"
	"github.com/google/uuid"
)

type UnitOfWork interface {
	Products() ProductRepository
	Reservations() ReservationRepository
}

type Manager interface {
	Do(ctx context.Context, fn func(uow UnitOfWork) error) error
}

type ProductRepository interface {
	Create(ctx context.Context, product *domain.Product) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Product, error)
	List(ctx context.Context, limit, offset int) ([]*domain.Product, int64, error)
	Update(ctx context.Context, product *domain.Product) error
	AdjustStock(ctx context.Context, id uuid.UUID, delta int32) (*domain.Product, error)
	DecrementStock(ctx context.Context, id uuid.UUID, quantity int32) error
	IncrementStock(ctx context.Context, id uuid.UUID, quantity int32) error
}

type ReservationRepository interface {
	CreateBatch(ctx context.Context, reservations []*domain.StockReservation) error
	GetByOrderID(ctx context.Context, orderID uuid.UUID) ([]*domain.StockReservation, error)
	UpdateStatusByOrderID(ctx context.Context, orderID uuid.UUID, from, to domain.ReservationStatus) error
}
