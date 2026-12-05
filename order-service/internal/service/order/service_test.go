package order

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/Lama189/ecommerce-platform/order-service/internal/domain"
	"github.com/Lama189/ecommerce-platform/order-service/internal/grpcclient"
	"github.com/Lama189/ecommerce-platform/order-service/internal/service/saga"
	"github.com/Lama189/ecommerce-platform/order-service/internal/uow"
	"github.com/google/uuid"
)

type stubUoWManager struct {
	repo uow.OrderRepository
}

func (m *stubUoWManager) Do(_ context.Context, fn func(uow uow.UnitOfWork) error) error {
	return fn(&stubUoW{repo: m.repo})
}

type stubUoW struct{ repo uow.OrderRepository }

func (u *stubUoW) Orders() uow.OrderRepository                   { return u.repo }
func (u *stubUoW) Outbox() uow.OutboxRepository                  { return nil }
func (u *stubUoW) ProcessedEvents() uow.ProcessedEventRepository { return nil }

type stubOrderRepo struct {
	saved *domain.Order
}

func (r *stubOrderRepo) Create(_ context.Context, o *domain.Order) error {
	o.ID = uuid.New()
	r.saved = o
	return nil
}
func (r *stubOrderRepo) GetByID(context.Context, uuid.UUID) (*domain.Order, error) { return nil, nil }
func (r *stubOrderRepo) GetByIDAndUserID(context.Context, uuid.UUID, int64) (*domain.Order, error) {
	return nil, nil
}
func (r *stubOrderRepo) ListByUserID(context.Context, int64, int, int) ([]*domain.Order, int64, error) {
	return []*domain.Order{}, 0, nil
}
func (r *stubOrderRepo) UpdateStatus(context.Context, uuid.UUID, domain.OrderStatus, string) error {
	return nil
}
func (r *stubOrderRepo) MarkPaid(context.Context, uuid.UUID, string, string, time.Time) error {
	return nil
}
func (r *stubOrderRepo) MarkRefunded(context.Context, uuid.UUID) error {
	return nil
}

type stubProductReader struct {
	products map[uuid.UUID]*grpcclient.ProductSnapshot
}

func (r *stubProductReader) GetProduct(_ context.Context, pid uuid.UUID) (*grpcclient.ProductSnapshot, error) {
	p, ok := r.products[pid]
	if !ok {
		return nil, domain.ErrProductUnavailable
	}
	return p, nil
}

type stubSaga struct{}

func (s *stubSaga) Start(_ context.Context, o *domain.Order) (*domain.Order, error) {
	o.Status = domain.OrderStatusStockReserved
	return o, nil
}
func (s *stubSaga) HandlePaymentCharged(context.Context, uuid.UUID, saga.PaymentReply) error {
	return nil
}
func (s *stubSaga) HandlePaymentFailed(context.Context, uuid.UUID, saga.PaymentReply) error {
	return nil
}
func (s *stubSaga) HandlePaymentRefunded(context.Context, uuid.UUID, saga.PaymentReply) error {
	return nil
}

func TestOrderService_CreateOrder(t *testing.T) {
	p1 := uuid.New()
	p2 := uuid.New()
	repo := &stubOrderRepo{}
	svc := NewService(
		&stubUoWManager{repo: repo},
		repo,
		&stubProductReader{products: map[uuid.UUID]*grpcclient.ProductSnapshot{
			p1: {ID: p1, Name: "Item 1", Price: 1000, Currency: "USD", Active: true},
			p2: {ID: p2, Name: "Item 2", Price: 500, Currency: "EUR", Active: true},
		}},
		&stubSaga{},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
	ctx := context.Background()

	_, err := svc.CreateOrder(ctx, 1, nil, domain.PaymentMethodCash)
	if !errors.Is(err, domain.ErrEmptyOrderItems) {
		t.Fatalf("expected ErrEmptyOrderItems, got %v", err)
	}

	_, err = svc.CreateOrder(ctx, 1, []CreateOrderItem{
		{ProductID: p1, Quantity: 1},
		{ProductID: p2, Quantity: 1},
	}, domain.PaymentMethodCash)
	if !errors.Is(err, domain.ErrMixedCurrencies) {
		t.Fatalf("expected ErrMixedCurrencies, got %v", err)
	}

	created, err := svc.CreateOrder(ctx, 7, []CreateOrderItem{{ProductID: p1, Quantity: 3}}, domain.PaymentMethodPayme)
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	if created.TotalAmount != 3000 || created.Currency != "USD" || created.Status != domain.OrderStatusStockReserved || created.PaymentMethod != domain.PaymentMethodPayme {
		t.Fatalf("unexpected created order: %+v", created)
	}
}
