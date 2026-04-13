package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"

	"assignment1-adp2/payment-service/internal/repository"
	httpTransport "assignment1-adp2/payment-service/internal/transport/http"
	"assignment1-adp2/payment-service/internal/usecase"

	_ "github.com/lib/pq"
)

func main() {
	dsn := getEnv("PAYMENT_DB_DSN", "postgres://postgres:1111@localhost:5432/paymentdb?sslmode=disable")
	port := getEnv("PAYMENT_PORT", "8081")

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("failed to connect to payment database: %v", err)
	}
	defer db.Close()

	if err := db.PingContext(context.Background()); err != nil {
		log.Fatalf("failed to ping payment database: %v", err)
	}

	if err := ensurePaymentSchema(db); err != nil {
		log.Fatalf("failed to ensure payment schema: %v", err)
	}

	paymentRepo := repository.NewPostgresPaymentRepository(db)
	paymentUsecase := usecase.NewPaymentUsecase(paymentRepo)

	handler := httpTransport.NewPaymentHandler(paymentUsecase)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	addr := ":" + port
	log.Printf("Payment Service listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("payment service failed: %v", err)
	}
}

func ensurePaymentSchema(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS payments (
    id TEXT PRIMARY KEY,
    order_id TEXT NOT NULL UNIQUE,
    transaction_id TEXT NOT NULL UNIQUE,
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
