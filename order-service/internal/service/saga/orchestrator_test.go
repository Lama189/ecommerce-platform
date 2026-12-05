package saga

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/Lama189/ecommerce-platform/order-service/internal/domain"
	"github.com/Lama189/ecommerce-platform/order-service/internal/grpcclient"
	"github.com/Lama189/ecommerce-platform/order-service/internal/uow"
	"github.com/google/uuid"
)

type mockState struct {
	orders map[uuid.UUID]*domain.Order
	outbox []*domain.Event
	inbox  map[uuid.UUID]bool
}

type mockUoWManager struct{ state *mockState }

func (m *mockUoWManager) Do(_ context.Context, fn func(uow uow.UnitOfWork) error) error {
	return fn(&mockUoW{state: m.state})
}

type mockUoW struct{ state *mockState }

func (u *mockUoW) Orders() uow.OrderRepository  { return &mockOrderRepo{state: u.state} }
func (u *mockUoW) Outbox() uow.OutboxRepository { return &mockOutboxRepo{state: u.state} }
func (u *mockUoW) ProcessedEvents() uow.ProcessedEventRepository {
	return &mockInboxRepo{state: u.state}
}

type mockOrderRepo struct{ state *mockState }

func (r *mockOrderRepo) Create(_ context.Context, o *domain.Order) error {
	r.state.orders[o.ID] = o
	return nil
}
func (r *mockOrderRepo) GetByID(_ context.Context, id uuid.UUID) (*domain.Order, error) {
	o, ok := r.state.orders[id]
	if !ok {
		return nil, domain.ErrOrderNotFound
	}
	return o, nil
}
func (r *mockOrderRepo) GetByIDAndUserID(_ context.Context, id uuid.UUID, _ int64) (*domain.Order, error) {
	return r.GetByID(context.Background(), id)
}
func (r *mockOrderRepo) ListByUserID(context.Context, int64, int, int) ([]*domain.Order, int64, error) {
	return nil, 0, nil
}
func (r *mockOrderRepo) UpdateStatus(_ context.Context, id uuid.UUID, status domain.OrderStatus, reason string) error {
	o, ok := r.state.orders[id]
	if !ok {
		return domain.ErrOrderNotFound
	}
	o.Status = status
	o.FailureReason = reason
	return nil
}
func (r *mockOrderRepo) MarkPaid(_ context.Context, id uuid.UUID, provider, ref string, paidAt time.Time) error {
	o, ok := r.state.orders[id]
	if !ok {
		return domain.ErrOrderNotFound
	}
	o.PaymentStatus = domain.PaymentStatusPaid
	o.PaymentProvider = provider
	o.PaymentRef = ref
	o.PaidAt = &paidAt
	return nil
}
func (r *mockOrderRepo) MarkRefunded(_ context.Context, id uuid.UUID) error {
	o, ok := r.state.orders[id]
	if !ok {
		return domain.ErrOrderNotFound
	}
	o.PaymentStatus = domain.PaymentStatusRefunded
	return nil
}

type mockOutboxRepo struct{ state *mockState }

func (r *mockOutboxRepo) Record(_ context.Context, ev *domain.Event) error {
	r.state.outbox = append(r.state.outbox, ev)
	return nil
}

type mockInboxRepo struct{ state *mockState }

func (r *mockInboxRepo) MarkProcessed(_ context.Context, ev *domain.ProcessedEvent) (bool, error) {
	if r.state.inbox[ev.EventID] {
		return false, nil
	}
	r.state.inbox[ev.EventID] = true
	return true, nil
}

type mockProductClient struct {
	reserveErr error
	confirmErr error
	released   int
}

func (m *mockProductClient) ReserveStock(context.Context, uuid.UUID, []grpcclient.ReserveItem) error {
	return m.reserveErr
}
func (m *mockProductClient) ConfirmReservation(context.Context, uuid.UUID) error {
	return m.confirmErr
}
func (m *mockProductClient) ReleaseReservation(context.Context, uuid.UUID) error {
	m.released++
	return nil
}

func TestOrchestrator_HappyPathAndCompensation(t *testing.T) {
	orderID := uuid.New()
	state := &mockState{
		orders: map[uuid.UUID]*domain.Order{
			orderID: {
				ID:          orderID,
				UserID:      1,
				Status:      domain.OrderStatusCreated,
				TotalAmount: 2500,
				Currency:    "USD",
				Items:       []domain.OrderItem{{ProductID: uuid.New(), Quantity: 1}},
			},
		},
		inbox: make(map[uuid.UUID]bool),
	}
	pc := &mockProductClient{}
	orch := NewOrchestrator(&mockUoWManager{state: state}, pc, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ctx := context.Background()

	ord, err := orch.Start(ctx, state.orders[orderID])
	if err != nil || ord.Status != domain.OrderStatusStockReserved {
		t.Fatalf("expected STOCK_RESERVED, got status=%s err=%v", ord.Status, err)
	}
	if len(state.outbox) != 1 || state.outbox[0].EventType != domain.EventTypeCommandChargePayment {
		t.Fatalf("expected payment.charge outbox event, got %+v", state.outbox)
	}

	err = orch.HandlePaymentCharged(ctx, uuid.New(), PaymentReply{SagaID: orderID, OrderID: orderID, Status: "COMPLETED"})
	if err != nil || state.orders[orderID].Status != domain.OrderStatusConfirmed {
		t.Fatalf("expected CONFIRMED, got status=%s err=%v", state.orders[orderID].Status, err)
	}
	if len(state.outbox) != 2 || state.outbox[1].EventType != domain.EventTypeOrderConfirmed {
		t.Fatalf("expected order.confirmed outbox event")
	}

	orderID2 := uuid.New()
	state.orders[orderID2] = &domain.Order{
		ID:          orderID2,
		UserID:      1,
		Status:      domain.OrderStatusStockReserved,
		TotalAmount: 1000,
		Currency:    "USD",
	}
	pc.confirmErr = errors.New("confirm timeout")
	err = orch.HandlePaymentCharged(ctx, uuid.New(), PaymentReply{SagaID: orderID2, OrderID: orderID2, Status: "COMPLETED"})
	if err != nil {
		t.Fatalf("HandlePaymentCharged compensation: %v", err)
	}
	if state.orders[orderID2].Status != domain.OrderStatusCancelled || pc.released != 1 {
		t.Fatalf("expected CANCELLED and release=1, got status=%s released=%d", state.orders[orderID2].Status, pc.released)
	}
	lastTwo := state.outbox[len(state.outbox)-2:]
	if lastTwo[0].EventType != domain.EventTypeCommandRefundPayment || lastTwo[1].EventType != domain.EventTypeOrderCancelled {
		t.Fatalf("expected refund + cancelled outbox events, got %s and %s", lastTwo[0].EventType, lastTwo[1].EventType)
	}
}
