package containerwiremock_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/network"
	"github.com/testcontainers/testcontainers-go/wait"
)

const wiremockAlias = "wiremock"

type wireMockStub struct {
	hostURL      string
	containerURL string
	httpClient   *http.Client
}

func newWireMockStub(t *testing.T, net *testcontainers.DockerNetwork) *wireMockStub {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	ctr, err := testcontainers.Run(ctx, "wiremock/wiremock:3.12.1",
		testcontainers.WithExposedPorts("8080/tcp"),
		testcontainers.WithWaitStrategy(
			wait.ForHTTP("/__admin/health").WithPort("8080/tcp").WithStartupTimeout(60*time.Second),
		),
		network.WithNetwork([]string{wiremockAlias}, net),
	)
	if ctr != nil {
		t.Cleanup(func() {
			termCtx, termCancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer termCancel()
			_ = ctr.Terminate(termCtx)
		})
	}
	require.NoError(t, err, "start wiremock container")

	hostURL, err := ctr.PortEndpoint(ctx, "8080/tcp", "http")
	require.NoError(t, err, "resolve wiremock host url")

	return &wireMockStub{
		hostURL:      hostURL,
		containerURL: fmt.Sprintf("http://%s:8080", wiremockAlias),
		httpClient:   &http.Client{Timeout: 10 * time.Second},
	}
}

func (w *wireMockStub) ContainerURL() string {
	return w.containerURL
}

func (w *wireMockStub) StubOrder(t *testing.T, meal string, status int, orderID string) {
	t.Helper()
	payload := map[string]string{"error": http.StatusText(status)}
	if status == http.StatusOK {
		payload = map[string]string{"order_id": orderID}
	}
	rawBody, err := json.Marshal(payload)
	require.NoError(t, err, "marshal wiremock stub body")

	mapping := map[string]any{
		"request": map[string]any{
			"method":  http.MethodPost,
			"urlPath": "/restaurant/v1/orders",
			"bodyPatterns": []map[string]any{
				{"equalToJson": mustMarshalMeal(t, meal)},
			},
		},
		"response": map[string]any{
			"status": status,
			"headers": map[string]string{
				"Content-Type": "application/json",
			},
			"body": string(rawBody),
		},
	}

	id := w.createMapping(t, mapping)
	t.Cleanup(func() { w.deleteMapping(id) })
}

func (w *wireMockStub) RecordedCalls(t *testing.T, meal string) int {
	t.Helper()
	query, err := json.Marshal(map[string]any{
		"method":  http.MethodPost,
		"urlPath": "/restaurant/v1/orders",
		"bodyPatterns": []map[string]any{
			{"equalToJson": mustMarshalMeal(t, meal)},
		},
	})
	require.NoError(t, err, "marshal wiremock request query")

	resp, err := w.httpClient.Post(w.hostURL+"/__admin/requests/find", "application/json", bytes.NewReader(query))
	require.NoError(t, err, "query wiremock recorded requests")
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode, "wiremock /__admin/requests/find status")

	var decoded struct {
		Requests []json.RawMessage `json:"requests"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&decoded), "decode wiremock requests")
	return len(decoded.Requests)
}

func mustMarshalMeal(t *testing.T, meal string) string {
	t.Helper()
	raw, err := json.Marshal(map[string]string{"meal": meal})
	require.NoError(t, err)
	return string(raw)
}

func (w *wireMockStub) createMapping(t *testing.T, mapping map[string]any) string {
	t.Helper()
	raw, err := json.Marshal(mapping)
	require.NoError(t, err, "marshal wiremock mapping")

	resp, err := w.httpClient.Post(w.hostURL+"/__admin/mappings", "application/json", bytes.NewReader(raw))
	require.NoError(t, err, "post wiremock mapping")
	defer resp.Body.Close()
	bodyBytes, _ := io.ReadAll(resp.Body)
	require.Equal(t, http.StatusCreated, resp.StatusCode, "wiremock create mapping: %s", string(bodyBytes))

	var created struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(bodyBytes, &created), "decode wiremock mapping id")
	return created.ID
}

func (w *wireMockStub) deleteMapping(id string) {
	req, err := http.NewRequest(http.MethodDelete, w.hostURL+"/__admin/mappings/"+id, nil)
	if err != nil {
		return
	}
	resp, err := w.httpClient.Do(req)
	if err == nil {
		_ = resp.Body.Close()
	}
}
