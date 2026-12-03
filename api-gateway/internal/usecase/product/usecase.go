package product

import (
	"context"

	productv1 "github.com/Lama189/ecommerce-platform/gen/go/product/v1"
)

type useCase struct {
	client Client
}

func NewUseCase(client Client) UseCase {
	return &useCase{client: client}
}

func (u *useCase) ListProducts(ctx context.Context, page, size int32) (*ProductPageDTO, error) {
	resp, err := u.client.ListProducts(ctx, &productv1.ListProductsRequest{
		Page: page,
		Size: size,
	})
	if err != nil {
		return nil, err
	}

	items := make([]*ProductDTO, 0, len(resp.GetProducts()))
	for _, p := range resp.GetProducts() {
		items = append(items, toProductDTO(p))
	}

	return &ProductPageDTO{
		Content:       items,
		Page:          resp.GetPage(),
		Size:          resp.GetSize(),
		TotalElements: resp.GetTotalElements(),
		TotalPages:    resp.GetTotalPages(),
	}, nil
}

func (u *useCase) GetProduct(ctx context.Context, id string) (*ProductDTO, error) {
	resp, err := u.client.GetProduct(ctx, &productv1.GetProductRequest{Id: id})
	if err != nil {
		return nil, err
	}
	return toProductDTO(resp.GetProduct()), nil
}

func (u *useCase) CreateProduct(ctx context.Context, input CreateProductInput) (*ProductDTO, error) {
	resp, err := u.client.CreateProduct(ctx, &productv1.CreateProductRequest{
		Sku:           input.SKU,
		Name:          input.Name,
		Description:   input.Description,
		Price:         input.Price,
		Currency:      input.Currency,
		StockQuantity: input.StockQuantity,
	})
	if err != nil {
		return nil, err
	}
	return toProductDTO(resp.GetProduct()), nil
}

func (u *useCase) UpdateProduct(ctx context.Context, id string, input UpdateProductInput) (*ProductDTO, error) {
	resp, err := u.client.UpdateProduct(ctx, &productv1.UpdateProductRequest{
		Id:          id,
		Sku:         input.SKU,
		Name:        input.Name,
		Description: input.Description,
		Price:       input.Price,
		Currency:    input.Currency,
		Active:      input.Active,
	})
	if err != nil {
		return nil, err
	}
	return toProductDTO(resp.GetProduct()), nil
}

func (u *useCase) AdjustStock(ctx context.Context, id string, delta int32) (*ProductDTO, error) {
	resp, err := u.client.AdjustStock(ctx, &productv1.AdjustStockRequest{
		Id:    id,
		Delta: delta,
	})
	if err != nil {
		return nil, err
	}
	return toProductDTO(resp.GetProduct()), nil
}
