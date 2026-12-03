package grpc

import (
	"context"
	"testing"

	productv1 "github.com/Lama189/ecommerce-platform/gen/go/product/v1"
	"github.com/Lama189/ecommerce-platform/product-service/internal/domain"
	"github.com/Lama189/ecommerce-platform/product-service/internal/service/inventory"
	"github.com/Lama189/ecommerce-platform/product-service/internal/service/product"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type stubProductSvc struct{}

func (s *stubProductSvc) ListProducts(context.Context, int, int) (*product.ProductPageResponse, error) {
	return &product.ProductPageResponse{Page: 0, Size: 20}, nil
}
func (s *stubProductSvc) GetProduct(_ context.Context, id uuid.UUID) (*domain.Product, error) {
	return &domain.Product{ID: id, SKU: "SKU", Name: "Item", Currency: "USD", Price: 100}, nil
}
func (s *stubProductSvc) CreateProduct(_ context.Context, req product.CreateProductRequest) (*domain.Product, error) {
	return &domain.Product{ID: uuid.New(), SKU: req.SKU, Name: req.Name, Currency: req.Currency, Price: req.Price, Active: true}, nil
}
func (s *stubProductSvc) UpdateProduct(_ context.Context, req product.UpdateProductRequest) (*domain.Product, error) {
	return &domain.Product{ID: req.ID, SKU: "SKU", Name: "Updated", Currency: "USD"}, nil
}
func (s *stubProductSvc) AdjustStock(_ context.Context, id uuid.UUID, delta int32) (*domain.Product, error) {
	return &domain.Product{ID: id, StockQuantity: delta}, nil
}

type stubInventorySvc struct {
	err error
}

func (s *stubInventorySvc) ReserveStock(_ context.Context, orderID uuid.UUID, items []inventory.ReserveItem) ([]*domain.StockReservation, error) {
	if s.err != nil {
		return nil, s.err
	}
	return []*domain.StockReservation{{OrderID: orderID, ProductID: items[0].ProductID, Quantity: items[0].Quantity, Status: domain.ReservationStatusReserved}}, nil
}
func (s *stubInventorySvc) ConfirmReservation(context.Context, uuid.UUID) ([]*domain.StockReservation, error) {
	return nil, nil
}
func (s *stubInventorySvc) ReleaseReservation(context.Context, uuid.UUID) ([]*domain.StockReservation, error) {
	return nil, nil
}

func TestProductGRPCServer_ValidationAndErrorMapping(t *testing.T) {
	h := NewProductGRPCServer(&stubProductSvc{}, &stubInventorySvc{err: domain.ErrInsufficientStock})
	ctx := context.Background()

	_, err := h.GetProduct(ctx, &productv1.GetProductRequest{Id: "bad-uuid"})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected InvalidArgument, got %v", status.Code(err))
	}

	_, err = h.ReserveStock(ctx, &productv1.ReserveStockRequest{
		OrderId: uuid.NewString(),
		Items:   []*productv1.ReservationItem{{ProductId: uuid.NewString(), Quantity: 1}},
	})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("expected FailedPrecondition, got %v", status.Code(err))
	}

	created, err := h.CreateProduct(ctx, &productv1.CreateProductRequest{
		Sku:      "SKU-1",
		Name:     "Book",
		Price:    1500,
		Currency: "USD",
	})
	if err != nil || created.GetProduct().GetSku() != "SKU-1" {
		t.Fatalf("unexpected CreateProduct result: resp=%v err=%v", created, err)
	}
}
