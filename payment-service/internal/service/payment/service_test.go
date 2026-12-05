package payment

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/Lama189/ecommerce-platform/payment-service/internal/domain"
	"github.com/Lama189/ecommerce-platform/payment-service/internal/infrastructure/gateway"
	"github.com/Lama189/ecommerce-platform/payment-service/internal/uow"
	"github.com/google/uuid"
)

type mockState struct {
	payments map[uuid.UUID]*domain.Payment
	ledger   []*domain.LedgerEntry
	outbox   []*domain.Event
	inbox    map[uuid.UUID]bool
}

type mockUoWManager struct {
	state *mockState
}

func (m *mockUoWManager) Do(_ context.Context, fn func(uow uow.UnitOfWork) error) error {
	return fn(&mockUoW{state: m.state})
}

type mockUoW struct{ state *mockState }

func (u *mockUoW) Payments() uow.PaymentRepository         { return &mockPaymentRepo{state: u.state} }
func (u *mockUoW) Transactions() uow.TransactionRepository { return nil }
func (u *mockUoW) Ledger() uow.LedgerRepository            { return &mockLedgerRepo{state: u.state} }
func (u *mockUoW) Outbox() uow.OutboxRepository            { return &mockOutboxRepo{state: u.state} }
func (u *mockUoW) ProcessedCommands() uow.ProcessedCommandRepository {
	return &mockInboxRepo{state: u.state}
}

type mockPaymentRepo struct{ state *mockState }

func (r *mockPaymentRepo) Create(_ context.Context, p *domain.Payment) error {
	p.ID = uuid.New()
	cp := *p
	r.state.payments[p.OrderID] = &cp
	return nil
}
func (r *mockPaymentRepo) GetByOrderID(_ context.Context, orderID uuid.UUID) (*domain.Payment, error) {
	p, ok := r.state.payments[orderID]
	if !ok {
		return nil, domain.ErrPaymentNotFound
	}
	cp := *p
	return &cp, nil
}
func (r *mockPaymentRepo) UpdateStatus(_ context.Context, p *domain.Payment) error {
	r.state.payments[p.OrderID] = p
	return nil
}

type mockLedgerRepo struct{ state *mockState }

func (r *mockLedgerRepo) CreateBatch(_ context.Context, entries []*domain.LedgerEntry) error {
	r.state.ledger = append(r.state.ledger, entries...)
	return nil
}
func (r *mockLedgerRepo) BalanceOf(context.Context, domain.LedgerAccount) (int64, error) {
	return 0, nil
}
func (r *mockLedgerRepo) TotalBalance(context.Context) (int64, error) { return 0, nil }

type mockOutboxRepo struct{ state *mockState }

func (r *mockOutboxRepo) Record(_ context.Context, ev *domain.Event) error {
	r.state.outbox = append(r.state.outbox, ev)
	return nil
}

type mockInboxRepo struct{ state *mockState }

func (r *mockInboxRepo) MarkProcessed(_ context.Context, cmd *domain.ProcessedCommand) (bool, error) {
	if r.state.inbox[cmd.CommandID] {
		return false, nil
	}
	r.state.inbox[cmd.CommandID] = true
	return true, nil
}

func TestPaymentService_ChargeRefundAndLedgerBalance(t *testing.T) {
	state := &mockState{
		payments: make(map[uuid.UUID]*domain.Payment),
		inbox:    make(map[uuid.UUID]bool),
	}
	svc := NewService(
		&mockUoWManager{state: state},
		&mockPaymentRepo{state: state},
		gateway.NewMockGateway(),
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
	ctx := context.Background()

	orderID := uuid.New()
	sagaID := uuid.New()
	cmdID := uuid.New()

	p, err := svc.ProcessChargeCommand(ctx, ChargeCommand{
		CommandID: cmdID,
		SagaID:    sagaID,
		OrderID:   orderID,
		Amount:    5000,
		Currency:  "usd",
	})
	if err != nil {
		t.Fatalf("ProcessChargeCommand: %v", err)
	}
	if p.Status != domain.PaymentStatusCompleted || len(state.ledger) != 2 || len(state.outbox) != 1 {
		t.Fatalf("unexpected state after charge: status=%s ledger=%d outbox=%d", p.Status, len(state.ledger), len(state.outbox))
	}
	if state.outbox[0].EventType != domain.EventTypeSagaReplyPaymentCharged {
		t.Fatalf("expected %s, got %s", domain.EventTypeSagaReplyPaymentCharged, state.outbox[0].EventType)
	}

	_, err = svc.ProcessChargeCommand(ctx, ChargeCommand{
		CommandID: cmdID,
		SagaID:    sagaID,
		OrderID:   orderID,
		Amount:    5000,
		Currency:  "USD",
	})
	if err != nil || len(state.ledger) != 2 || len(state.outbox) != 1 {
		t.Fatalf("expected idempotent charge, got err=%v ledger=%d outbox=%d", err, len(state.ledger), len(state.outbox))
	}

	refunded, err := svc.ProcessRefundCommand(ctx, RefundCommand{
		CommandID: uuid.New(),
		SagaID:    sagaID,
		OrderID:   orderID,
	})
	if err != nil {
		t.Fatalf("ProcessRefundCommand: %v", err)
	}
	if refunded.Status != domain.PaymentStatusRefunded || len(state.ledger) != 4 || len(state.outbox) != 2 {
		t.Fatalf("unexpected state after refund: status=%s ledger=%d outbox=%d", refunded.Status, len(state.ledger), len(state.outbox))
	}

	var total int64
	for _, e := range state.ledger {
		if e.EntryType == domain.EntryTypeDebit {
			total += e.Amount
		} else {
			total -= e.Amount
		}
	}
	if total != 0 {
		t.Fatalf("expected balanced ledger (0), got %d", total)
	}
}
