package inprocessopenapistubgodog_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"
	"github.com/stretchr/testify/require"
)

type stubEntry struct {
	status int
	body   []byte
}

type openAPIStub struct {
	srv      *httptest.Server
	router   routers.Router
	mu       sync.Mutex
	routes   map[string]stubEntry
	recorded map[string]int

	errMu          sync.Mutex
	contractErrors map[string][]error
}

func newOpenAPIStub(t *testing.T) *openAPIStub {
	t.Helper()
	specPath := filepath.Join(findRepoRoot(t), "api", "restaurant-openapi.yaml")
	loader := openapi3.NewLoader()
	doc, err := loader.LoadFromFile(specPath)
	require.NoError(t, err, "load restaurant OpenAPI spec")
	require.NoError(t, doc.Validate(context.Background()), "validate restaurant OpenAPI spec")

	router, err := gorillamux.NewRouter(doc)
	require.NoError(t, err, "build OpenAPI router")

	stub := &openAPIStub{
		router:         router,
		routes:         make(map[string]stubEntry),
		recorded:       make(map[string]int),
		contractErrors: make(map[string][]error),
	}
	stub.srv = httptest.NewServer(http.HandlerFunc(stub.serveHTTP))
	t.Cleanup(stub.srv.Close)
	return stub
}

func (s *openAPIStub) URL() string { return s.srv.URL }

func (s *openAPIStub) StubOrder(t *testing.T, meal string, status int, orderID string) {
	t.Helper()
	s.register(t, meal, status, orderID, true)
}

// StubUncheckedOrder registers a stubbed response without failing t.Cleanup on contract errors,
// allowing negative contract-enforcement tests to inspect ContractErrors directly.
func (s *openAPIStub) StubUncheckedOrder(t *testing.T, meal string, status int, orderID string) {
	t.Helper()
	s.register(t, meal, status, orderID, false)
}

func (s *openAPIStub) register(t *testing.T, meal string, status int, orderID string, failOnCleanup bool) {
	t.Helper()
	payload := map[string]string{"error": http.StatusText(status)}
	if status == http.StatusOK {
		payload = map[string]string{"order_id": orderID}
	}
	raw, err := json.Marshal(payload)
	require.NoError(t, err)

	s.mu.Lock()
	s.routes[meal] = stubEntry{status: status, body: raw}
	s.mu.Unlock()

	t.Cleanup(func() {
		errs := s.ContractErrors(meal)
		s.clear(meal)
		if failOnCleanup {
			for _, contractErr := range errs {
				t.Errorf("OpenAPI contract violation for %q: %v", meal, contractErr)
			}
		}
	})
}

func (s *openAPIStub) RecordedCalls(t *testing.T, meal string) int {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.recorded[meal]
}

func (s *openAPIStub) ContractErrors(meal string) []error {
	s.errMu.Lock()
	defer s.errMu.Unlock()
	src := s.contractErrors[meal]
	out := make([]error, len(src))
	copy(out, src)
	return out
}

func (s *openAPIStub) serveHTTP(w http.ResponseWriter, r *http.Request) {
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, `{"error":"read body"}`, http.StatusBadRequest)
		return
	}
	r.Body = io.NopCloser(bytes.NewReader(bodyBytes))

	var parsed struct {
		Meal string `json:"meal"`
	}
	_ = json.Unmarshal(bodyBytes, &parsed)

	route, pathParams, err := s.router.FindRoute(r)
	if err != nil {
		s.addContractError(parsed.Meal, fmt.Errorf("route match %s %s: %w", r.Method, r.URL.Path, err))
		http.NotFound(w, r)
		return
	}

	reqInput := &openapi3filter.RequestValidationInput{
		Request:    r,
		PathParams: pathParams,
		Route:      route,
	}
	if err := openapi3filter.ValidateRequest(r.Context(), reqInput); err != nil {
		s.addContractError(parsed.Meal, fmt.Errorf("request contract violation: %w", err))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"request failed OpenAPI contract validation"}`))
		return
	}

	s.mu.Lock()
	s.recorded[parsed.Meal]++
	entry, found := s.routes[parsed.Meal]
	s.mu.Unlock()

	if !found {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"meal not stubbed"}`))
		return
	}

	respInput := &openapi3filter.ResponseValidationInput{
		RequestValidationInput: reqInput,
		Status:                 entry.status,
		Header:                 http.Header{"Content-Type": []string{"application/json"}},
		Body:                   io.NopCloser(bytes.NewReader(entry.body)),
	}
	if err := openapi3filter.ValidateResponse(r.Context(), respInput); err != nil {
		s.addContractError(parsed.Meal, fmt.Errorf("response contract violation (status %d): %w", entry.status, err))
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(entry.status)
	_, _ = w.Write(entry.body)
}

func (s *openAPIStub) clear(meal string) {
	s.mu.Lock()
	delete(s.routes, meal)
	delete(s.recorded, meal)
	s.mu.Unlock()

	s.errMu.Lock()
	delete(s.contractErrors, meal)
	s.errMu.Unlock()
}

func (s *openAPIStub) addContractError(meal string, err error) {
	s.errMu.Lock()
	defer s.errMu.Unlock()
	s.contractErrors[meal] = append(s.contractErrors[meal], err)
}

func findRepoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	require.True(t, ok, "resolve caller path")
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}
