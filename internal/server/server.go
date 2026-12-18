package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/antoniog85/testing-go/internal/httpapi"
	"github.com/antoniog85/testing-go/internal/orders"
	"github.com/antoniog85/testing-go/internal/postgres"
	"github.com/antoniog85/testing-go/internal/restaurant"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Server owns the wired HTTP server and PostgreSQL connection pool.
type Server struct {
	addr       string
	httpServer *http.Server
	pool       *pgxpool.Pool
	serveErr   chan error
	logger     *slog.Logger
}

// Start connects to PostgreSQL, runs migrations, wires dependencies, and starts serving HTTP traffic.
func Start(ctx context.Context, cfg Config, logger *slog.Logger) (*Server, error) {
	if logger == nil {
		logger = slog.Default()
	}

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("create postgres pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	if err := postgres.Migrate(ctx, pool); err != nil {
		pool.Close()
		return nil, fmt.Errorf("run postgres migrations: %w", err)
	}

	store := postgres.NewOrderStore(pool)
	restClient := restaurant.NewClient(cfg.RestaurantBaseURL)
	svc := orders.NewService(restClient, store)
	handler := httpapi.NewHandler(svc, store, logger)

	ln, err := net.Listen("tcp", cfg.ListenAddr)
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("listen %s: %w", cfg.ListenAddr, err)
	}

	httpSrv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	srv := &Server{
		addr:       ln.Addr().String(),
		httpServer: httpSrv,
		pool:       pool,
		serveErr:   make(chan error, 1),
		logger:     logger,
	}

	go func() {
		err := httpSrv.Serve(ln)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			srv.serveErr <- err
		}
		close(srv.serveErr)
	}()

	logger.Info("server started", "addr", srv.addr)
	return srv, nil
}

// Addr returns the bound TCP address (host:port) of the HTTP listener.
func (s *Server) Addr() string {
	return s.addr
}

// Shutdown gracefully drains HTTP connections and closes the PostgreSQL pool.
func (s *Server) Shutdown(ctx context.Context) error {
	shutdownErr := s.httpServer.Shutdown(ctx)
	s.pool.Close()

	var serveErr error
	if err, ok := <-s.serveErr; ok {
		serveErr = err
	}
	return errors.Join(shutdownErr, serveErr)
}
