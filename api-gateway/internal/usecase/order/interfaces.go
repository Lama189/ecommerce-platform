package order

import (
	"context"

	orderv1 "github.com/Lama189/ecommerce-platform/gen/go/order/v1"
)

type Client interface {
	CreateOrder(ctx context.Context, req *orderv1.CreateOrderRequest) (*orderv1.CreateOrderResponse, error)
	GetOrder(ctx context.Context, req *orderv1.GetOrderRequest) (*orderv1.GetOrderResponse, error)
	ListOrders(ctx context.Context, req *orderv1.ListOrdersRequest) (*orderv1.ListOrdersResponse, error)
}

type UseCase interface {
	CreateOrder(ctx context.Context, userID int64, items []OrderItemInput, paymentMethod string) (*OrderDTO, error)
	GetOrder(ctx context.Context, id string, userID int64) (*OrderDTO, error)
	ListOrders(ctx context.Context, userID int64, page, size int32) (*OrderPageDTO, error)
}
