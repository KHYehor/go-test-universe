package repositories

import (
	"context"
	"universe-test-task/internal/products/inbound/http/products/dto"
	"universe-test-task/internal/products/outbound/postgres/entities"
)

type Products interface {
	CreateProduct(context.Context, *dto.CreateProductRequest) (*entities.ProductEntity, error)
	DeleteProduct(context.Context, int) (int64, error)
	ListProductsPaginated(context.Context, int, int) ([]entities.ProductEntity, int, error)
}
