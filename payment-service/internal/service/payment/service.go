package payment

import (
	"context"
	"errors"
	"log/slog"

	"github.com/Lama189/ecommerce-platform/payment-service/internal/domain"
	"github.com/Lama189/ecommerce-platform/payment-service/internal/infrastructure/gateway"
	"github.com/Lama189/ecommerce-platform/payment-service/internal/uow"
	"github.com/google/uuid"
)

type service struct {
	uowManager uow.Manager
	reader     Reader
	gw         gateway.Gateway
	logger     *slog.Logger
}

func NewService(uowManager uow.Manager, reader Reader, gw gateway.Gateway, logger *slog.Logger) Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &service{
		uowManager: uowManager,
		reader:     reader,
		gw:         gw,
		logger:     logger,
	}
}

func (s *service) ProcessChargeCommand(ctx context.Context, cmd ChargeCommand) (*domain.Payment, error) {
	if cmd.Amount <= 0 {
		return nil, domain.ErrInvalidAmount
	}
	currency, err := domain.NormalizeCurrency(cmd.Currency)
	if err != nil {
		return nil, err
	}

	processedCmd, err := domain.NewProcessedCommand(cmd.CommandID, cmd.SagaID, "payment.charge")
	if err != nil {
		return nil, err
	}

	var result *domain.Payment
	err = s.uowManager.Do(ctx, func(u uow.UnitOfWork) error {
		inserted, err := u.ProcessedCommands().MarkProcessed(ctx, processedCmd)
		if err != nil {
			return err
		}
		if !inserted {
			existing, err := u.Payments().GetByOrderID(ctx, cmd.OrderID)
			if err == nil {
				result = existing
			}
			return nil
		}

		existing, err := u.Payments().GetByOrderID(ctx, cmd.OrderID)
		if err == nil {
			result = existing
			return s.recordChargeReply(ctx, u, cmd.SagaID, existing)
		}
		if !errors.Is(err, domain.ErrPaymentNotFound) {
			return err
		}

		gwRes := s.gw.Charge(ctx, cmd.Amount, currency)
		p := &domain.Payment{
			OrderID:           cmd.OrderID,
			Amount:            cmd.Amount,
			Currency:          currency,
			Status:            domain.PaymentStatusFailed,
			ProviderReference: gwRes.ProviderReference,
			FailureReason:     gwRes.FailureReason,
		}
		if gwRes.Approved {
			p.Status = domain.PaymentStatusCompleted
		}

		if err := u.Payments().Create(ctx, p); err != nil {
			return err
		}

		if p.Status == domain.PaymentStatusCompleted {
			entries := domain.NewChargeLedgerEntries(p.ID, p.Amount, p.Currency)
			if err := u.Ledger().CreateBatch(ctx, entries); err != nil {
				return err
			}
		}

		if err := s.recordChargeReply(ctx, u, cmd.SagaID, p); err != nil {
			return err
		}

		result = p
		return nil
	})
	if err != nil {
		return nil, err
	}

	if result != nil {
		s.logger.InfoContext(ctx, "charge command processed",
			slog.String("order_id", cmd.OrderID.String()),
			slog.String("payment_id", result.ID.String()),
			slog.String("status", string(result.Status)),
		)
	}
	return result, nil
}

func (s *service) ProcessRefundCommand(ctx context.Context, cmd RefundCommand) (*domain.Payment, error) {
	processedCmd, err := domain.NewProcessedCommand(cmd.CommandID, cmd.SagaID, "payment.refund")
	if err != nil {
		return nil, err
	}

	var result *domain.Payment
	err = s.uowManager.Do(ctx, func(u uow.UnitOfWork) error {
		inserted, err := u.ProcessedCommands().MarkProcessed(ctx, processedCmd)
		if err != nil {
			return err
		}
		if !inserted {
			existing, err := u.Payments().GetByOrderID(ctx, cmd.OrderID)
			if err == nil {
				result = existing
			}
			return nil
		}

		p, err := u.Payments().GetByOrderID(ctx, cmd.OrderID)
		if err != nil {
			if errors.Is(err, domain.ErrPaymentNotFound) {
				ev, evErr := domain.NewOutboxEvent(cmd.OrderID, domain.EventTypeSagaReplyPaymentRefunded, SagaReplyPayload{
					SagaID:  cmd.SagaID,
					OrderID: cmd.OrderID,
					Status:  string(domain.PaymentStatusRefunded),
				})
				if evErr != nil {
					return evErr
				}
				return u.Outbox().Record(ctx, ev)
			}
			return err
		}

		if p.Status == domain.PaymentStatusCompleted {
			if p.ProviderReference != "" {
				if err := s.gw.Refund(ctx, p.ProviderReference); err != nil {
					return err
				}
			}
			p.Status = domain.PaymentStatusRefunded
			if err := u.Payments().UpdateStatus(ctx, p); err != nil {
				return err
			}
			entries := domain.NewRefundLedgerEntries(p.ID, p.Amount, p.Currency)
			if err := u.Ledger().CreateBatch(ctx, entries); err != nil {
				return err
			}
		}

		ev, err := domain.NewOutboxEvent(p.ID, domain.EventTypeSagaReplyPaymentRefunded, SagaReplyPayload{
			SagaID:    cmd.SagaID,
			OrderID:   p.OrderID,
			PaymentID: p.ID,
			Status:    string(p.Status),
		})
		if err != nil {
			return err
		}
		if err := u.Outbox().Record(ctx, ev); err != nil {
			return err
		}

		result = p
		return nil
	})
	if err != nil {
		return nil, err
	}

	s.logger.InfoContext(ctx, "refund command processed", slog.String("order_id", cmd.OrderID.String()))
	return result, nil
}

func (s *service) GetByOrderID(ctx context.Context, orderID uuid.UUID) (*domain.Payment, error) {
	return s.reader.GetByOrderID(ctx, orderID)
}

func (s *service) recordChargeReply(ctx context.Context, u uow.UnitOfWork, sagaID uuid.UUID, p *domain.Payment) error {
	evType := domain.EventTypeSagaReplyPaymentFailed
	if p.Status == domain.PaymentStatusCompleted {
		evType = domain.EventTypeSagaReplyPaymentCharged
	}
	ev, err := domain.NewOutboxEvent(p.ID, evType, SagaReplyPayload{
		SagaID:        sagaID,
		OrderID:       p.OrderID,
		PaymentID:     p.ID,
		Status:        string(p.Status),
		FailureReason: p.FailureReason,
	})
	if err != nil {
		return err
	}
	return u.Outbox().Record(ctx, ev)
}
