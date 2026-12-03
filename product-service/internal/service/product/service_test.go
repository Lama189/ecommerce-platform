package product

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/Lama189/ecommerce-platform/product-service/internal/domain"
	"github.com/google/uuid"
)

type mockProductRepo struct {
	items map[uuid.UUID]*domain.Product
	skus  map[string]uuid.UUID
}

func newMockProductRepo() *mockProductRepo {
	return &mockProductRepo{
		items: make(map[uuid.UUID]*domain.Product),
		skus:  make(map[string]uuid.UUID),
	}
}

func (m *mockProductRepo) Create(_ context.Context, p *domain.Product) error {
	if _, exists := m.skus[p.SKU]; exists {
		return domain.ErrProductAlreadyExists
	}
	p.ID = uuid.New()
	p.CreatedAt = time.Now().UTC()
	p.UpdatedAt = p.CreatedAt
	cp := *p
	m.items[p.ID] = &cp
	m.skus[p.SKU] = p.ID
	return nil
}

func (m *mockProductRepo) GetByID(_ context.Context, id uuid.UUID) (*domain.Product, error) {
	p, ok := m.items[id]
	if !ok {
		return nil, domain.ErrProductNotFound
	}
	cp := *p
	return &cp, nil
}

func (m *mockProductRepo) List(_ context.Context, limit, offset int) ([]*domain.Product, int64, error) {
	all := make([]*domain.Product, 0, len(m.items))
	for _, p := range m.items {
		cp := *p
		all = append(all, &cp)
	}
	if offset >= len(all) {
		return []*domain.Product{}, int64(len(all)), nil
	}
	end := offset + limit
	if end > len(all) {
		end = len(all)
	}
	return all[offset:end], int64(len(all)), nil
}

func (m *mockProductRepo) Update(_ context.Context, p *domain.Product) error {
	if _, ok := m.items[p.ID]; !ok {
		return domain.ErrProductNotFound
	}
	p.UpdatedAt = time.Now().UTC()
	cp := *p
	m.items[p.ID] = &cp
	return nil
}

func (m *mockProductRepo) AdjustStock(_ context.Context, id uuid.UUID, delta int32) (*domain.Product, error) {
	p, ok := m.items[id]
	if !ok {
		return nil, domain.ErrProductNotFound
	}
	if p.StockQuantity+delta < 0 {
		return nil, domain.ErrInsufficientStock
	}
	p.StockQuantity += delta
	cp := *p
	return &cp, nil
}

func TestProductService_CRUDAndValidation(t *testing.T) {
	repo := newMockProductRepo()
	svc := NewService(repo, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ctx := context.Background()

	_, err := svc.CreateProduct(ctx, CreateProductRequest{
		SKU:      "SKU-1",
		Name:     "Phone",
		Price:    -100,
		Currency: "USD",
	})
	if !errors.Is(err, domain.ErrNegativePrice) {
		t.Fatalf("expected ErrNegativePrice, got %v", err)
	}

	created, err := svc.CreateProduct(ctx, CreateProductRequest{
		SKU:           "SKU-1",
		Name:          "Phone",
		Price:         99900,
		Currency:      "usd",
		StockQuantity: 10,
	})
	if err != nil {
		t.Fatalf("CreateProduct: %v", err)
	}
	if created.Currency != "USD" || !created.Active {
		t.Fatalf("unexpected created product: %+v", created)
	}

	adjusted, err := svc.AdjustStock(ctx, created.ID, -3)
	if err != nil {
		t.Fatalf("AdjustStock: %v", err)
	}
	if adjusted.StockQuantity != 7 {
		t.Fatalf("expected stock 7, got %d", adjusted.StockQuantity)
	}

	listResp, err := svc.ListProducts(ctx, 0, 0)
	if err != nil {
		t.Fatalf("ListProducts: %v", err)
	}
	if listResp.Size != 20 || listResp.TotalElements != 1 {
		t.Fatalf("unexpected list response: %+v", listResp)
	}
}
