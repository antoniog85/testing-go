// Package suite defines the pure black-box HTTP end-to-end test suite shared across all E2E recipes.
package suite

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Run executes the core pure black-box HTTP tests against baseURL using stub as the downstream restaurant.
func Run(t *testing.T, baseURL string, stub DownstreamStub) {
	t.Helper()
	client := &http.Client{Timeout: 5 * time.Second}
	t.Cleanup(client.CloseIdleConnections)

	t.Run("HappyPaths", func(t *testing.T) {
		t.Run("PlacesOrderAndPersistsOrderID", func(t *testing.T) {
			t.Parallel()
			meal := "margherita-" + uuid.NewString()[:8]
			orderID := "ord-" + uuid.NewString()[:8]

			stub.StubOrder(t, meal, http.StatusOK, orderID)

			postResp, postBody := postOrder(t, client, baseURL, meal)
			require.Equal(t, http.StatusCreated, postResp.StatusCode, "create order body: %s", string(postBody))
			created := decodeOrder(t, postBody)
			assert.Equal(t, map[string]any{"order_id": orderID, "meal": meal}, created)

			getResp, getBody := getOrder(t, client, baseURL, orderID)
			require.Equal(t, http.StatusOK, getResp.StatusCode, "get order body: %s", string(getBody))
			assert.Equal(t, created, decodeOrder(t, getBody))

			assert.Equal(t, 1, stub.RecordedCalls(t, meal))
		})
	})

	t.Run("UnhappyPaths", func(t *testing.T) {
		t.Run("RejectsEmptyMealWithoutCallingRestaurant", func(t *testing.T) {
			t.Parallel()
			resp, _ := postOrder(t, client, baseURL, "   ")
			assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
			assert.Equal(t, 0, stub.RecordedCalls(t, "   "))
		})

		t.Run("ReturnsNotFoundForUnknownOrder", func(t *testing.T) {
			t.Parallel()
			resp, _ := getOrder(t, client, baseURL, "ord-missing-"+uuid.NewString()[:8])
			assert.Equal(t, http.StatusNotFound, resp.StatusCode)
		})

		t.Run("ReturnsBadGatewayWhenRestaurantFails", func(t *testing.T) {
			t.Parallel()
			meal := "diavola-" + uuid.NewString()[:8]

			stub.StubOrder(t, meal, http.StatusServiceUnavailable, "")

			resp, _ := postOrder(t, client, baseURL, meal)
			assert.Equal(t, http.StatusBadGateway, resp.StatusCode)
			assert.Equal(t, 1, stub.RecordedCalls(t, meal))
		})
	})
}

func postOrder(t *testing.T, client *http.Client, baseURL, meal string) (*http.Response, []byte) {
	t.Helper()
	payload, err := json.Marshal(map[string]string{"meal": meal})
	require.NoError(t, err)

	req, err := http.NewRequest(http.MethodPost, baseURL+"/v1/orders", bytes.NewReader(payload))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp, body
}

func getOrder(t *testing.T, client *http.Client, baseURL, orderID string) (*http.Response, []byte) {
	t.Helper()
	resp, err := client.Get(fmt.Sprintf("%s/v1/orders/%s", baseURL, orderID))
	require.NoError(t, err)
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp, body
}

func decodeOrder(t *testing.T, body []byte) map[string]any {
	t.Helper()
	var decoded map[string]any
	require.NoError(t, json.Unmarshal(body, &decoded), "decode order JSON: %s", string(body))
	return decoded
}
