package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"assignment1-adp2/order-service/internal/ports"
)

type HTTPPaymentClient struct {
	baseURL string
	client  *http.Client
}

func NewHTTPPaymentClient(baseURL string, client *http.Client) ports.PaymentClient {
	return &HTTPPaymentClient{baseURL: strings.TrimRight(baseURL, "/"), client: client}
}

func (c *HTTPPaymentClient) AuthorizePayment(ctx context.Context, orderID string, amount int64) (*ports.PaymentResponse, error) {
	payload := map[string]any{
		"order_id": orderID,
		"amount":   amount,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/payments", c.baseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return c.fetchExistingPayment(ctx, orderID)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusCreated || resp.StatusCode == http.StatusOK {
		var response struct {
			TransactionID string `json:"transaction_id"`
			Status        string `json:"status"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
			return c.fetchExistingPayment(ctx, orderID)
		}
		return &ports.PaymentResponse{Status: response.Status, TransactionID: response.TransactionID}, nil
	}

	if resp.StatusCode == http.StatusServiceUnavailable || resp.StatusCode >= 500 {
		return c.fetchExistingPayment(ctx, orderID)
	}

	if resp.StatusCode == http.StatusBadRequest {
		return nil, errors.New("payment request invalid")
	}

	return nil, errors.New("payment service returned invalid status")
}

func (c *HTTPPaymentClient) fetchExistingPayment(ctx context.Context, orderID string) (*ports.PaymentResponse, error) {
	url := fmt.Sprintf("%s/payments/%s", c.baseURL, orderID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, ports.ErrPaymentServiceUnavailable
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, ports.ErrPaymentServiceUnavailable
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		var response struct {
			TransactionID string `json:"transaction_id"`
			Status        string `json:"status"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
			return nil, ports.ErrPaymentServiceUnavailable
		}
		return &ports.PaymentResponse{Status: response.Status, TransactionID: response.TransactionID}, nil
	}

	return nil, ports.ErrPaymentServiceUnavailable
}
