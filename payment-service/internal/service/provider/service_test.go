package provider

import (
	"context"
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/Lama189/ecommerce-platform/payment-service/internal/config"
	"github.com/Lama189/ecommerce-platform/payment-service/internal/domain"
	"github.com/Lama189/ecommerce-platform/payment-service/internal/grpcclient"
	"github.com/Lama189/ecommerce-platform/payment-service/internal/infrastructure/fiscal"
	"github.com/Lama189/ecommerce-platform/payment-service/internal/uow"
	"github.com/google/uuid"
)

type memState struct {
	payments map[uuid.UUID]*domain.Payment
	txs      map[string]*domain.PaymentTransaction
	ledger   []*domain.LedgerEntry
	outbox   []*domain.Event
	paymeKey *domain.PaymeKey
}

func newMemState() *memState {
	return &memState{
		payments: make(map[uuid.UUID]*domain.Payment),
		txs:      make(map[string]*domain.PaymentTransaction),
	}
}

type memUoWMgr struct{ st *memState }

func (m *memUoWMgr) Do(_ context.Context, fn func(uow.UnitOfWork) error) error {
	return fn(&memUoW{st: m.st})
}

type memUoW struct{ st *memState }

func (u *memUoW) Payments() uow.PaymentRepository         { return &memPaymentRepo{st: u.st} }
func (u *memUoW) Transactions() uow.TransactionRepository { return &memTxRepo{st: u.st} }
func (u *memUoW) Ledger() uow.LedgerRepository            { return &memLedgerRepo{st: u.st} }
func (u *memUoW) Outbox() uow.OutboxRepository            { return &memOutboxRepo{st: u.st} }
func (u *memUoW) ProcessedCommands() uow.ProcessedCommandRepository {
	return nil
}

type memPaymentRepo struct{ st *memState }

func (r *memPaymentRepo) Create(_ context.Context, p *domain.Payment) error {
	p.ID = uuid.New()
	cp := *p
	r.st.payments[p.OrderID] = &cp
	return nil
}
func (r *memPaymentRepo) GetByOrderID(_ context.Context, orderID uuid.UUID) (*domain.Payment, error) {
	p, ok := r.st.payments[orderID]
	if !ok {
		return nil, domain.ErrPaymentNotFound
	}
	cp := *p
	return &cp, nil
}
func (r *memPaymentRepo) UpdateStatus(_ context.Context, p *domain.Payment) error {
	cp := *p
	r.st.payments[p.OrderID] = &cp
	return nil
}

type memTxRepo struct{ st *memState }

func txKey(p domain.PaymentProvider, extID string) string { return string(p) + ":" + extID }

func (r *memTxRepo) Add(_ context.Context, tx *domain.PaymentTransaction) error {
	cp := *tx
	r.st.txs[txKey(tx.Provider, tx.ExternalID)] = &cp
	return nil
}
func (r *memTxRepo) GetByID(_ context.Context, id uuid.UUID) (*domain.PaymentTransaction, error) {
	for _, tx := range r.st.txs {
		if tx.ID == id {
			cp := *tx
			return &cp, nil
		}
	}
	return nil, nil
}
func (r *memTxRepo) GetByProviderExternalID(_ context.Context, provider domain.PaymentProvider, externalID string) (*domain.PaymentTransaction, error) {
	tx, ok := r.st.txs[txKey(provider, externalID)]
	if !ok {
		return nil, nil
	}
	cp := *tx
	return &cp, nil
}
func (r *memTxRepo) GetByProviderExternalIDForUpdate(ctx context.Context, provider domain.PaymentProvider, externalID string) (*domain.PaymentTransaction, error) {
	return r.GetByProviderExternalID(ctx, provider, externalID)
}
func (r *memTxRepo) HasActiveTransaction(_ context.Context, orderID uuid.UUID, provider domain.PaymentProvider, minCreateTimeMs int64) (bool, error) {
	for _, tx := range r.st.txs {
		if tx.OrderID == orderID && tx.Provider == provider && tx.State == 1 && tx.CreateTimeMs > minCreateTimeMs {
			return true, nil
		}
	}
	return false, nil
}
func (r *memTxRepo) ListPaymeByPeriod(_ context.Context, fromMs, toMs int64) ([]*domain.PaymentTransaction, error) {
	var res []*domain.PaymentTransaction
	for _, tx := range r.st.txs {
		if tx.Provider == domain.PaymentProviderPayme && tx.CreateTimeMs >= fromMs && tx.CreateTimeMs <= toMs {
			cp := *tx
			res = append(res, &cp)
		}
	}
	return res, nil
}
func (r *memTxRepo) Update(_ context.Context, tx *domain.PaymentTransaction) error {
	cp := *tx
	r.st.txs[txKey(tx.Provider, tx.ExternalID)] = &cp
	return nil
}
func (r *memTxRepo) UpdateFiscalData(_ context.Context, id uuid.UUID, fiscalData map[string]any) error {
	for _, tx := range r.st.txs {
		if tx.ID == id {
			tx.FiscalData = fiscalData
		}
	}
	return nil
}
func (r *memTxRepo) GetPaymeKey(_ context.Context) (*domain.PaymeKey, error) {
	return r.st.paymeKey, nil
}
func (r *memTxRepo) UpsertPaymeKey(_ context.Context, key *domain.PaymeKey) error {
	cp := *key
	r.st.paymeKey = &cp
	return nil
}

type memLedgerRepo struct{ st *memState }

func (r *memLedgerRepo) CreateBatch(_ context.Context, entries []*domain.LedgerEntry) error {
	r.st.ledger = append(r.st.ledger, entries...)
	return nil
}
func (r *memLedgerRepo) BalanceOf(context.Context, domain.LedgerAccount) (int64, error) {
	return 0, nil
}
func (r *memLedgerRepo) TotalBalance(context.Context) (int64, error) { return 0, nil }

type memOutboxRepo struct{ st *memState }

func (r *memOutboxRepo) Record(_ context.Context, ev *domain.Event) error {
	r.st.outbox = append(r.st.outbox, ev)
	return nil
}

type stubOrderReader struct {
	orders map[uuid.UUID]*grpcclient.OrderSnapshot
}

func (r *stubOrderReader) GetOrderForPayment(_ context.Context, id uuid.UUID) (*grpcclient.OrderSnapshot, error) {
	return r.orders[id], nil
}

func TestPaymeFlow(t *testing.T) {
	st := newMemState()
	orderID := uuid.New()
	orders := &stubOrderReader{orders: map[uuid.UUID]*grpcclient.OrderSnapshot{
		orderID: {
			ID:            orderID,
			UserID:        10,
			Status:        "STOCK_RESERVED",
			TotalAmount:   150000,
			Currency:      "UZS",
			PaymentMethod: "PAYME",
			PaymentStatus: "UNPAID",
			Items: []grpcclient.OrderItemSnapshot{
				{ProductID: uuid.New(), ProductName: "Coffee", Quantity: 1, UnitPrice: 150000, IKPU: "123", PackageCode: "456", VATPercent: 12},
			},
		},
	}}

	svc := NewService(
		&memUoWMgr{st: st},
		orders,
		config.PaymeConfig{MerchantID: "m1", Key: "secret1", CheckoutURL: "https://test.paycom.uz", AccountField: "order_id"},
		config.ClickConfig{},
		config.FiscalConfig{},
		nil,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)

	ctx := context.Background()
	link, err := svc.GenerateCheckoutLink(ctx, CheckoutRequestDTO{OrderID: orderID, UserID: 10, Provider: domain.PaymentProviderPayme, Locale: "ru"})
	if err != nil || !strings.HasPrefix(link.CheckoutURL, "https://test.paycom.uz/") {
		t.Fatalf("unexpected checkout link: %+v err=%v", link, err)
	}

	auth := "Basic " + base64.StdEncoding.EncodeToString([]byte("Paycom:secret1"))

	unauth := svc.HandlePaymeRPC(ctx, "Basic bad", []byte(`{"id":1,"method":"CheckPerformTransaction"}`))
	if unauth.Error == nil || unauth.Error.Code != domain.PaymeErrNoAccess {
		t.Fatalf("expected PaymeErrNoAccess, got %+v", unauth)
	}

	body, _ := json.Marshal(map[string]any{
		"id":     1,
		"method": "CheckPerformTransaction",
		"params": map[string]any{"amount": 150000, "account": map[string]any{"order_id": orderID.String()}},
	})
	resp := svc.HandlePaymeRPC(ctx, auth, body)
	if resp.Error != nil {
		t.Fatalf("CheckPerformTransaction error: %+v", resp.Error)
	}

	body, _ = json.Marshal(map[string]any{
		"id":     2,
		"method": "CreateTransaction",
		"params": map[string]any{"id": "pm_tx_1", "amount": 150000, "account": map[string]any{"order_id": orderID.String()}},
	})
	resp = svc.HandlePaymeRPC(ctx, auth, body)
	if resp.Error != nil {
		t.Fatalf("CreateTransaction error: %+v", resp.Error)
	}

	body, _ = json.Marshal(map[string]any{
		"id":     3,
		"method": "PerformTransaction",
		"params": map[string]any{"id": "pm_tx_1"},
	})
	resp = svc.HandlePaymeRPC(ctx, auth, body)
	if resp.Error != nil {
		t.Fatalf("PerformTransaction error: %+v", resp.Error)
	}

	if st.payments[orderID] == nil || st.payments[orderID].Status != domain.PaymentStatusCompleted {
		t.Fatalf("expected completed payment, got %+v", st.payments[orderID])
	}
	if len(st.ledger) != 2 {
		t.Fatalf("expected 2 ledger entries, got %d", len(st.ledger))
	}
	if len(st.outbox) != 1 || st.outbox[0].EventType != domain.EventTypeSagaReplyPaymentCharged {
		t.Fatalf("expected saga.reply.payment.charged outbox event, got %+v", st.outbox)
	}
}

func TestClickFlowAndVAT(t *testing.T) {
	if got := fiscal.CalculateVAT(11200, 12); got != 1200 {
		t.Fatalf("expected VAT 1200, got %d", got)
	}

	st := newMemState()
	orderID := uuid.New()
	orders := &stubOrderReader{orders: map[uuid.UUID]*grpcclient.OrderSnapshot{
		orderID: {
			ID:            orderID,
			UserID:        10,
			Status:        "STOCK_RESERVED",
			TotalAmount:   250000,
			Currency:      "UZS",
			PaymentMethod: "CLICK",
			PaymentStatus: "UNPAID",
		},
	}}

	svc := NewService(
		&memUoWMgr{st: st},
		orders,
		config.PaymeConfig{},
		config.ClickConfig{ServiceID: "111", MerchantID: "222", SecretKey: "sec", PayURL: "https://my.click.uz/services/pay"},
		config.FiscalConfig{},
		nil,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)

	ctx := context.Background()
	sign := func(req ClickFormRequest, withPrep bool) string {
		raw := req.ClickTransID + req.ServiceID + "sec" + req.MerchantTransID
		if withPrep {
			raw += req.MerchantPrepareID
		}
		raw += req.Amount + req.Action + req.SignTime
		s := md5.Sum([]byte(raw))
		return hex.EncodeToString(s[:])
	}

	prepReq := ClickFormRequest{
		ClickTransID:    "9001",
		ServiceID:       "111",
		ClickPaydocID:   "7001",
		MerchantTransID: orderID.String(),
		Amount:          "2500.00",
		Action:          "0",
		SignTime:        "2026-12-05 12:00:00",
	}
	prepReq.SignString = sign(prepReq, false)
	prepResp := svc.HandleClickPrepare(ctx, prepReq)
	if prepResp.Error != domain.ClickSuccess || prepResp.MerchantPrepareID == "" {
		t.Fatalf("unexpected click prepare: %+v", prepResp)
	}

	compReq := ClickFormRequest{
		ClickTransID:      "9001",
		ServiceID:         "111",
		ClickPaydocID:     "7001",
		MerchantTransID:   orderID.String(),
		MerchantPrepareID: prepResp.MerchantPrepareID,
		Amount:            "2500.00",
		Action:            "1",
		Error:             "0",
		SignTime:          "2026-12-05 12:00:05",
	}
	compReq.SignString = sign(compReq, true)
	compResp := svc.HandleClickComplete(ctx, compReq)
	if compResp.Error != domain.ClickSuccess || compResp.MerchantConfirmID == "" {
		t.Fatalf("unexpected click complete: %+v", compResp)
	}
	if st.payments[orderID] == nil || st.payments[orderID].Status != domain.PaymentStatusCompleted {
		t.Fatalf("expected completed click payment, got %+v", st.payments[orderID])
	}
	if len(st.outbox) != 1 || st.outbox[0].EventType != domain.EventTypeSagaReplyPaymentCharged {
		t.Fatalf("expected saga.reply.payment.charged outbox event, got %+v", st.outbox)
	}
}
