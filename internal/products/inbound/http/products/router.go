package products

import (
	"net/http"
	"universe-test-task/internal/products/core/products"
)

func RegisterProductsRouter(mux *http.ServeMux, ps products.Service) {
	ph := newProductsHandler(ps)

	mux.HandleFunc("POST /api/products", ph.handleCreateProduct)
	mux.HandleFunc("DELETE /api/products", ph.handleDeleteProduct)
	mux.HandleFunc("GET /api/products", ph.handleListProduct)
}
