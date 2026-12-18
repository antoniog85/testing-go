// Package testpg provisions isolated PostgreSQL instances for E2E test packages.
package testpg

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/network"
)

const (
	pgAlias    = "postgres"
	pgDB       = "orders"
	pgUser     = "postgres"
	pgPassword = "postgres"
)

// HostURL returns a PostgreSQL DSN reachable from processes running on the host.
// If TEST_DATABASE_URL is set, it is reused directly instead of starting a container.
func HostURL(t *testing.T) string {
	t.Helper()
	if override := os.Getenv("TEST_DATABASE_URL"); override != "" {
		return override
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	ctr, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase(pgDB),
		postgres.WithUsername(pgUser),
		postgres.WithPassword(pgPassword),
		postgres.BasicWaitStrategies(),
	)
	if ctr != nil {
		t.Cleanup(func() {
			termCtx, termCancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer termCancel()
			_ = ctr.Terminate(termCtx)
		})
	}
	require.NoError(t, err, "start postgres container")

	dsn, err := ctr.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err, "resolve postgres host connection string")
	return dsn
}

// StartNetworked starts a Docker bridge network and a PostgreSQL container aliased as "postgres",
// returning the network and the in-network DSN for containerized SUTs.
func StartNetworked(t *testing.T) (*testcontainers.DockerNetwork, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	net, err := network.New(ctx)
	require.NoError(t, err, "create docker network")
	t.Cleanup(func() {
		rmCtx, rmCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer rmCancel()
		_ = net.Remove(rmCtx)
	})

	ctr, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase(pgDB),
		postgres.WithUsername(pgUser),
		postgres.WithPassword(pgPassword),
		postgres.BasicWaitStrategies(),
		network.WithNetwork([]string{pgAlias}, net),
	)
	if ctr != nil {
		t.Cleanup(func() {
			termCtx, termCancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer termCancel()
			_ = ctr.Terminate(termCtx)
		})
	}
	require.NoError(t, err, "start networked postgres container")

	dsn := fmt.Sprintf("postgres://%s:%s@%s:5432/%s?sslmode=disable", pgUser, pgPassword, pgAlias, pgDB)
	return net, dsn
}
