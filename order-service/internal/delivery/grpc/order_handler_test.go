package grpc

import (
	"context"
	"testing"

	orderv1 "github.com/Lama189/ecommerce-platform/gen/go/order/v1"
	"github.com/Lama189/ecommerce-platform/order-service/internal/domain"
	"github.com/Lama189/ecommerce-platform/order-service/internal/service/order"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type stubOrderSvc struct{}

func (s *stubOrderSvc) CreateOrder(_ context.Context, userID int64, _ []order.CreateOrderItem, pm domain.PaymentMethod) (*domain.Order, error) {
	return &domain.Order{ID: uuid.New(), UserID: userID, Status: domain.OrderStatusStockReserved, TotalAmount: 1000, Currency: "USD", PaymentMethod: pm}, nil
}
func (s *stubOrderSvc) GetOrder(_ context.Context, id uuid.UUID, userID int64) (*domain.Order, error) {
	return &domain.Order{ID: id, UserID: userID, Status: domain.OrderStatusConfirmed, Currency: "USD"}, nil
}
func (s *stubOrderSvc) GetOrderForPayment(_ context.Context, id uuid.UUID) (*domain.Order, error) {
	return &domain.Order{ID: id, UserID: 1, Status: domain.OrderStatusStockReserved, TotalAmount: 1000, Currency: "UZS", PaymentMethod: domain.PaymentMethodPayme}, nil
}
func (s *stubOrderSvc) ListOrders(_ context.Context, _ int64, page, size int) (*order.OrderPageResponse, error) {
	return &order.OrderPageResponse{Page: page, Size: size}, nil
}
func (s *stubOrderSvc) MarkOrderPaid(_ context.Context, id uuid.UUID, ref string) (*domain.Order, error) {
	return &domain.Order{ID: id, UserID: 1, Status: domain.OrderStatusPaid, PaymentStatus: domain.PaymentStatusPaid, PaymentRef: ref}, nil
}

func TestOrderGRPCServer(t *testing.T) {
	h := NewOrderGRPCServer(&stubOrderSvc{})
	ctx := context.Background()

	_, err := h.CreateOrder(ctx, &orderv1.CreateOrderRequest{UserId: 0})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected InvalidArgument, got %v", status.Code(err))
	}

	resp, err := h.CreateOrder(ctx, &orderv1.CreateOrderRequest{
		UserId: 1,
		Items:  []*orderv1.OrderItemInput{{ProductId: uuid.NewString(), Quantity: 2}},
	})
	if err != nil || resp.GetOrder().GetStatus() != orderv1.OrderStatus_ORDER_STATUS_STOCK_RESERVED {
		t.Fatalf("unexpected CreateOrder: resp=%v err=%v", resp, err)
	}

	_, err = h.GetOrder(ctx, &orderv1.GetOrderRequest{Id: "bad", UserId: 1})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected InvalidArgument, got %v", status.Code(err))
	}
}
