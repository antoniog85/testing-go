package binarygostub_test

import (
	"bufio"
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/antoniog85/testing-go/e2e/suite"
	"github.com/antoniog85/testing-go/e2e/testpg"
	"github.com/stretchr/testify/require"
)

func TestBinaryE2E(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping binary e2e suite in -short mode")
	}

	binPath := buildInstrumentedBinary(t)
	dbURL := testpg.HostURL(t)
	stub := newGoStub(t)
	baseURL := startBinary(t, binPath, dbURL, stub.URL(), os.Getenv("E2E_COVER_DIR"))

	suite.Run(t, baseURL, stub)
}

func TestBinaryLifecycle(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping binary lifecycle test in -short mode")
	}

	binPath := buildInstrumentedBinary(t)

	t.Run("ExitsNonZeroWhenDatabaseURLMissing", func(t *testing.T) {
		cmd := exec.Command(binPath)
		cmd.Env = []string{
			"RESTAURANT_BASE_URL=http://127.0.0.1:19999",
		}
		err := cmd.Run()
		require.Error(t, err, "binary must exit non-zero without DATABASE_URL")
	})

	t.Run("FlushesCoverageCountersOnSIGTERM", func(t *testing.T) {
		coverDir := t.TempDir()
		dbURL := testpg.HostURL(t)
		stub := newGoStub(t)

		t.Run("RunAndStop", func(t *testing.T) {
			baseURL := startBinary(t, binPath, dbURL, stub.URL(), coverDir)

			resp, err := http.Get(baseURL + "/readyz")
			require.NoError(t, err)
			_ = resp.Body.Close()
			require.Equal(t, http.StatusOK, resp.StatusCode)
		})

		entries, err := os.ReadDir(coverDir)
		require.NoError(t, err)
		require.NotEmpty(t, entries, "expected GOCOVERDIR coverage files after SIGTERM")
	})
}

func buildInstrumentedBinary(t *testing.T) string {
	t.Helper()
	binPath := filepath.Join(t.TempDir(), "orders-api")
	cmd := exec.Command("go", "build", "-cover", "-o", binPath, "./cmd/api")
	cmd.Dir = findRepoRoot(t)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "go build -cover ./cmd/api: %s", string(out))
	return binPath
}

func startBinary(t *testing.T, binPath, dbURL, restaurantURL, coverDir string) string {
	t.Helper()
	vars := suite.SharedSUTEnv(dbURL, restaurantURL)
	vars["LISTEN_ADDR"] = "127.0.0.1:0"

	cmd := exec.Command(binPath)
	cmd.Env = mergeEnv(os.Environ(), vars)
	if coverDir != "" {
		cmd.Env = append(cmd.Env, "GOCOVERDIR="+coverDir)
	}

	stdout, err := cmd.StdoutPipe()
	require.NoError(t, err, "attach binary stdout pipe")
	var stderrBuf safeBuffer
	cmd.Stderr = &stderrBuf

	require.NoError(t, cmd.Start(), "start compiled api binary")

	addrCh := make(chan string, 1)
	var stdoutBuf safeBuffer
	scanDone := make(chan struct{})
	go func() {
		defer close(scanDone)
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			line := scanner.Text()
			_, _ = stdoutBuf.Write([]byte(line + "\n"))

			var entry struct {
				Msg  string `json:"msg"`
				Addr string `json:"addr"`
			}
			if json.Unmarshal([]byte(line), &entry) == nil && entry.Msg == "server started" && entry.Addr != "" {
				select {
				case addrCh <- entry.Addr:
				default:
				}
			}
		}
	}()

	waitDone := make(chan error, 1)
	go func() {
		<-scanDone
		waitDone <- cmd.Wait()
	}()

	t.Cleanup(func() {
		if cmd.Process != nil {
			_ = cmd.Process.Signal(syscall.SIGTERM)
		}
		select {
		case waitErr := <-waitDone:
			if waitErr != nil {
				t.Errorf("compiled binary exited with error: %v", waitErr)
			}
		case <-time.After(10 * time.Second):
			if cmd.Process != nil {
				_ = cmd.Process.Kill()
			}
			t.Errorf("compiled binary did not exit cleanly after SIGTERM")
		}
		if t.Failed() {
			t.Logf("binary stdout:\n%s\nbinary stderr:\n%s", stdoutBuf.String(), stderrBuf.String())
		}
	})

	var addr string
	select {
	case addr = <-addrCh:
	case waitErr := <-waitDone:
		t.Fatalf("binary exited before listening: %v\nstdout:\n%s\nstderr:\n%s", waitErr, stdoutBuf.String(), stderrBuf.String())
	case <-time.After(15 * time.Second):
		t.Fatalf("timed out waiting for binary to log listening addr\nstdout:\n%s\nstderr:\n%s", stdoutBuf.String(), stderrBuf.String())
	}

	baseURL := "http://" + addr
	suite.WaitForReadyz(t, baseURL, 10*time.Second)
	return baseURL
}

func mergeEnv(base []string, overrides map[string]string) []string {
	merged := make([]string, 0, len(base)+len(overrides))
	for _, kv := range base {
		k, _, ok := strings.Cut(kv, "=")
		if ok {
			if _, overridden := overrides[k]; overridden || k == "GOCOVERDIR" {
				continue
			}
		}
		merged = append(merged, kv)
	}
	for k, v := range overrides {
		merged = append(merged, k+"="+v)
	}
	return merged
}

func findRepoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	require.True(t, ok, "resolve caller path")
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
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
