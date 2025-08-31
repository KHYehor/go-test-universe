package products

import (
	"context"
	"errors"
	"universe-test-task/internal/products/inbound/http/products/dto"
	"universe-test-task/internal/products/outbound/postgres/entities"
)

var ErrProductNotFound = errors.New("product not found")

type Service interface {
	CreateProduct(context.Context, *dto.CreateProductRequest) (*entities.ProductEntity, error)
	DeleteProduct(context.Context, int) error
	ListProducts(context.Context, int, int) ([]entities.ProductEntity, *dto.Pagination, error)
}
