package ledger

import (
	"context"

	"github.com/Lama189/ecommerce-platform/payment-service/internal/domain"
)

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetBalance(ctx context.Context, account domain.LedgerAccount) (int64, error) {
	switch account {
	case domain.LedgerAccountGatewayClearing, domain.LedgerAccountMerchantRevenue:
		return s.repo.BalanceOf(ctx, account)
	default:
		return 0, domain.ErrInvalidLedgerAccount
	}
}

func (s *service) IsBalanced(ctx context.Context) (bool, error) {
	total, err := s.repo.TotalBalance(ctx)
	if err != nil {
		return false, err
	}
	return total == 0, nil
}
