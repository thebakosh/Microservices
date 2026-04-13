package ports

import (
	"context"
	"errors"
)

var ErrPaymentServiceUnavailable = errors.New("payment service unavailable")

type PaymentResponse struct {
	Status        string
	TransactionID string
}

type PaymentClient interface {
	AuthorizePayment(ctx context.Context, orderID string, amount int64) (*PaymentResponse, error)
}
