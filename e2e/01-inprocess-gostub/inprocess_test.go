package inprocessgostub_test

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/antoniog85/testing-go/e2e/suite"
	"github.com/antoniog85/testing-go/e2e/testpg"
	"github.com/antoniog85/testing-go/internal/server"
	"github.com/stretchr/testify/require"
)

func TestInProcessGoStub(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping postgres-backed e2e suite in -short mode")
	}

	dbURL := testpg.HostURL(t)
	stub := newGoStub(t)
	baseURL := startInProcessServer(t, dbURL, stub.URL())

	suite.Run(t, baseURL, stub)
}

func startInProcessServer(t *testing.T, dbURL, restaurantURL string) string {
	t.Helper()
	var logBuf safeBuffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))

	vars := suite.SharedSUTEnv(dbURL, restaurantURL)
	vars["LISTEN_ADDR"] = "127.0.0.1:0"

	cfg, err := server.LoadConfig(func(k string) string { return vars[k] })
	require.NoError(t, err, "load server config")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	srv, err := server.Start(ctx, cfg, logger)
	require.NoError(t, err, "start in-process server")

	t.Cleanup(func() {
		shutCtx, shutCancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer shutCancel()
		if err := srv.Shutdown(shutCtx); err != nil {
			t.Errorf("server shutdown: %v", err)
		}
		if t.Failed() {
			t.Logf("server logs:\n%s", logBuf.String())
		}
	})

	baseURL := "http://" + srv.Addr()
	suite.WaitForReadyz(t, baseURL, 10*time.Second)
	return baseURL
}

type safeBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *safeBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *safeBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return strings.TrimSpace(b.buf.String())
}
