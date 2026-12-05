package order

import (
	"context"

	"github.com/Lama189/ecommerce-platform/order-service/internal/domain"
	"github.com/Lama189/ecommerce-platform/order-service/internal/grpcclient"
	"github.com/google/uuid"
)

type ProductReader interface {
	GetProduct(ctx context.Context, productID uuid.UUID) (*grpcclient.ProductSnapshot, error)
}

type Service interface {
	CreateOrder(ctx context.Context, userID int64, items []CreateOrderItem, paymentMethod domain.PaymentMethod) (*domain.Order, error)
	GetOrder(ctx context.Context, id uuid.UUID, userID int64) (*domain.Order, error)
	GetOrderForPayment(ctx context.Context, id uuid.UUID) (*domain.Order, error)
	ListOrders(ctx context.Context, userID int64, page, size int) (*OrderPageResponse, error)
	MarkOrderPaid(ctx context.Context, id uuid.UUID, ref string) (*domain.Order, error)
}
