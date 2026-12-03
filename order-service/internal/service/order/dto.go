package order

import (
	"github.com/Lama189/ecommerce-platform/order-service/internal/domain"
	"github.com/google/uuid"
)

type CreateOrderItem struct {
	ProductID uuid.UUID
	Quantity  int32
}

type OrderPageResponse struct {
	Orders        []*domain.Order
	Page          int
	Size          int
	TotalElements int64
	TotalPages    int
}
