package orders

import (
	"context"
	"strings"
)

type restaurantClient interface {
	PlaceOrder(ctx context.Context, meal string) (string, error)
}

type orderStore interface {
	Save(ctx context.Context, order Order) error
	FindByID(ctx context.Context, id string) (Order, error)
}

// Service orchestrates placing food orders with the downstream restaurant and storing them.
type Service struct {
	restaurant restaurantClient
	store      orderStore
}

// NewService constructs a Service wired with its restaurant client and order store.
func NewService(restaurant restaurantClient, store orderStore) *Service {
	return &Service{
		restaurant: restaurant,
		store:      store,
	}
}

// Place sends the meal to the downstream restaurant and stores the returned order ID.
func (s *Service) Place(ctx context.Context, meal string) (Order, error) {
	trimmedMeal := strings.TrimSpace(meal)
	if trimmedMeal == "" {
		return Order{}, ErrInvalidMeal
	}

	orderID, err := s.restaurant.PlaceOrder(ctx, trimmedMeal)
	if err != nil {
		return Order{}, err
	}

	order, err := NewOrder(orderID, trimmedMeal)
	if err != nil {
		return Order{}, ErrRestaurantUnavailable
	}

	if err := s.store.Save(ctx, order); err != nil {
		return Order{}, err
	}
	return order, nil
}

// Get retrieves a previously placed order by its ID.
func (s *Service) Get(ctx context.Context, id string) (Order, error) {
	trimmedID := strings.TrimSpace(id)
	if trimmedID == "" {
		return Order{}, ErrInvalidOrderID
	}
	return s.store.FindByID(ctx, trimmedID)
}
