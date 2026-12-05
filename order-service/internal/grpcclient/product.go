package grpcclient

import (
	"context"
	"fmt"

	productv1 "github.com/Lama189/ecommerce-platform/gen/go/product/v1"
	"github.com/Lama189/ecommerce-platform/order-service/internal/domain"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ProductSnapshot struct {
	ID          uuid.UUID
	Name        string
	Price       int64
	Currency    string
	Active      bool
	IKPU        string
	PackageCode string
	VATPercent  int32
}

type ReserveItem struct {
	ProductID uuid.UUID
	Quantity  int32
}

type ProductClient struct {
	client productv1.ProductServiceClient
}

func NewProductClient(client productv1.ProductServiceClient) *ProductClient {
	return &ProductClient{client: client}
}

func (c *ProductClient) GetProduct(ctx context.Context, productID uuid.UUID) (*ProductSnapshot, error) {
	resp, err := c.client.GetProduct(ctx, &productv1.GetProductRequest{
		Id: productID.String(),
	})
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, domain.ErrProductUnavailable
		}
		return nil, fmt.Errorf("get product %s: %w", productID, err)
	}

	p := resp.GetProduct()
	id, err := uuid.Parse(p.GetId())
	if err != nil {
		return nil, fmt.Errorf("invalid product id from product-service: %w", err)
	}

	return &ProductSnapshot{
		ID:          id,
		Name:        p.GetName(),
		Price:       p.GetPrice(),
		Currency:    p.GetCurrency(),
		Active:      p.GetActive(),
		IKPU:        p.GetIkpu(),
		PackageCode: p.GetPackageCode(),
		VATPercent:  p.GetVatPercent(),
	}, nil
}

func (c *ProductClient) ReserveStock(ctx context.Context, orderID uuid.UUID, items []ReserveItem) error {
	protoItems := make([]*productv1.ReservationItem, 0, len(items))
	for _, it := range items {
		protoItems = append(protoItems, &productv1.ReservationItem{
			ProductId: it.ProductID.String(),
			Quantity:  it.Quantity,
		})
	}

	_, err := c.client.ReserveStock(ctx, &productv1.ReserveStockRequest{
		OrderId: orderID.String(),
		Items:   protoItems,
	})
	if err != nil {
		switch status.Code(err) {
		case codes.FailedPrecondition:
			return domain.ErrInsufficientStock
		case codes.NotFound:
			return domain.ErrProductUnavailable
		default:
			return fmt.Errorf("reserve stock: %w", err)
		}
	}
	return nil
}

func (c *ProductClient) ConfirmReservation(ctx context.Context, orderID uuid.UUID) error {
	_, err := c.client.ConfirmReservation(ctx, &productv1.ConfirmReservationRequest{
		OrderId: orderID.String(),
	})
	if err != nil {
		return fmt.Errorf("confirm reservation: %w", err)
	}
	return nil
}

func (c *ProductClient) ReleaseReservation(ctx context.Context, orderID uuid.UUID) error {
	_, err := c.client.ReleaseReservation(ctx, &productv1.ReleaseReservationRequest{
		OrderId: orderID.String(),
	})
	if err != nil {
		return fmt.Errorf("release reservation: %w", err)
	}
	return nil
}
