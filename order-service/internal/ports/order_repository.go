package ports

import (
	"assignment1-adp2/order-service/internal/domain"
	"context"
)

type OrderRepository interface {
	Create(ctx context.Context, order *domain.Order) error
	GetByID(ctx context.Context, id string) (*domain.Order, error)
	GetByStatus(ctx context.Context, status string) ([]*domain.Order, error)
	UpdateStatus(ctx context.Context, id, status string) error
	UpdateStatusIfPending(ctx context.Context, id, status string) error
}
