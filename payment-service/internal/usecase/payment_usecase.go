package usecase

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	"assignment1-adp2/payment-service/internal/domain"
	"assignment1-adp2/payment-service/internal/ports"
)

type PaymentUsecase struct {
	repo ports.PaymentRepository
}

var (
	ErrInvalidAmount   = errors.New("amount must be greater than zero")
	ErrPaymentNotFound = errors.New("payment not found")
)

func NewPaymentUsecase(repo ports.PaymentRepository) *PaymentUsecase {
	return &PaymentUsecase{repo: repo}
}

func (u *PaymentUsecase) ProcessPayment(ctx context.Context, orderID string, amount int64) (*domain.Payment, error) {
	if amount <= 0 {
		return nil, ErrInvalidAmount
	}

	existing, err := u.repo.GetByOrderID(ctx, orderID)
	if err == nil {
		return existing, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	status := domain.PaymentStatusAuthorized
	if amount > 100000 {
		status = domain.PaymentStatusDeclined
	}

	payment := domain.NewPayment(generateID(), orderID, generateID(), amount, status)

	if err := u.repo.Create(ctx, payment); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return u.repo.GetByOrderID(ctx, orderID)
		}
		return nil, err
	}

	return payment, nil
}

func (u *PaymentUsecase) GetPaymentByOrderID(ctx context.Context, orderID string) (*domain.Payment, error) {
	payment, err := u.repo.GetByOrderID(ctx, orderID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrPaymentNotFound
		}
		return nil, err
	}
	return payment, nil
}

func generateID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return time.Now().UTC().Format("20060102150405.000000000")
	}
	return hex.EncodeToString(b)
}
