package postgres

import (
	"context"
	"fmt"

	"github.com/Lama189/ecommerce-platform/order-service/internal/uow"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type pgxUnitOfWork struct {
	tx              pgx.Tx
	orders          uow.OrderRepository
	outbox          uow.OutboxRepository
	processedEvents uow.ProcessedEventRepository
}

func newPgxUnitOfWork(tx pgx.Tx) *pgxUnitOfWork {
	return &pgxUnitOfWork{tx: tx}
}

func (u *pgxUnitOfWork) Orders() uow.OrderRepository {
	if u.orders == nil {
		u.orders = NewOrderRepository(u.tx)
	}
	return u.orders
}

func (u *pgxUnitOfWork) Outbox() uow.OutboxRepository {
	if u.outbox == nil {
		u.outbox = NewOutboxRepository(u.tx)
	}
	return u.outbox
}

func (u *pgxUnitOfWork) ProcessedEvents() uow.ProcessedEventRepository {
	if u.processedEvents == nil {
		u.processedEvents = NewProcessedEventRepository(u.tx)
	}
	return u.processedEvents
}

type UnitOfWorkManager struct {
	pool *pgxpool.Pool
}

func NewUnitOfWorkManager(pool *pgxpool.Pool) *UnitOfWorkManager {
	return &UnitOfWorkManager{pool: pool}
}

func (m *UnitOfWorkManager) Do(ctx context.Context, fn func(uow uow.UnitOfWork) error) (err error) {
	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p)
		} else if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	if err = fn(newPgxUnitOfWork(tx)); err != nil {
		return err
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	return nil
}
