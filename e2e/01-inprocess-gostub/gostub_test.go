package inprocessgostub_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

type stubEntry struct {
	status int
	body   []byte
}

type goStub struct {
	srv      *httptest.Server
	mu       sync.Mutex
	routes   map[string]stubEntry
	recorded map[string]int
}

func newGoStub(t *testing.T) *goStub {
	t.Helper()
	stub := &goStub{
		routes:   make(map[string]stubEntry),
		recorded: make(map[string]int),
	}
	stub.srv = httptest.NewServer(http.HandlerFunc(stub.serveHTTP))
	t.Cleanup(stub.srv.Close)
	return stub
}

func (s *goStub) URL() string { return s.srv.URL }

func (s *goStub) StubOrder(t *testing.T, meal string, status int, orderID string) {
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
		s.mu.Lock()
		delete(s.routes, meal)
		delete(s.recorded, meal)
		s.mu.Unlock()
	})
}

func (s *goStub) RecordedCalls(t *testing.T, meal string) int {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.recorded[meal]
}

func (s *goStub) serveHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || r.URL.Path != "/restaurant/v1/orders" {
		http.NotFound(w, r)
		return
	}

	var req struct {
		Meal string `json:"meal"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	s.recorded[req.Meal]++
	entry, ok := s.routes[req.Meal]
	s.mu.Unlock()

	if !ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"meal not stubbed"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(entry.status)
	_, _ = w.Write(entry.body)
}
