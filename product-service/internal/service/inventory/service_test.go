package inventory

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/Lama189/ecommerce-platform/product-service/internal/domain"
	"github.com/Lama189/ecommerce-platform/product-service/internal/uow"
	"github.com/google/uuid"
)

type mockState struct {
	stock        map[uuid.UUID]int32
	reservations map[uuid.UUID][]*domain.StockReservation
}

type mockUoWManager struct {
	state *mockState
}

func (m *mockUoWManager) Do(_ context.Context, fn func(uow uow.UnitOfWork) error) error {
	stockSnap := make(map[uuid.UUID]int32, len(m.state.stock))
	for k, v := range m.state.stock {
		stockSnap[k] = v
	}
	err := fn(&mockUoW{state: m.state})
	if err != nil {
		m.state.stock = stockSnap
		return err
	}
	return nil
}

type mockUoW struct {
	state *mockState
}

func (u *mockUoW) Products() uow.ProductRepository         { return &mockInvProductRepo{state: u.state} }
func (u *mockUoW) Reservations() uow.ReservationRepository { return &mockReservationRepo{state: u.state} }

type mockInvProductRepo struct{ state *mockState }

func (r *mockInvProductRepo) Create(context.Context, *domain.Product) error { return nil }
func (r *mockInvProductRepo) GetByID(context.Context, uuid.UUID) (*domain.Product, error) {
	return nil, nil
}
func (r *mockInvProductRepo) List(context.Context, int, int) ([]*domain.Product, int64, error) {
	return nil, 0, nil
}
func (r *mockInvProductRepo) Update(context.Context, *domain.Product) error { return nil }
func (r *mockInvProductRepo) AdjustStock(context.Context, uuid.UUID, int32) (*domain.Product, error) {
	return nil, nil
}
func (r *mockInvProductRepo) DecrementStock(_ context.Context, id uuid.UUID, qty int32) error {
	cur, ok := r.state.stock[id]
	if !ok {
		return domain.ErrProductNotFound
	}
	if cur < qty {
		return domain.ErrInsufficientStock
	}
	r.state.stock[id] = cur - qty
	return nil
}
func (r *mockInvProductRepo) IncrementStock(_ context.Context, id uuid.UUID, qty int32) error {
	r.state.stock[id] += qty
	return nil
}

type mockReservationRepo struct{ state *mockState }

func (r *mockReservationRepo) CreateBatch(_ context.Context, res []*domain.StockReservation) error {
	if len(res) > 0 {
		r.state.reservations[res[0].OrderID] = res
	}
	return nil
}
func (r *mockReservationRepo) GetByOrderID(_ context.Context, orderID uuid.UUID) ([]*domain.StockReservation, error) {
	return r.state.reservations[orderID], nil
}
func (r *mockReservationRepo) UpdateStatusByOrderID(_ context.Context, orderID uuid.UUID, from, to domain.ReservationStatus) error {
	for _, res := range r.state.reservations[orderID] {
		if res.Status == from {
			res.Status = to
		}
	}
	return nil
}

func TestInventoryService_ReserveConfirmRelease(t *testing.T) {
	p1 := uuid.New()
	p2 := uuid.New()
	state := &mockState{
		stock:        map[uuid.UUID]int32{p1: 10, p2: 2},
		reservations: make(map[uuid.UUID][]*domain.StockReservation),
	}
	svc := NewService(&mockUoWManager{state: state}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ctx := context.Background()

	badOrder := uuid.New()
	_, err := svc.ReserveStock(ctx, badOrder, []ReserveItem{
		{ProductID: p1, Quantity: 3},
		{ProductID: p2, Quantity: 5},
	})
	if !errors.Is(err, domain.ErrInsufficientStock) {
		t.Fatalf("expected ErrInsufficientStock, got %v", err)
	}
	if state.stock[p1] != 10 {
		t.Fatalf("expected rollback of p1 stock to 10, got %d", state.stock[p1])
	}

	orderID := uuid.New()
	res, err := svc.ReserveStock(ctx, orderID, []ReserveItem{{ProductID: p1, Quantity: 4}})
	if err != nil {
		t.Fatalf("ReserveStock: %v", err)
	}
	if len(res) != 1 || res[0].Status != domain.ReservationStatusReserved || state.stock[p1] != 6 {
		t.Fatalf("unexpected reservation state: %+v, stock=%d", res, state.stock[p1])
	}

	res2, err := svc.ReserveStock(ctx, orderID, []ReserveItem{{ProductID: p1, Quantity: 4}})
	if err != nil || len(res2) != 1 || state.stock[p1] != 6 {
		t.Fatalf("expected idempotent reserve, got err=%v stock=%d", err, state.stock[p1])
	}

	released, err := svc.ReleaseReservation(ctx, orderID)
	if err != nil {
		t.Fatalf("ReleaseReservation: %v", err)
	}
	if released[0].Status != domain.ReservationStatusReleased || state.stock[p1] != 10 {
		t.Fatalf("unexpected release state: %+v, stock=%d", released, state.stock[p1])
	}
}
