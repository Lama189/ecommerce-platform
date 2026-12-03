package grpcclient

import (
	"context"
	"time"

	orderv1 "github.com/Lama189/ecommerce-platform/gen/go/order/v1"
	"google.golang.org/grpc"
)

type OrderClient struct {
	client  orderv1.OrderServiceClient
	timeout time.Duration
}

func NewOrderClient(conn *grpc.ClientConn, timeout time.Duration) *OrderClient {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	return &OrderClient{
		client:  orderv1.NewOrderServiceClient(conn),
		timeout: timeout,
	}
}

func (c *OrderClient) CreateOrder(ctx context.Context, req *orderv1.CreateOrderRequest) (*orderv1.CreateOrderResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return c.client.CreateOrder(ctx, req)
}

func (c *OrderClient) GetOrder(ctx context.Context, req *orderv1.GetOrderRequest) (*orderv1.GetOrderResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return c.client.GetOrder(ctx, req)
}

func (c *OrderClient) ListOrders(ctx context.Context, req *orderv1.ListOrdersRequest) (*orderv1.ListOrdersResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return c.client.ListOrders(ctx, req)
}
