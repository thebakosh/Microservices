package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	"assignment1-adp2/order-service/internal/repository"
	httpTransport "assignment1-adp2/order-service/internal/transport/http"
	"assignment1-adp2/order-service/internal/usecase"

	_ "github.com/lib/pq"
)

func main() {
	dsn := getEnv("ORDER_DB_DSN", "postgres://postgres:1111@localhost:5432/orderdb?sslmode=disable")
	paymentURL := getEnv("PAYMENT_SERVICE_URL", "http://localhost:8081")
	port := getEnv("ORDER_PORT", "8082")

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("failed to connect to order database: %v", err)
	}
	defer db.Close()

	if err := db.PingContext(context.Background()); err != nil {
		log.Fatalf("failed to ping order database: %v", err)
	}

	if err := ensureOrderSchema(db); err != nil {
		log.Fatalf("failed to ensure order schema: %v", err)
	}

	orderRepo := repository.NewPostgresOrderRepository(db)
	paymentClient := httpTransport.NewHTTPPaymentClient(paymentURL, &http.Client{Timeout: 2 * time.Second})
	orderUsecase := usecase.NewOrderUsecase(orderRepo, paymentClient)

	handler := httpTransport.NewOrderHandler(orderUsecase)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	addr := ":" + port
	log.Printf("Order Service listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("order service failed: %v", err)
	}
}

func ensureOrderSchema(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS orders (
    id TEXT PRIMARY KEY,
    customer_id TEXT NOT NULL,
    item_name TEXT NOT NULL,
    amount BIGINT NOT NULL CHECK (amount > 0),
    status TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);`)
	return err
}

func getEnv(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
