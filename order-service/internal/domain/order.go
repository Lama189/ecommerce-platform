package domain

import (
	"time"

	"github.com/google/uuid"
)

type OrderStatus string

const (
	OrderStatusCreated       OrderStatus = "CREATED"
	OrderStatusStockReserved OrderStatus = "STOCK_RESERVED"
	OrderStatusPaid          OrderStatus = "PAID"
	OrderStatusConfirmed     OrderStatus = "CONFIRMED"
	OrderStatusCancelled     OrderStatus = "CANCELLED"
)

type PaymentMethod string

const (
	PaymentMethodCash     PaymentMethod = "CASH"
	PaymentMethodPayme    PaymentMethod = "PAYME"
	PaymentMethodClick    PaymentMethod = "CLICK"
	PaymentMethodTransfer PaymentMethod = "TRANSFER"
)

func (m PaymentMethod) IsOnline() bool {
	return m == PaymentMethodPayme || m == PaymentMethodClick
}

type PaymentStatus string

const (
	PaymentStatusUnpaid   PaymentStatus = "UNPAID"
	PaymentStatusPending  PaymentStatus = "PENDING"
	PaymentStatusPaid     PaymentStatus = "PAID"
	PaymentStatusRefunded PaymentStatus = "REFUNDED"
)

type Order struct {
	ID              uuid.UUID
	UserID          int64
	Status          OrderStatus
	TotalAmount     int64
	Currency        string
	FailureReason   string
	PaymentMethod   PaymentMethod
	PaymentStatus   PaymentStatus
	PaymentProvider string
	PaymentRef      string
	PaidAt          *time.Time
	Items           []OrderItem
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type OrderItem struct {
	ID          uuid.UUID
	OrderID     uuid.UUID
	ProductID   uuid.UUID
	ProductName string
	Quantity    int32
	UnitPrice   int64
	IKPU        string
	PackageCode string
	VATPercent  int32
}
