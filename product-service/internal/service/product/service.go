package product

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/Lama189/ecommerce-platform/product-service/internal/domain"
	"github.com/google/uuid"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100
)

type service struct {
	repo   Repository
	logger *slog.Logger
}

func NewService(repo Repository, logger *slog.Logger) Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &service{
		repo:   repo,
		logger: logger,
	}
}

func (s *service) ListProducts(ctx context.Context, page, size int) (*ProductPageResponse, error) {
	if page < 0 {
		page = 0
	}
	if size <= 0 {
		size = defaultPageSize
	}
	if size > maxPageSize {
		size = maxPageSize
	}

	offset := page * size
	products, total, err := s.repo.List(ctx, size, offset)
	if err != nil {
		return nil, err
	}

	totalPages := int((total + int64(size) - 1) / int64(size))
	return &ProductPageResponse{
		Products:      products,
		Page:          page,
		Size:          size,
		TotalElements: total,
		TotalPages:    totalPages,
	}, nil
}

func (s *service) GetProduct(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *service) CreateProduct(ctx context.Context, req CreateProductRequest) (*domain.Product, error) {
	sku := strings.TrimSpace(req.SKU)
	name := strings.TrimSpace(req.Name)
	if sku == "" || len(sku) > 64 {
		return nil, fmt.Errorf("%w: sku must be 1..64 characters", domain.ErrInvalidInput)
	}
	if name == "" || len(name) > 255 {
		return nil, fmt.Errorf("%w: name must be 1..255 characters", domain.ErrInvalidInput)
	}
	if req.Price < 0 {
		return nil, domain.ErrNegativePrice
	}
	if req.StockQuantity < 0 {
		return nil, fmt.Errorf("%w: stock quantity cannot be negative", domain.ErrInvalidInput)
	}
	currency, err := domain.NormalizeCurrency(req.Currency)
	if err != nil {
		return nil, err
	}
	if req.VATPercent < 0 || req.VATPercent > 100 {
		return nil, fmt.Errorf("%w: vat_percent must be 0..100", domain.ErrInvalidInput)
	}

	p := &domain.Product{
		SKU:           sku,
		Name:          name,
		Description:   strings.TrimSpace(req.Description),
		Price:         req.Price,
		Currency:      currency,
		StockQuantity: req.StockQuantity,
		Active:        true,
		IKPU:          strings.TrimSpace(req.IKPU),
		PackageCode:   strings.TrimSpace(req.PackageCode),
		VATPercent:    req.VATPercent,
	}

	if err := s.repo.Create(ctx, p); err != nil {
		return nil, err
	}

	s.logger.InfoContext(ctx, "product created", slog.String("product_id", p.ID.String()), slog.String("sku", p.SKU))
	return p, nil
}

func (s *service) UpdateProduct(ctx context.Context, req UpdateProductRequest) (*domain.Product, error) {
	p, err := s.repo.GetByID(ctx, req.ID)
	if err != nil {
		return nil, err
	}

	if req.SKU != nil {
		sku := strings.TrimSpace(*req.SKU)
		if sku == "" || len(sku) > 64 {
			return nil, fmt.Errorf("%w: sku must be 1..64 characters", domain.ErrInvalidInput)
		}
		p.SKU = sku
	}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" || len(name) > 255 {
			return nil, fmt.Errorf("%w: name must be 1..255 characters", domain.ErrInvalidInput)
		}
		p.Name = name
	}
	if req.Description != nil {
		p.Description = strings.TrimSpace(*req.Description)
	}
	if req.Price != nil {
		if *req.Price < 0 {
			return nil, domain.ErrNegativePrice
		}
		p.Price = *req.Price
	}
	if req.Currency != nil {
		currency, err := domain.NormalizeCurrency(*req.Currency)
		if err != nil {
			return nil, err
		}
		p.Currency = currency
	}
	if req.Active != nil {
		p.Active = *req.Active
	}
	if req.IKPU != nil {
		p.IKPU = strings.TrimSpace(*req.IKPU)
	}
	if req.PackageCode != nil {
		p.PackageCode = strings.TrimSpace(*req.PackageCode)
	}
	if req.VATPercent != nil {
		if *req.VATPercent < 0 || *req.VATPercent > 100 {
			return nil, fmt.Errorf("%w: vat_percent must be 0..100", domain.ErrInvalidInput)
		}
		p.VATPercent = *req.VATPercent
	}

	if err := s.repo.Update(ctx, p); err != nil {
		return nil, err
	}

	s.logger.InfoContext(ctx, "product updated", slog.String("product_id", p.ID.String()))
	return p, nil
}

func (s *service) AdjustStock(ctx context.Context, id uuid.UUID, delta int32) (*domain.Product, error) {
	if delta == 0 {
		return nil, fmt.Errorf("%w: stock delta cannot be zero", domain.ErrInvalidInput)
	}
	p, err := s.repo.AdjustStock(ctx, id, delta)
	if err != nil {
		return nil, err
	}
	s.logger.InfoContext(ctx, "product stock adjusted", slog.String("product_id", p.ID.String()), slog.Int("stock", int(p.StockQuantity)))
	return p, nil
}
