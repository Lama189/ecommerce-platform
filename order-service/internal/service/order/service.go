package order

import (
	"context"
	"log/slog"
	"time"

	"github.com/Lama189/ecommerce-platform/order-service/internal/domain"
	"github.com/Lama189/ecommerce-platform/order-service/internal/grpcclient"
	"github.com/Lama189/ecommerce-platform/order-service/internal/service/saga"
	"github.com/Lama189/ecommerce-platform/order-service/internal/uow"
	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100
)

type service struct {
	uowManager uow.Manager
	repo       uow.OrderRepository
	products   ProductReader
	saga       saga.Orchestrator
	logger     *slog.Logger
}

func NewService(
	uowManager uow.Manager,
	repo uow.OrderRepository,
	products ProductReader,
	sagaOrch saga.Orchestrator,
	logger *slog.Logger,
) Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &service{
		uowManager: uowManager,
		repo:       repo,
		products:   products,
		saga:       sagaOrch,
		logger:     logger,
	}
}

func (s *service) CreateOrder(ctx context.Context, userID int64, items []CreateOrderItem, paymentMethod domain.PaymentMethod) (*domain.Order, error) {
	if len(items) == 0 {
		return nil, domain.ErrEmptyOrderItems
	}
	for _, it := range items {
		if it.Quantity <= 0 {
			return nil, domain.ErrInvalidQuantity
		}
	}
	if paymentMethod == "" {
		paymentMethod = domain.PaymentMethodCash
	}

	snapshots := make([]*grpcclient.ProductSnapshot, len(items))
	g, gCtx := errgroup.WithContext(ctx)
	for i, it := range items {
		idx := i
		pid := it.ProductID
		g.Go(func() error {
			snap, err := s.products.GetProduct(gCtx, pid)
			if err != nil {
				return err
			}
			if !snap.Active {
				return domain.ErrProductUnavailable
			}
			snapshots[idx] = snap
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}

	currency := snapshots[0].Currency
	var totalAmount int64
	orderItems := make([]domain.OrderItem, 0, len(items))
	for i, snap := range snapshots {
		if snap.Currency != currency {
			return nil, domain.ErrMixedCurrencies
		}
		qty := items[i].Quantity
		totalAmount += snap.Price * int64(qty)
		orderItems = append(orderItems, domain.OrderItem{
			ProductID:   snap.ID,
			ProductName: snap.Name,
			Quantity:    qty,
			UnitPrice:   snap.Price,
			IKPU:        snap.IKPU,
			PackageCode: snap.PackageCode,
			VATPercent:  snap.VATPercent,
		})
	}

	order := &domain.Order{
		UserID:        userID,
		Status:        domain.OrderStatusCreated,
		TotalAmount:   totalAmount,
		Currency:      currency,
		PaymentMethod: paymentMethod,
		PaymentStatus: domain.PaymentStatusUnpaid,
		Items:         orderItems,
	}

	if err := s.uowManager.Do(ctx, func(u uow.UnitOfWork) error {
		return u.Orders().Create(ctx, order)
	}); err != nil {
		return nil, err
	}

	return s.saga.Start(ctx, order)
}

func (s *service) GetOrder(ctx context.Context, id uuid.UUID, userID int64) (*domain.Order, error) {
	return s.repo.GetByIDAndUserID(ctx, id, userID)
}

func (s *service) GetOrderForPayment(ctx context.Context, id uuid.UUID) (*domain.Order, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *service) MarkOrderPaid(ctx context.Context, id uuid.UUID, ref string) (*domain.Order, error) {
	var res *domain.Order
	err := s.uowManager.Do(ctx, func(u uow.UnitOfWork) error {
		o, err := u.Orders().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if o.PaymentStatus == domain.PaymentStatusPaid {
			res = o
			return nil
		}
		now := time.Now().UTC()
		if err := u.Orders().MarkPaid(ctx, o.ID, "", ref, now); err != nil {
			return err
		}
		if o.Status == domain.OrderStatusStockReserved || o.Status == domain.OrderStatusCreated {
			if err := u.Orders().UpdateStatus(ctx, o.ID, domain.OrderStatusPaid, ""); err != nil {
				return err
			}
			o.Status = domain.OrderStatusPaid
		}
		o.PaymentStatus = domain.PaymentStatusPaid
		o.PaymentRef = ref
		o.PaidAt = &now
		res = o
		return nil
	})
	return res, err
}

func (s *service) ListOrders(ctx context.Context, userID int64, page, size int) (*OrderPageResponse, error) {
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
	orders, total, err := s.repo.ListByUserID(ctx, userID, size, offset)
	if err != nil {
		return nil, err
	}

	totalPages := int((total + int64(size) - 1) / int64(size))
	return &OrderPageResponse{
		Orders:        orders,
		Page:          page,
		Size:          size,
		TotalElements: total,
		TotalPages:    totalPages,
	}, nil
}
