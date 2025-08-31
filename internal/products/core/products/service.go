package products

import (
	"context"
	"encoding/json"
	"log"
	"runtime"
	"strconv"
	"universe-test-task/internal/products/inbound/http/products/dto"
	"universe-test-task/internal/products/outbound/metrics"
	"universe-test-task/internal/products/outbound/postgres/entities"
	"universe-test-task/internal/products/outbound/postgres/repositories"
	"universe-test-task/pkg/sqs"
)

type service struct {
	pr    repositories.Products
	queue sqs.Broker
	jobs  chan interface{}
}

func NewService(pr repositories.Products, queue sqs.Broker) *service {
	s := &service{pr: pr, queue: queue, jobs: make(chan interface{}, 1024)}

	for i := 0; i < runtime.NumCPU(); i++ {
		go s.queueWorker()
	}

	return s
}

func (ps *service) queueWorker() {
	for job := range ps.jobs {
		var m, t string
		switch v := job.(type) {
		case *entities.ProductEntity:
			data, err := json.Marshal(*v)
			if err != nil {
				log.Println("Error marshalling data", err)
				continue
			}
			m = string(data)
			t = "created"
		case int:
			m = strconv.Itoa(v)
			t = "deleted"
		default:
			log.Printf("unsupported job type: %T", v)
			continue
		}

		err := ps.queue.Send(m, t)
		if err != nil {
			log.Println("Error sending message", err)
			continue
		}
	}
}

func (ps *service) CreateProduct(ctx context.Context, body *dto.CreateProductRequest) (*entities.ProductEntity, error) {
	p, err := ps.pr.CreateProduct(ctx, body)
	if err != nil {
		return nil, err
	}

	metrics.ProductsCreated.Inc()
	ps.jobs <- p

	return p, nil
}

func (ps *service) DeleteProduct(ctx context.Context, id int) error {
	r, err := ps.pr.DeleteProduct(ctx, id)
	if err != nil {
		return err
	}
	if r == 0 {
		return ErrProductNotFound
	}

	metrics.ProductsDeleted.Inc()
	ps.jobs <- id

	return nil
}

func (ps *service) ListProducts(ctx context.Context, limit, offset int) ([]entities.ProductEntity, *dto.Pagination, error) {
	products, count, err := ps.pr.ListProductsPaginated(ctx, limit, offset)
	if err != nil {
		return nil, nil, err
	}

	return products, &dto.Pagination{
		Page:  offset/limit + 1,
		Size:  limit,
		Total: count,
	}, nil
}
