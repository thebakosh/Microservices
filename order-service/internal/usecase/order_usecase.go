package usecase

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"assignment1-adp2/order-service/internal/domain"
	"assignment1-adp2/order-service/internal/ports"
)

type OrderUsecase struct {
	repo          ports.OrderRepository
	paymentClient ports.PaymentClient
}

var (
	ErrInvalidAmount             = errors.New("amount must be greater than zero")
	ErrOrderNotFound             = errors.New("order not found")
	ErrInvalidStatus             = errors.New("invalid order status")
	ErrCancelNotAllowed          = errors.New("only pending orders can be cancelled")
	ErrPaymentServiceUnavailable = errors.New("payment service unavailable")
)

func NewOrderUsecase(repo ports.OrderRepository, paymentClient ports.PaymentClient) *OrderUsecase {
	return &OrderUsecase{repo: repo, paymentClient: paymentClient}
}

type CreateOrderInput struct {
	CustomerID string
	ItemName   string
	Amount     int64
}

func (u *OrderUsecase) CreateOrder(ctx context.Context, input CreateOrderInput) (*domain.Order, error) {
	if input.Amount <= 0 {
		return nil, ErrInvalidAmount
	}

	order := domain.NewOrder(generateID(), input.CustomerID, input.ItemName, input.Amount)
	if err := u.repo.Create(ctx, order); err != nil {
		return nil, err
	}

	go u.processPaymentAsync(order)
	return order, nil
}

func (u *OrderUsecase) processPaymentAsync(order *domain.Order) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	paymentResult, err := u.paymentClient.AuthorizePayment(ctx, order.ID, order.Amount)
	if err != nil {
		_ = u.repo.UpdateStatusIfPending(ctx, order.ID, domain.OrderStatusFailed)
		return
	}

	if paymentResult.Status == "Authorized" {
		_ = u.repo.UpdateStatusIfPending(ctx, order.ID, domain.OrderStatusPaid)
		return
	}

	_ = u.repo.UpdateStatusIfPending(ctx, order.ID, domain.OrderStatusFailed)
}

func (u *OrderUsecase) GetOrder(ctx context.Context, id string) (*domain.Order, error) {
	order, err := u.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	return order, nil
}

func (u *OrderUsecase) GetOrdersByStatus(ctx context.Context, status string) ([]*domain.Order, error) {
	if !domain.IsValidStatus(status) {
		return nil, ErrInvalidStatus
	}

	orders, err := u.repo.GetByStatus(ctx, status)
	if err != nil {
		return nil, err
	}
	return orders, nil
}

func (u *OrderUsecase) CancelOrder(ctx context.Context, id string) error {
	order, err := u.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrOrderNotFound
		}
		return err
	}

	if !order.CanBeCancelled() {
		return ErrCancelNotAllowed
	}

	return u.repo.UpdateStatus(ctx, id, domain.OrderStatusCancelled)
}

func generateID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}
