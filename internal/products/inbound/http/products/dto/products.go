package dto

import "universe-test-task/internal/products/outbound/postgres/entities"

type CreateProductRequest struct {
	Name  string  `json:name`
	Price float64 `json:price`
}

type CreateProductResponse struct {
	Data entities.ProductEntity `json:"data"`
}

type Pagination struct {
	Page  int `json:page`
	Size  int `json:size`
	Total int `json:total`
}

type ListProductsResponse struct {
	Data       []entities.ProductEntity `json:"data"`
	Pagination Pagination
}
