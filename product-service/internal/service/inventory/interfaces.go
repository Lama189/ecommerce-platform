package inventory

import (
	"context"

	"github.com/Lama189/ecommerce-platform/product-service/internal/domain"
	"github.com/google/uuid"
)

type Service interface {
	ReserveStock(ctx context.Context, orderID uuid.UUID, items []ReserveItem) ([]*domain.StockReservation, error)
	ConfirmReservation(ctx context.Context, orderID uuid.UUID) ([]*domain.StockReservation, error)
	ReleaseReservation(ctx context.Context, orderID uuid.UUID) ([]*domain.StockReservation, error)
}
