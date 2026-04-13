package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	runtimepkg "runtime"
	"strings"

	"assignment1-adp2/order-service/internal/domain"
	"assignment1-adp2/order-service/internal/usecase"
)

type OrderHandler struct {
	usecase      *usecase.OrderUsecase
	frontendFile string
	staticDir    string
}

func NewOrderHandler(usecase *usecase.OrderUsecase) *OrderHandler {
	baseDir := resolveUIBase()
	return &OrderHandler{
		usecase:      usecase,
		frontendFile: filepath.Join(baseDir, "ui", "html", "index.html"),
		staticDir:    filepath.Join(baseDir, "ui", "css"),
	}
}

func (h *OrderHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.Handle("/css/", http.StripPrefix("/css/", http.FileServer(http.Dir(h.staticDir))))
	mux.HandleFunc("/", h.handleFrontend)
	mux.HandleFunc("/orders", h.handleOrders)
	mux.HandleFunc("/orders/", h.handleOrder)
}

func resolveUIBase() string {
	if exists(filepath.Join("ui", "html", "index.html")) && exists(filepath.Join("ui", "css")) {
		return "."
	}

	if wd, err := os.Getwd(); err == nil {
		if exists(filepath.Join(wd, "ui", "html", "index.html")) && exists(filepath.Join(wd, "ui", "css")) {
			return wd
		}
	}

	if _, file, _, ok := runtimepkg.Caller(0); ok {
		srcRoot := filepath.Join(filepath.Dir(file), "..", "..", "..")
		if exists(filepath.Join(srcRoot, "ui", "html", "index.html")) && exists(filepath.Join(srcRoot, "ui", "css")) {
			return srcRoot
		}
	}

	return "."
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func (h *OrderHandler) handleFrontend(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		handleNotFound(w)
		return
	}
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	data, err := os.ReadFile(h.frontendFile)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to load frontend"})
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}

func handleNotFound(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write([]byte("404 page not found"))
}

func (h *OrderHandler) handleOrders(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var req struct {
			CustomerID string `json:"customer_id"`
			ItemName   string `json:"item_name"`
			Amount     int64  `json:"amount"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
			return
		}
		if req.CustomerID == "" || req.ItemName == "" || req.Amount <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "customer_id, item_name, and amount are required"})
			return
		}

		order, err := h.usecase.CreateOrder(r.Context(), usecase.CreateOrderInput{
			CustomerID: req.CustomerID,
			ItemName:   req.ItemName,
			Amount:     req.Amount,
		})
		if err != nil {
			if errors.Is(err, usecase.ErrInvalidAmount) {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			if errors.Is(err, usecase.ErrPaymentServiceUnavailable) {
				writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create order"})
			return
		}

		writeJSON(w, http.StatusCreated, orderToResponse(order))

	case http.MethodGet:
		status := r.URL.Query().Get("status")
		if status == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "status query param is required"})
			return
		}

		orders, err := h.usecase.GetOrdersByStatus(r.Context(), status)
		if err != nil {
			if errors.Is(err, usecase.ErrInvalidStatus) {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to load orders"})
			return
		}

		resp := make([]map[string]any, 0, len(orders))
		for _, order := range orders {
			resp = append(resp, orderToResponse(order))
		}
		writeJSON(w, http.StatusOK, resp)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *OrderHandler) handleOrder(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/orders/")
	if path == "" {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if strings.HasSuffix(path, "/cancel") {
		id := strings.TrimSuffix(path, "/cancel")
		if r.Method != http.MethodPatch {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		h.handleCancelOrder(w, r, id)
		return
	}

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	h.handleGetOrder(w, r, path)
}

func (h *OrderHandler) handleGetOrder(w http.ResponseWriter, r *http.Request, id string) {
	order, err := h.usecase.GetOrder(r.Context(), id)
	if err != nil {
		if errors.Is(err, usecase.ErrOrderNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "order not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to load order"})
		return
	}
	writeJSON(w, http.StatusOK, orderToResponse(order))
}

func (h *OrderHandler) handleCancelOrder(w http.ResponseWriter, r *http.Request, id string) {
	err := h.usecase.CancelOrder(r.Context(), id)
	if err != nil {
		if errors.Is(err, usecase.ErrOrderNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "order not found"})
			return
		}
		if errors.Is(err, usecase.ErrCancelNotAllowed) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to cancel order"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "cancelled"})
}

func orderToResponse(order *domain.Order) map[string]any {
	return map[string]any{
		"id":          order.ID,
		"customer_id": order.CustomerID,
		"item_name":   order.ItemName,
		"amount":      order.Amount,
		"status":      order.Status,
		"created_at":  order.CreatedAt,
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
