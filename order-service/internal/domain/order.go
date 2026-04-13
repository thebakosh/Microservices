package domain

import "time"

type Order struct {
	ID         string
	CustomerID string
	ItemName   string
	Amount     int64
	Status     string
	CreatedAt  time.Time
}

const (
	OrderStatusPending   = "Pending"
	OrderStatusPaid      = "Paid"
	OrderStatusFailed    = "Failed"
	OrderStatusCancelled = "Cancelled"
)

var validOrderStatuses = map[string]struct{}{
	OrderStatusPending:   {},
	OrderStatusPaid:      {},
	OrderStatusFailed:    {},
	OrderStatusCancelled: {},
}

func NewOrder(id, customerID, itemName string, amount int64) *Order {
	return &Order{
		ID:         id,
		CustomerID: customerID,
		ItemName:   itemName,
		Amount:     amount,
		Status:     OrderStatusPending,
		CreatedAt:  time.Now().UTC(),
	}
}

func IsValidStatus(status string) bool {
	_, ok := validOrderStatuses[status]
	return ok
}

func (o *Order) CanBeCancelled() bool {
	return o.Status == OrderStatusPending
}
