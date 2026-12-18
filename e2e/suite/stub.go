package suite

import (
	"net/http"
	"testing"
	"time"
)

// DownstreamStub is the minimal contract any downstream restaurant stub provides to the shared E2E suite.
type DownstreamStub interface {
	StubOrder(t *testing.T, meal string, status int, orderID string)
	RecordedCalls(t *testing.T, meal string) int
}

// SharedSUTEnv returns the production environment variables shared across all SUT launch modes.
func SharedSUTEnv(dbURL, restaurantURL string) map[string]string {
	return map[string]string{
		"DATABASE_URL":        dbURL,
		"RESTAURANT_BASE_URL": restaurantURL,
		"SHUTDOWN_TIMEOUT":    "3s",
	}
}

// WaitForReadyz polls GET /readyz until the SUT responds 200 OK or fails the test on timeout.
func WaitForReadyz(t *testing.T, baseURL string, timeout time.Duration) {
	t.Helper()
	client := &http.Client{Timeout: time.Second}
	defer client.CloseIdleConnections()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		resp, err := client.Get(baseURL + "/readyz")
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("service at %s did not become ready within %s", baseURL, timeout)
}
