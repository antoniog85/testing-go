// Package httpapi exposes the HTTP/JSON transport adapter for food ordering operations.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/antoniog85/testing-go/internal/orders"
)

type orderService interface {
	Place(ctx context.Context, meal string) (orders.Order, error)
	Get(ctx context.Context, id string) (orders.Order, error)
}

type readinessChecker interface {
	Ping(ctx context.Context) error
}

// Handler serves the Food Ordering HTTP API.
type Handler struct {
	svc    orderService
	ready  readinessChecker
	logger *slog.Logger
}

// NewHandler constructs the HTTP handler with routing, logging, and panic recovery.
func NewHandler(svc orderService, ready readinessChecker, logger *slog.Logger) http.Handler {
	h := &Handler{
		svc:    svc,
		ready:  ready,
		logger: logger,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /readyz", h.handleReadyz)
	mux.HandleFunc("POST /v1/orders", h.handleCreateOrder)
	mux.HandleFunc("GET /v1/orders/{orderID}", h.handleGetOrder)

	return h.withMiddleware(mux)
}

type createOrderRequest struct {
	Meal string `json:"meal"`
}

type orderResponse struct {
	OrderID string `json:"order_id"`
	Meal    string `json:"meal"`
}

type statusResponse struct {
	Status string `json:"status"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func (h *Handler) handleReadyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := h.ready.Ping(ctx); err != nil {
		h.logger.WarnContext(r.Context(), "readiness check failed", "error", err)
		writeJSON(w, http.StatusServiceUnavailable, statusResponse{Status: "unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, statusResponse{Status: "ready"})
}

func (h *Handler) handleCreateOrder(w http.ResponseWriter, r *http.Request) {
	var req createOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid json body"})
		return
	}

	order, err := h.svc.Place(r.Context(), req.Meal)
	if err != nil {
		h.writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, orderResponse{
		OrderID: order.ID(),
		Meal:    order.Meal(),
	})
}

func (h *Handler) handleGetOrder(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("orderID")
	order, err := h.svc.Get(r.Context(), orderID)
	if err != nil {
		h.writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, orderResponse{
		OrderID: order.ID(),
		Meal:    order.Meal(),
	})
}

func (h *Handler) writeDomainError(w http.ResponseWriter, r *http.Request, err error) {
	status, msg := mapDomainError(err)
	if status >= http.StatusInternalServerError {
		h.logger.ErrorContext(r.Context(), "request failed", "status", status, "error", err)
	}
	writeJSON(w, status, errorResponse{Error: msg})
}

func mapDomainError(err error) (int, string) {
	switch {
	case errors.Is(err, orders.ErrInvalidMeal):
		return http.StatusBadRequest, "invalid meal"
	case errors.Is(err, orders.ErrInvalidOrderID):
		return http.StatusBadRequest, "invalid order id"
	case errors.Is(err, orders.ErrOrderNotFound):
		return http.StatusNotFound, "order not found"
	case errors.Is(err, orders.ErrRestaurantUnavailable):
		return http.StatusBadGateway, "downstream restaurant unavailable"
	default:
		return http.StatusInternalServerError, "internal server error"
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (h *Handler) withMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		defer func() {
			if recPanic := recover(); recPanic != nil {
				h.logger.ErrorContext(r.Context(), "panic recovered", "panic", recPanic)
				writeJSON(rec, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
			}
			h.logger.InfoContext(r.Context(), "http request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", rec.status,
				"duration_ms", time.Since(start).Milliseconds(),
			)
		}()

		next.ServeHTTP(rec, r)
	})
}
