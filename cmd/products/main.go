package main

import (
	"github.com/joho/godotenv"
	"log"
	"net/http"
	"os"
	productsService "universe-test-task/internal/products/core/products"
	httpMetrics "universe-test-task/internal/products/inbound/http/metrics"
	httpProducts "universe-test-task/internal/products/inbound/http/products"
	"universe-test-task/internal/products/outbound/metrics"
	"universe-test-task/internal/products/outbound/postgres"
	"universe-test-task/internal/products/outbound/postgres/repositories"
	"universe-test-task/pkg/sqs"
)

func init() {
	// Load .env.products into process environment
	if err := godotenv.Load(".env.products"); err != nil {
		log.Println("Error loading .env file")
	}
}

func main() {
	// Db init
	db, err := postgres.NewPostgres(os.Getenv("DB_URL"), os.Getenv("MIGRATIONS"))
	if err != nil {
		// App can't work without db
		log.Fatal("Error connecting to database")
	}
	// SQS init
	queue, err := sqs.NewQueue(os.Getenv("QUEUE_CONNECTION"), os.Getenv("QUEUE_REGION"), os.Getenv("QUEUE_NAME"))
	if err != nil {
		// App can't work without a queue
		log.Fatal("Error connecting to queue")
	}
	// Metrics register
	metrics.InitMetrics()

	// Init outbounds
	pr := repositories.NewProducts(db)

	// Init core
	ps := productsService.NewService(pr, queue)

	// Init routes
	mux := http.NewServeMux()

	httpProducts.RegisterProductsRouter(mux, ps)
	httpMetrics.RegisterMetricsRouter(mux)

	// Start listening
	log.Println("Starting server...")
	err = http.ListenAndServe(os.Getenv("HOST_URL"), mux)
	if err != nil {
		log.Fatal("Error starting server")
	}
}
