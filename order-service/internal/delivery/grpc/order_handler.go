package grpc

import (
	"context"

	orderv1 "github.com/Lama189/ecommerce-platform/gen/go/order/v1"
	"github.com/Lama189/ecommerce-platform/order-service/internal/domain"
	"github.com/Lama189/ecommerce-platform/order-service/internal/service/order"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type OrderGRPCServer struct {
	orderv1.UnimplementedOrderServiceServer
	orders order.Service
}

func NewOrderGRPCServer(orders order.Service) *OrderGRPCServer {
	return &OrderGRPCServer{orders: orders}
}

func (s *OrderGRPCServer) CreateOrder(ctx context.Context, req *orderv1.CreateOrderRequest) (*orderv1.CreateOrderResponse, error) {
	if req.GetUserId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid user id")
	}

	items := make([]order.CreateOrderItem, 0, len(req.GetItems()))
	for _, it := range req.GetItems() {
		pid, err := uuid.Parse(it.GetProductId())
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "invalid product id")
		}
		items = append(items, order.CreateOrderItem{
			ProductID: pid,
			Quantity:  it.GetQuantity(),
		})
	}

	created, err := s.orders.CreateOrder(ctx, req.GetUserId(), items)
	if err != nil {
		return nil, mapDomainError(err)
	}

	return &orderv1.CreateOrderResponse{Order: toProtoOrder(created)}, nil
}

func (s *OrderGRPCServer) GetOrder(ctx context.Context, req *orderv1.GetOrderRequest) (*orderv1.GetOrderResponse, error) {
	id, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid order id")
	}
	if req.GetUserId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid user id")
	}

	o, err := s.orders.GetOrder(ctx, id, req.GetUserId())
	if err != nil {
		return nil, mapDomainError(err)
	}

	return &orderv1.GetOrderResponse{Order: toProtoOrder(o)}, nil
}

func (s *OrderGRPCServer) ListOrders(ctx context.Context, req *orderv1.ListOrdersRequest) (*orderv1.ListOrdersResponse, error) {
	if req.GetUserId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid user id")
	}

	pageResp, err := s.orders.ListOrders(ctx, req.GetUserId(), int(req.GetPage()), int(req.GetSize()))
	if err != nil {
		return nil, mapDomainError(err)
	}

	items := make([]*orderv1.Order, 0, len(pageResp.Orders))
	for _, o := range pageResp.Orders {
		items = append(items, toProtoOrder(o))
	}

	return &orderv1.ListOrdersResponse{
		Orders:        items,
		Page:          int32(pageResp.Page),
		Size:          int32(pageResp.Size),
		TotalElements: pageResp.TotalElements,
		TotalPages:    int32(pageResp.TotalPages),
	}, nil
}

func toProtoOrder(o *domain.Order) *orderv1.Order {
	items := make([]*orderv1.OrderItem, 0, len(o.Items))
	for _, it := range o.Items {
		items = append(items, &orderv1.OrderItem{
			Id:          it.ID.String(),
			ProductId:   it.ProductID.String(),
			ProductName: it.ProductName,
			Quantity:    it.Quantity,
			UnitPrice:   it.UnitPrice,
		})
	}

	return &orderv1.Order{
		Id:            o.ID.String(),
		UserId:        o.UserID,
		Status:        toProtoOrderStatus(o.Status),
		TotalAmount:   o.TotalAmount,
		Currency:      o.Currency,
		FailureReason: o.FailureReason,
		Items:         items,
		CreatedAt:     timestamppb.New(o.CreatedAt),
		UpdatedAt:     timestamppb.New(o.UpdatedAt),
	}
}

func toProtoOrderStatus(s domain.OrderStatus) orderv1.OrderStatus {
	switch s {
	case domain.OrderStatusCreated:
		return orderv1.OrderStatus_ORDER_STATUS_CREATED
	case domain.OrderStatusStockReserved:
		return orderv1.OrderStatus_ORDER_STATUS_STOCK_RESERVED
	case domain.OrderStatusPaid:
		return orderv1.OrderStatus_ORDER_STATUS_PAID
	case domain.OrderStatusConfirmed:
		return orderv1.OrderStatus_ORDER_STATUS_CONFIRMED
	case domain.OrderStatusCancelled:
		return orderv1.OrderStatus_ORDER_STATUS_CANCELLED
	default:
		return orderv1.OrderStatus_ORDER_STATUS_UNSPECIFIED
	}
}
