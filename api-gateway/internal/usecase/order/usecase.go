package order

import (
	"context"

	orderv1 "github.com/Lama189/ecommerce-platform/gen/go/order/v1"
)

type useCase struct {
	client Client
}

func NewUseCase(client Client) UseCase {
	return &useCase{client: client}
}

func (u *useCase) CreateOrder(ctx context.Context, userID int64, items []OrderItemInput) (*OrderDTO, error) {
	protoItems := make([]*orderv1.OrderItemInput, 0, len(items))
	for _, it := range items {
		protoItems = append(protoItems, &orderv1.OrderItemInput{
			ProductId: it.ProductID,
			Quantity:  it.Quantity,
		})
	}

	resp, err := u.client.CreateOrder(ctx, &orderv1.CreateOrderRequest{
		UserId: userID,
		Items:  protoItems,
	})
	if err != nil {
		return nil, err
	}
	return toOrderDTO(resp.GetOrder()), nil
}

func (u *useCase) GetOrder(ctx context.Context, id string, userID int64) (*OrderDTO, error) {
	resp, err := u.client.GetOrder(ctx, &orderv1.GetOrderRequest{
		Id:     id,
		UserId: userID,
	})
	if err != nil {
		return nil, err
	}
	return toOrderDTO(resp.GetOrder()), nil
}

func (u *useCase) ListOrders(ctx context.Context, userID int64, page, size int32) (*OrderPageDTO, error) {
	resp, err := u.client.ListOrders(ctx, &orderv1.ListOrdersRequest{
		UserId: userID,
		Page:   page,
		Size:   size,
	})
	if err != nil {
		return nil, err
	}

	items := make([]*OrderDTO, 0, len(resp.GetOrders()))
	for _, o := range resp.GetOrders() {
		items = append(items, toOrderDTO(o))
	}

	return &OrderPageDTO{
		Content:       items,
		Page:          resp.GetPage(),
		Size:          resp.GetSize(),
		TotalElements: resp.GetTotalElements(),
		TotalPages:    resp.GetTotalPages(),
	}, nil
}
