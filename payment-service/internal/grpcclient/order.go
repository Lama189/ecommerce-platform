package grpcclient

import (
	"context"
	"fmt"

	orderv1 "github.com/Lama189/ecommerce-platform/gen/go/order/v1"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type OrderItemSnapshot struct {
	ProductID   uuid.UUID
	ProductName string
	Quantity    int32
	UnitPrice   int64
	IKPU        string
	PackageCode string
	VATPercent  int32
}

type OrderSnapshot struct {
	ID            uuid.UUID
	UserID        int64
	Status        string
	TotalAmount   int64
	Currency      string
	PaymentMethod string
	PaymentStatus string
	Items         []OrderItemSnapshot
}

func (o *OrderSnapshot) IsOnlinePayment() bool {
	return o.PaymentMethod == "PAYME" || o.PaymentMethod == "CLICK"
}

func (o *OrderSnapshot) IsPaid() bool {
	return o.PaymentStatus == "PAID"
}

func (o *OrderSnapshot) IsCancelled() bool {
	return o.Status == "CANCELLED"
}

func (o *OrderSnapshot) IsDeliveredOrConfirmed() bool {
	return o.Status == "CONFIRMED"
}

type OrderReader interface {
	GetOrderForPayment(ctx context.Context, orderID uuid.UUID) (*OrderSnapshot, error)
}

type OrderClient struct {
	client orderv1.OrderServiceClient
}

func NewOrderClient(client orderv1.OrderServiceClient) *OrderClient {
	return &OrderClient{client: client}
}

func (c *OrderClient) GetOrderForPayment(ctx context.Context, orderID uuid.UUID) (*OrderSnapshot, error) {
	if c == nil || c.client == nil {
		return nil, fmt.Errorf("order-service client not configured")
	}
	resp, err := c.client.GetOrderForPayment(ctx, &orderv1.GetOrderForPaymentRequest{
		Id: orderID.String(),
	})
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("get order %s: %w", orderID, err)
	}
	po := resp.GetOrder()
	if po == nil {
		return nil, nil
	}
	id, err := uuid.Parse(po.GetId())
	if err != nil {
		return nil, fmt.Errorf("invalid order id from order-service: %w", err)
	}

	items := make([]OrderItemSnapshot, 0, len(po.GetItems()))
	for _, it := range po.GetItems() {
		pid, _ := uuid.Parse(it.GetProductId())
		items = append(items, OrderItemSnapshot{
			ProductID:   pid,
			ProductName: it.GetProductName(),
			Quantity:    it.GetQuantity(),
			UnitPrice:   it.GetUnitPrice(),
			IKPU:        it.GetIkpu(),
			PackageCode: it.GetPackageCode(),
			VATPercent:  it.GetVatPercent(),
		})
	}

	return &OrderSnapshot{
		ID:            id,
		UserID:        po.GetUserId(),
		Status:        mapProtoOrderStatus(po.GetStatus()),
		TotalAmount:   po.GetTotalAmount(),
		Currency:      po.GetCurrency(),
		PaymentMethod: mapProtoPaymentMethod(po.GetPaymentMethod()),
		PaymentStatus: mapProtoPaymentStatus(po.GetPaymentStatus()),
		Items:         items,
	}, nil
}

func mapProtoOrderStatus(s orderv1.OrderStatus) string {
	switch s {
	case orderv1.OrderStatus_ORDER_STATUS_CREATED:
		return "CREATED"
	case orderv1.OrderStatus_ORDER_STATUS_STOCK_RESERVED:
		return "STOCK_RESERVED"
	case orderv1.OrderStatus_ORDER_STATUS_PAID:
		return "PAID"
	case orderv1.OrderStatus_ORDER_STATUS_CONFIRMED:
		return "CONFIRMED"
	case orderv1.OrderStatus_ORDER_STATUS_CANCELLED:
		return "CANCELLED"
	default:
		return "UNSPECIFIED"
	}
}

func mapProtoPaymentMethod(m orderv1.PaymentMethod) string {
	switch m {
	case orderv1.PaymentMethod_PAYMENT_METHOD_CASH:
		return "CASH"
	case orderv1.PaymentMethod_PAYMENT_METHOD_PAYME:
		return "PAYME"
	case orderv1.PaymentMethod_PAYMENT_METHOD_CLICK:
		return "CLICK"
	case orderv1.PaymentMethod_PAYMENT_METHOD_TRANSFER:
		return "TRANSFER"
	default:
		return "CASH"
	}
}

func mapProtoPaymentStatus(s orderv1.PaymentStatus) string {
	switch s {
	case orderv1.PaymentStatus_PAYMENT_STATUS_UNPAID:
		return "UNPAID"
	case orderv1.PaymentStatus_PAYMENT_STATUS_PENDING:
		return "PENDING"
	case orderv1.PaymentStatus_PAYMENT_STATUS_PAID:
		return "PAID"
	case orderv1.PaymentStatus_PAYMENT_STATUS_REFUNDED:
		return "REFUNDED"
	default:
		return "UNPAID"
	}
}
