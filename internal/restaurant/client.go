// Package restaurant implements the HTTP client for the downstream restaurant service.
package restaurant

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/antoniog85/testing-go/internal/orders"
)

// Client calls the downstream restaurant HTTP API.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// NewClient constructs a downstream restaurant HTTP Client.
func NewClient(baseURL string) *Client {
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{Timeout: 5 * time.Second},
	}
}

type placeOrderRequest struct {
	Meal string `json:"meal"`
}

type placeOrderResponse struct {
	OrderID string `json:"order_id"`
}

// PlaceOrder sends the meal to the downstream restaurant and returns its assigned order_id.
func (c *Client) PlaceOrder(ctx context.Context, meal string) (string, error) {
	payload, err := json.Marshal(placeOrderRequest{Meal: meal})
	if err != nil {
		return "", fmt.Errorf("%w: marshal request: %v", orders.ErrRestaurantUnavailable, err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/restaurant/v1/orders", bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("%w: build request: %v", orders.ErrRestaurantUnavailable, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: %v", orders.ErrRestaurantUnavailable, err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%w: status %d", orders.ErrRestaurantUnavailable, resp.StatusCode)
	}

	var decoded placeOrderResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return "", fmt.Errorf("%w: decode response: %v", orders.ErrRestaurantUnavailable, err)
	}
	if strings.TrimSpace(decoded.OrderID) == "" {
		return "", fmt.Errorf("%w: empty order_id", orders.ErrRestaurantUnavailable)
	}
	return decoded.OrderID, nil
}
