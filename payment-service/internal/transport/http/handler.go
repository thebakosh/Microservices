package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"assignment1-adp2/payment-service/internal/domain"
	"assignment1-adp2/payment-service/internal/usecase"
)

type PaymentHandler struct {
	usecase *usecase.PaymentUsecase
}

func NewPaymentHandler(usecase *usecase.PaymentUsecase) *PaymentHandler {
	return &PaymentHandler{usecase: usecase}
}

func (h *PaymentHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/payments", h.handlePayments)
	mux.HandleFunc("/payments/", h.handlePayment)
}

func (h *PaymentHandler) handlePayments(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		OrderID string `json:"order_id"`
		Amount  int64  `json:"amount"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	if req.OrderID == "" || req.Amount <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "order_id and amount are required"})
		return
	}

	payment, err := h.usecase.ProcessPayment(r.Context(), req.OrderID, req.Amount)
	if err != nil {
		if errors.Is(err, usecase.ErrInvalidAmount) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to process payment"})
		return
	}

	writeJSON(w, http.StatusCreated, paymentResponse(payment))
}

func (h *PaymentHandler) handlePayment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	orderID := strings.TrimPrefix(r.URL.Path, "/payments/")
	if orderID == "" {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	payment, err := h.usecase.GetPaymentByOrderID(r.Context(), orderID)
	if err != nil {
		if errors.Is(err, usecase.ErrPaymentNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "payment not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to fetch payment"})
		return
	}
	writeJSON(w, http.StatusOK, paymentResponse(payment))
}

func paymentResponse(payment *domain.Payment) map[string]any {
	return map[string]any{
		"id":             payment.ID,
		"order_id":       payment.OrderID,
		"transaction_id": payment.TransactionID,
		"amount":         payment.Amount,
		"status":         payment.Status,
		"created_at":     payment.CreatedAt,
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
