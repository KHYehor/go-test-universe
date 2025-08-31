package main

import (
	"github.com/joho/godotenv"
	"log"
	"os"
	"universe-test-task/internal/notifications/core/products"
	"universe-test-task/pkg/sqs"
)

func init() {
	// Load .env.products into process environment
	if err := godotenv.Load(".env.notifications"); err != nil {
		log.Fatal("Error loading .env file")
	}
}

func main() {
	queue, err := sqs.NewQueue(os.Getenv("QUEUE_CONNECTION"), os.Getenv("QUEUE_REGION"), os.Getenv("QUEUE_NAME"))
	if err != nil {
		log.Fatal("Error connecting to queue")
	}
	l := products.NewQueueListener(queue)
	log.Println("Listening messages...")
	l.Listen()
}
