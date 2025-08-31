package products

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"universe-test-task/internal/products/core/products"
	"universe-test-task/internal/products/inbound/http/products/dto"
)

type productsHandler struct {
	ps products.Service
}

func newProductsHandler(ps products.Service) *productsHandler {
	return &productsHandler{ps}
}

// POST api/products
func (ph *productsHandler) handleCreateProduct(w http.ResponseWriter, r *http.Request) {
	log.Println("Create Product call")
	var req dto.CreateProductRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	p, err := ph.ps.CreateProduct(r.Context(), &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	res := dto.CreateProductResponse{
		Data: *p,
	}

	data, err := json.Marshal(res)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if _, err := w.Write(data); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}

// DELETE api/products
func (ph *productsHandler) handleDeleteProduct(w http.ResponseWriter, r *http.Request) {
	log.Println("Delete Product call")

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, "missing id parameter", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id format", http.StatusBadRequest)
		return
	}

	err = ph.ps.DeleteProduct(r.Context(), id)
	if errors.Is(err, products.ErrProductNotFound) {
		http.Error(w, products.ErrProductNotFound.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GET api/products
func (ph *productsHandler) handleListProduct(w http.ResponseWriter, r *http.Request) {
	log.Println("List Product call")

	limitStr := r.URL.Query().Get("limit")
	if limitStr == "" {
		http.Error(w, "missing limit parameter", http.StatusBadRequest)
		return
	}
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		http.Error(w, "invalid limit format", http.StatusBadRequest)
		return
	}

	offsetStr := r.URL.Query().Get("offset")
	if offsetStr == "" {
		http.Error(w, "missing limit parameter", http.StatusBadRequest)
		return
	}
	offset, err := strconv.Atoi(offsetStr)
	if err != nil {
		http.Error(w, "invalid offset format", http.StatusBadRequest)
		return
	}

	prods, pag, err := ph.ps.ListProducts(r.Context(), limit, offset)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	resp := dto.ListProductsResponse{
		Data:       prods,
		Pagination: *pag,
	}

	data, err := json.Marshal(resp)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if _, err := w.Write(data); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}
