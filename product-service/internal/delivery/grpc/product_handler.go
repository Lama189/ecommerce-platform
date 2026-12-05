package grpc

import (
	"context"

	productv1 "github.com/Lama189/ecommerce-platform/gen/go/product/v1"
	"github.com/Lama189/ecommerce-platform/product-service/internal/domain"
	"github.com/Lama189/ecommerce-platform/product-service/internal/service/inventory"
	"github.com/Lama189/ecommerce-platform/product-service/internal/service/product"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type ProductGRPCServer struct {
	productv1.UnimplementedProductServiceServer
	products  product.Service
	inventory inventory.Service
}

func NewProductGRPCServer(products product.Service, inv inventory.Service) *ProductGRPCServer {
	return &ProductGRPCServer{
		products:  products,
		inventory: inv,
	}
}

func (s *ProductGRPCServer) ListProducts(ctx context.Context, req *productv1.ListProductsRequest) (*productv1.ListProductsResponse, error) {
	pageResp, err := s.products.ListProducts(ctx, int(req.GetPage()), int(req.GetSize()))
	if err != nil {
		return nil, mapDomainError(err)
	}

	items := make([]*productv1.Product, 0, len(pageResp.Products))
	for _, p := range pageResp.Products {
		items = append(items, toProtoProduct(p))
	}

	return &productv1.ListProductsResponse{
		Products:      items,
		Page:          int32(pageResp.Page),
		Size:          int32(pageResp.Size),
		TotalElements: pageResp.TotalElements,
		TotalPages:    int32(pageResp.TotalPages),
	}, nil
}

func (s *ProductGRPCServer) GetProduct(ctx context.Context, req *productv1.GetProductRequest) (*productv1.GetProductResponse, error) {
	id, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid product id")
	}

	p, err := s.products.GetProduct(ctx, id)
	if err != nil {
		return nil, mapDomainError(err)
	}

	return &productv1.GetProductResponse{Product: toProtoProduct(p)}, nil
}

func (s *ProductGRPCServer) CreateProduct(ctx context.Context, req *productv1.CreateProductRequest) (*productv1.CreateProductResponse, error) {
	p, err := s.products.CreateProduct(ctx, product.CreateProductRequest{
		SKU:           req.GetSku(),
		Name:          req.GetName(),
		Description:   req.GetDescription(),
		Price:         req.GetPrice(),
		Currency:      req.GetCurrency(),
		StockQuantity: req.GetStockQuantity(),
		IKPU:          req.GetIkpu(),
		PackageCode:   req.GetPackageCode(),
		VATPercent:    req.GetVatPercent(),
	})
	if err != nil {
		return nil, mapDomainError(err)
	}

	return &productv1.CreateProductResponse{Product: toProtoProduct(p)}, nil
}

func (s *ProductGRPCServer) UpdateProduct(ctx context.Context, req *productv1.UpdateProductRequest) (*productv1.UpdateProductResponse, error) {
	id, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid product id")
	}

	p, err := s.products.UpdateProduct(ctx, product.UpdateProductRequest{
		ID:          id,
		SKU:         req.Sku,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Currency:    req.Currency,
		Active:      req.Active,
		IKPU:        req.Ikpu,
		PackageCode: req.PackageCode,
		VATPercent:  req.VatPercent,
	})
	if err != nil {
		return nil, mapDomainError(err)
	}

	return &productv1.UpdateProductResponse{Product: toProtoProduct(p)}, nil
}

func (s *ProductGRPCServer) AdjustStock(ctx context.Context, req *productv1.AdjustStockRequest) (*productv1.AdjustStockResponse, error) {
	id, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid product id")
	}

	p, err := s.products.AdjustStock(ctx, id, req.GetDelta())
	if err != nil {
		return nil, mapDomainError(err)
	}

	return &productv1.AdjustStockResponse{Product: toProtoProduct(p)}, nil
}

func (s *ProductGRPCServer) ReserveStock(ctx context.Context, req *productv1.ReserveStockRequest) (*productv1.ReserveStockResponse, error) {
	orderID, err := uuid.Parse(req.GetOrderId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid order id")
	}

	items := make([]inventory.ReserveItem, 0, len(req.GetItems()))
	for _, item := range req.GetItems() {
		pid, err := uuid.Parse(item.GetProductId())
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "invalid product id")
		}
		items = append(items, inventory.ReserveItem{
			ProductID: pid,
			Quantity:  item.GetQuantity(),
		})
	}

	reservations, err := s.inventory.ReserveStock(ctx, orderID, items)
	if err != nil {
		return nil, mapDomainError(err)
	}

	return &productv1.ReserveStockResponse{
		OrderId: orderID.String(),
		Items:   toProtoReservationLines(reservations),
	}, nil
}

func (s *ProductGRPCServer) ConfirmReservation(ctx context.Context, req *productv1.ConfirmReservationRequest) (*productv1.ConfirmReservationResponse, error) {
	orderID, err := uuid.Parse(req.GetOrderId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid order id")
	}

	reservations, err := s.inventory.ConfirmReservation(ctx, orderID)
	if err != nil {
		return nil, mapDomainError(err)
	}

	return &productv1.ConfirmReservationResponse{
		OrderId: orderID.String(),
		Items:   toProtoReservationLines(reservations),
	}, nil
}

func (s *ProductGRPCServer) ReleaseReservation(ctx context.Context, req *productv1.ReleaseReservationRequest) (*productv1.ReleaseReservationResponse, error) {
	orderID, err := uuid.Parse(req.GetOrderId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid order id")
	}

	reservations, err := s.inventory.ReleaseReservation(ctx, orderID)
	if err != nil {
		return nil, mapDomainError(err)
	}

	return &productv1.ReleaseReservationResponse{
		OrderId: orderID.String(),
		Items:   toProtoReservationLines(reservations),
	}, nil
}

func toProtoProduct(p *domain.Product) *productv1.Product {
	return &productv1.Product{
		Id:            p.ID.String(),
		Sku:           p.SKU,
		Name:          p.Name,
		Description:   p.Description,
		Price:         p.Price,
		Currency:      p.Currency,
		StockQuantity: p.StockQuantity,
		Active:        p.Active,
		Ikpu:          p.IKPU,
		PackageCode:   p.PackageCode,
		VatPercent:    p.VATPercent,
		CreatedAt:     timestamppb.New(p.CreatedAt),
		UpdatedAt:     timestamppb.New(p.UpdatedAt),
	}
}

func toProtoReservationLines(reservations []*domain.StockReservation) []*productv1.ReservationLine {
	lines := make([]*productv1.ReservationLine, 0, len(reservations))
	for _, r := range reservations {
		lines = append(lines, &productv1.ReservationLine{
			ProductId: r.ProductID.String(),
			Quantity:  r.Quantity,
			Status:    toProtoReservationStatus(r.Status),
		})
	}
	return lines
}

func toProtoReservationStatus(s domain.ReservationStatus) productv1.ReservationStatus {
	switch s {
	case domain.ReservationStatusReserved:
		return productv1.ReservationStatus_RESERVATION_STATUS_RESERVED
	case domain.ReservationStatusConfirmed:
		return productv1.ReservationStatus_RESERVATION_STATUS_CONFIRMED
	case domain.ReservationStatusReleased:
		return productv1.ReservationStatus_RESERVATION_STATUS_RELEASED
	default:
		return productv1.ReservationStatus_RESERVATION_STATUS_UNSPECIFIED
	}
}
