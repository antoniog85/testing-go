package containerwiremock_test

import (
	"context"
	"io"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/antoniog85/testing-go/e2e/suite"
	"github.com/antoniog85/testing-go/e2e/testpg"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/network"
	"github.com/testcontainers/testcontainers-go/wait"
)

const dockerImageTag = "orders-e2e:test"

func TestContainerWireMock(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping containerized e2e suite in -short mode")
	}

	buildDockerImage(t)
	net, dbURL := testpg.StartNetworked(t)
	stub := newWireMockStub(t, net)
	baseURL := startAPIContainer(t, net, dbURL, stub.ContainerURL())

	suite.Run(t, baseURL, stub)
}

func buildDockerImage(t *testing.T) {
	t.Helper()
	cmd := exec.Command("docker", "build", "-t", dockerImageTag, ".")
	cmd.Dir = findRepoRoot(t)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "docker build %s: %s", dockerImageTag, string(out))
}

func startAPIContainer(t *testing.T, net *testcontainers.DockerNetwork, dbURL, restaurantURL string) string {
	t.Helper()
	vars := suite.SharedSUTEnv(dbURL, restaurantURL)
	vars["LISTEN_ADDR"] = ":8080"

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	ctr, err := testcontainers.Run(ctx, dockerImageTag,
		testcontainers.WithExposedPorts("8080/tcp"),
		testcontainers.WithEnv(vars),
		testcontainers.WithWaitStrategy(
			wait.ForHTTP("/readyz").WithPort("8080/tcp").WithStartupTimeout(45*time.Second),
		),
		network.WithNetwork(nil, net),
	)
	if ctr != nil {
		t.Cleanup(func() {
			if t.Failed() {
				logCtx, logCancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer logCancel()
				if reader, logErr := ctr.Logs(logCtx); logErr == nil {
					raw, _ := io.ReadAll(reader)
					_ = reader.Close()
					t.Logf("container logs:\n%s", string(raw))
				}
			}
			termCtx, termCancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer termCancel()
			_ = ctr.Terminate(termCtx)
		})
	}
	require.NoError(t, err, "start api container")

	baseURL, err := ctr.PortEndpoint(ctx, "8080/tcp", "http")
	require.NoError(t, err, "resolve container endpoint")
	return baseURL
}

func findRepoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	require.True(t, ok, "resolve caller path")
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}
