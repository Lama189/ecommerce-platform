package saga

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/Lama189/ecommerce-platform/order-service/internal/domain"
	"github.com/Lama189/ecommerce-platform/order-service/internal/grpcclient"
	"github.com/Lama189/ecommerce-platform/order-service/internal/uow"
	"github.com/google/uuid"
)

type orchestrator struct {
	uowManager    uow.Manager
	productClient ProductClient
	logger        *slog.Logger
}

func NewOrchestrator(uowManager uow.Manager, productClient ProductClient, logger *slog.Logger) Orchestrator {
	if logger == nil {
		logger = slog.Default()
	}
	return &orchestrator{
		uowManager:    uowManager,
		productClient: productClient,
		logger:        logger,
	}
}

func (o *orchestrator) Start(ctx context.Context, order *domain.Order) (*domain.Order, error) {
	items := make([]grpcclient.ReserveItem, 0, len(order.Items))
	for _, it := range order.Items {
		items = append(items, grpcclient.ReserveItem{
			ProductID: it.ProductID,
			Quantity:  it.Quantity,
		})
	}

	if err := o.productClient.ReserveStock(ctx, order.ID, items); err != nil {
		if !errors.Is(err, domain.ErrInsufficientStock) && !errors.Is(err, domain.ErrProductUnavailable) {
			_ = o.productClient.ReleaseReservation(ctx, order.ID)
		}
		reason := truncateReason("stock reservation failed: " + err.Error())
		if cancelErr := o.cancelOrder(ctx, order, reason, false); cancelErr != nil {
			return nil, cancelErr
		}
		return order, nil
	}

	err := o.uowManager.Do(ctx, func(u uow.UnitOfWork) error {
		if err := u.Orders().UpdateStatus(ctx, order.ID, domain.OrderStatusStockReserved, ""); err != nil {
			return err
		}
		order.Status = domain.OrderStatusStockReserved

		if order.PaymentMethod.IsOnline() {
			return nil
		}

		ev, err := domain.NewOutboxEvent(order.ID, domain.EventTypeCommandChargePayment, ChargeCommandPayload{
			CommandID: uuid.New(),
			SagaID:    order.ID,
			OrderID:   order.ID,
			Amount:    order.TotalAmount,
			Currency:  order.Currency,
		})
		if err != nil {
			return err
		}
		return u.Outbox().Record(ctx, ev)
	})
	if err != nil {
		_ = o.productClient.ReleaseReservation(ctx, order.ID)
		return nil, err
	}

	o.logger.InfoContext(ctx, "saga started: stock reserved and payment charge queued", slog.String("order_id", order.ID.String()))
	return order, nil
}

func (o *orchestrator) HandlePaymentCharged(ctx context.Context, eventID uuid.UUID, reply PaymentReply) error {
	processedEv, err := domain.NewProcessedEvent(eventID, "saga.reply.payment.charged")
	if err != nil {
		return err
	}

	var order *domain.Order
	var skip bool
	err = o.uowManager.Do(ctx, func(u uow.UnitOfWork) error {
		inserted, err := u.ProcessedEvents().MarkProcessed(ctx, processedEv)
		if err != nil {
			return err
		}
		if !inserted {
			skip = true
			return nil
		}

		loaded, err := u.Orders().GetByID(ctx, reply.OrderID)
		if err != nil {
			return err
		}
		if loaded.Status != domain.OrderStatusStockReserved {
			skip = true
			return nil
		}
		if err := u.Orders().UpdateStatus(ctx, loaded.ID, domain.OrderStatusPaid, ""); err != nil {
			return err
		}
		if err := u.Orders().MarkPaid(ctx, loaded.ID, reply.Provider, reply.ProviderRef, time.Now().UTC()); err != nil {
			return err
		}
		loaded.Status = domain.OrderStatusPaid
		loaded.PaymentStatus = domain.PaymentStatusPaid
		order = loaded
		return nil
	})
	if err != nil || skip {
		return err
	}

	if err := o.productClient.ConfirmReservation(ctx, order.ID); err != nil {
		_ = o.productClient.ReleaseReservation(ctx, order.ID)
		reason := truncateReason("stock confirmation failed after payment: " + err.Error())
		return o.cancelOrder(ctx, order, reason, true)
	}

	return o.uowManager.Do(ctx, func(u uow.UnitOfWork) error {
		if err := u.Orders().UpdateStatus(ctx, order.ID, domain.OrderStatusConfirmed, ""); err != nil {
			return err
		}
		order.Status = domain.OrderStatusConfirmed
		ev, err := domain.NewOutboxEvent(order.ID, domain.EventTypeOrderConfirmed, OrderNotificationPayload{
			OrderID:     order.ID,
			UserID:      order.UserID,
			Status:      string(order.Status),
			TotalAmount: order.TotalAmount,
			Currency:    order.Currency,
		})
		if err != nil {
			return err
		}
		return u.Outbox().Record(ctx, ev)
	})
}

func (o *orchestrator) HandlePaymentFailed(ctx context.Context, eventID uuid.UUID, reply PaymentReply) error {
	processedEv, err := domain.NewProcessedEvent(eventID, "saga.reply.payment.failed")
	if err != nil {
		return err
	}

	var order *domain.Order
	var skip bool
	err = o.uowManager.Do(ctx, func(u uow.UnitOfWork) error {
		inserted, err := u.ProcessedEvents().MarkProcessed(ctx, processedEv)
		if err != nil {
			return err
		}
		if !inserted {
			skip = true
			return nil
		}

		loaded, err := u.Orders().GetByID(ctx, reply.OrderID)
		if err != nil {
			return err
		}
		if loaded.Status != domain.OrderStatusStockReserved {
			skip = true
			return nil
		}
		order = loaded
		return nil
	})
	if err != nil || skip {
		return err
	}

	_ = o.productClient.ReleaseReservation(ctx, order.ID)
	reason := truncateReason("payment declined: " + reply.FailureReason)
	return o.cancelOrder(ctx, order, reason, false)
}

func (o *orchestrator) HandlePaymentRefunded(ctx context.Context, eventID uuid.UUID, reply PaymentReply) error {
	processedEv, err := domain.NewProcessedEvent(eventID, "saga.reply.payment.refunded")
	if err != nil {
		return err
	}

	var orderToCancel *domain.Order
	err = o.uowManager.Do(ctx, func(u uow.UnitOfWork) error {
		inserted, err := u.ProcessedEvents().MarkProcessed(ctx, processedEv)
		if err != nil || !inserted {
			return err
		}
		loaded, err := u.Orders().GetByID(ctx, reply.OrderID)
		if err != nil {
			return err
		}
		if loaded.Status == domain.OrderStatusPaid || loaded.Status == domain.OrderStatusConfirmed {
			if err := u.Orders().MarkRefunded(ctx, loaded.ID); err != nil {
				return err
			}
			orderToCancel = loaded
		}
		return nil
	})
	if err != nil || orderToCancel == nil {
		return err
	}

	_ = o.productClient.ReleaseReservation(ctx, orderToCancel.ID)
	reason := truncateReason("payment refunded: " + reply.FailureReason)
	return o.cancelOrder(ctx, orderToCancel, reason, false)
}

func (o *orchestrator) cancelOrder(ctx context.Context, order *domain.Order, reason string, refundPayment bool) error {
	return o.uowManager.Do(ctx, func(u uow.UnitOfWork) error {
		if err := u.Orders().UpdateStatus(ctx, order.ID, domain.OrderStatusCancelled, reason); err != nil {
			return err
		}
		order.Status = domain.OrderStatusCancelled
		order.FailureReason = reason

		if refundPayment {
			refundEv, err := domain.NewOutboxEvent(order.ID, domain.EventTypeCommandRefundPayment, RefundCommandPayload{
				CommandID: uuid.New(),
				SagaID:    order.ID,
				OrderID:   order.ID,
			})
			if err != nil {
				return err
			}
			if err := u.Outbox().Record(ctx, refundEv); err != nil {
				return err
			}
		}

		notifyEv, err := domain.NewOutboxEvent(order.ID, domain.EventTypeOrderCancelled, OrderNotificationPayload{
			OrderID:       order.ID,
			UserID:        order.UserID,
			Status:        string(order.Status),
			TotalAmount:   order.TotalAmount,
			Currency:      order.Currency,
			FailureReason: reason,
		})
		if err != nil {
			return err
		}
		return u.Outbox().Record(ctx, notifyEv)
	})
}

func truncateReason(s string) string {
	const maxLen = 500
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
