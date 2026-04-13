package ports

import (
	"assignment1-adp2/payment-service/internal/domain"
	"context"
)

type PaymentRepository interface {
	Create(ctx context.Context, payment *domain.Payment) error
	GetByOrderID(ctx context.Context, orderID string) (*domain.Payment, error)
}
