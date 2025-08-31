package repositories

import (
	"context"
	"database/sql"
	"universe-test-task/internal/products/inbound/http/products/dto"
	"universe-test-task/internal/products/outbound/postgres/entities"
)

type productsRepo struct {
	db *sql.DB
}

func NewProducts(db *sql.DB) *productsRepo {
	return &productsRepo{db}
}

func (pr *productsRepo) CreateProduct(ctx context.Context, body *dto.CreateProductRequest) (*entities.ProductEntity, error) {
	var p entities.ProductEntity

	query := "INSERT INTO products (name, price) VALUES ($1, $2) RETURNING *"
	err := pr.db.QueryRowContext(ctx, query, body.Name, body.Price).Scan(&p.Id, &p.Name, &p.Price)
	if err != nil {
		return nil, err
	}

	return &p, nil
}

func (pr *productsRepo) DeleteProduct(ctx context.Context, id int) (int64, error) {
	query := "DELETE FROM products WHERE id = $1"
	r, err := pr.db.ExecContext(ctx, query, id)
	if err != nil {
		return 0, err
	}
	rows, err := r.RowsAffected()
	if err != nil {
		return 0, err
	}

	return rows, nil
}

func (pr *productsRepo) getCount(ctx context.Context) (int, error) {
	query := "SELECT COUNT(*) FROM products"
	var count int
	err := pr.db.QueryRowContext(ctx, query).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}

// ListProductsPaginated NOTE: optimizing with goroutines may make it worse
func (pr *productsRepo) ListProductsPaginated(ctx context.Context, limit int, offset int) ([]entities.ProductEntity, int, error) {
	count, err := pr.getCount(ctx)
	if err != nil {
		return nil, 0, err
	}

	query := "SELECT * FROM products LIMIT $1 OFFSET $2"
	rows, err := pr.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	products := make([]entities.ProductEntity, 0, count)

	for rows.Next() {
		var p entities.ProductEntity
		err := rows.Scan(&p.Id, &p.Name, &p.Price)
		if err != nil {
			return nil, 0, err
		}
		products = append(products, p)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return products, count, nil
}
