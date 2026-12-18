// Package orders models food ordering domain entities and use cases.
package orders

import (
	"errors"
	"strings"
)

var (
	ErrInvalidMeal           = errors.New("meal must not be empty")
	ErrInvalidOrderID        = errors.New("order id must not be empty")
	ErrOrderNotFound         = errors.New("order not found")
	ErrRestaurantUnavailable = errors.New("downstream restaurant unavailable")
)

// Order is a persisted food order placed with the downstream restaurant.
type Order struct {
	id   string
	meal string
}

// NewOrder validates and constructs an Order.
func NewOrder(id, meal string) (Order, error) {
	trimmedID := strings.TrimSpace(id)
	if trimmedID == "" {
		return Order{}, ErrInvalidOrderID
	}
	trimmedMeal := strings.TrimSpace(meal)
	if trimmedMeal == "" {
		return Order{}, ErrInvalidMeal
	}
	return Order{
		id:   trimmedID,
		meal: trimmedMeal,
	}, nil
}

// ID returns the order identifier assigned by the restaurant.
func (o Order) ID() string { return o.id }

// Meal returns the ordered meal name.
func (o Order) Meal() string { return o.meal }
