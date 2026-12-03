package grpcclient

import (
	"context"
	"time"

	productv1 "github.com/Lama189/ecommerce-platform/gen/go/product/v1"
	"google.golang.org/grpc"
)

type ProductClient struct {
	client  productv1.ProductServiceClient
	timeout time.Duration
}

func NewProductClient(conn *grpc.ClientConn, timeout time.Duration) *ProductClient {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	return &ProductClient{
		client:  productv1.NewProductServiceClient(conn),
		timeout: timeout,
	}
}

func (c *ProductClient) ListProducts(ctx context.Context, req *productv1.ListProductsRequest) (*productv1.ListProductsResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return c.client.ListProducts(ctx, req)
}

func (c *ProductClient) GetProduct(ctx context.Context, req *productv1.GetProductRequest) (*productv1.GetProductResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return c.client.GetProduct(ctx, req)
}

func (c *ProductClient) CreateProduct(ctx context.Context, req *productv1.CreateProductRequest) (*productv1.CreateProductResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return c.client.CreateProduct(ctx, req)
}

func (c *ProductClient) UpdateProduct(ctx context.Context, req *productv1.UpdateProductRequest) (*productv1.UpdateProductResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return c.client.UpdateProduct(ctx, req)
}

func (c *ProductClient) AdjustStock(ctx context.Context, req *productv1.AdjustStockRequest) (*productv1.AdjustStockResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return c.client.AdjustStock(ctx, req)
}
