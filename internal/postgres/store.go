package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/antoniog85/testing-go/internal/orders"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// OrderStore persists and retrieves Order aggregates in PostgreSQL.
type OrderStore struct {
	pool *pgxpool.Pool
}

// NewOrderStore constructs an OrderStore backed by pool.
func NewOrderStore(pool *pgxpool.Pool) *OrderStore {
	return &OrderStore{pool: pool}
}

// Ping verifies database connectivity for readiness checks.
func (s *OrderStore) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

// Save inserts a placed Order into PostgreSQL.
func (s *OrderStore) Save(ctx context.Context, order orders.Order) error {
	const query = `INSERT INTO orders (order_id, meal) VALUES ($1, $2)`
	if _, err := s.pool.Exec(ctx, query, order.ID(), order.Meal()); err != nil {
		return fmt.Errorf("insert order: %w", err)
	}
	return nil
}

type orderRow struct {
	orderID string
	meal    string
}

// FindByID loads an Order by order_id, returning ErrOrderNotFound if absent.
func (s *OrderStore) FindByID(ctx context.Context, id string) (orders.Order, error) {
	const query = `SELECT order_id, meal FROM orders WHERE order_id = $1`

	var row orderRow
	err := s.pool.QueryRow(ctx, query, id).Scan(&row.orderID, &row.meal)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return orders.Order{}, orders.ErrOrderNotFound
		}
		return orders.Order{}, fmt.Errorf("select order: %w", err)
	}

	return orders.NewOrder(row.orderID, row.meal)
}
