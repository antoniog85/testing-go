package inprocessopenapistubgodog_test

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/cucumber/godog"
	"github.com/google/uuid"
)

//go:embed features/*.feature
var featureFS embed.FS

func runGodogSuite(t *testing.T, baseURL string, stub *openAPIStub) {
	t.Helper()

	client := &http.Client{Timeout: 5 * time.Second}
	t.Cleanup(client.CloseIdleConnections)

	godogSuite := godog.TestSuite{
		Name: "orders",
		ScenarioInitializer: func(sc *godog.ScenarioContext) {
			registerSteps(sc, t, baseURL, stub, client)
		},
		Options: &godog.Options{
			Format:      "pretty",
			Paths:       []string{"features"},
			FS:          featureFS,
			TestingT:    t,
			Strict:      true,
			Concurrency: 4,
		},
	}

	if status := godogSuite.Run(); status != 0 {
		t.Fatalf("godog suite failed with status %d", status)
	}
}

type scenarioKey struct{}

// orderScenario holds isolated per-scenario state so concurrent Gherkin scenarios never share IDs or mutable state.
type orderScenario struct {
	t               *testing.T
	runID           string
	baseURL         string
	stub            *openAPIStub
	client          *http.Client
	scopedMeals     map[string]string
	expectedOrderID string
	lastMeal        string
	lastStatus      int
	lastBody        []byte
	createdOrder    map[string]any
}

func registerSteps(sc *godog.ScenarioContext, t *testing.T, baseURL string, stub *openAPIStub, client *http.Client) {
	sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		state := &orderScenario{
			t:           t,
			runID:       uuid.NewString()[:8],
			baseURL:     baseURL,
			stub:        stub,
			client:      client,
			scopedMeals: make(map[string]string),
		}
		return context.WithValue(ctx, scenarioKey{}, state), nil
	})

	sc.Given(`^the restaurant accepts orders for "([^"]*)"$`, restaurantAcceptsOrdersFor)
	sc.Given(`^the restaurant is unavailable for "([^"]*)"$`, restaurantUnavailableFor)

	sc.When(`^a customer orders "([^"]*)"$`, customerOrders)
	sc.When(`^a customer submits a blank meal order$`, customerSubmitsBlankMeal)
	sc.When(`^a customer retrieves an unknown order$`, customerRetrievesUnknownOrder)

	sc.Then(`^the order is confirmed for "([^"]*)"$`, orderConfirmedFor)
	sc.Then(`^retrieving that order returns the same confirmed order$`, retrievingOrderReturnsSameConfirmedOrder)
	sc.Then(`^the order is rejected as invalid$`, orderRejectedAsInvalid)
	sc.Then(`^the order is reported as not found$`, orderReportedAsNotFound)
	sc.Then(`^the order fails because the restaurant is unavailable$`, orderFailsRestaurantUnavailable)
	sc.Then(`^the restaurant received (\d+) order requests? for "([^"]*)"$`, restaurantReceivedOrdersForMeal)
	sc.Then(`^the restaurant received (\d+) order requests? for that meal$`, restaurantReceivedOrdersForLastMeal)
}

func scenarioFromContext(ctx context.Context) (*orderScenario, error) {
	state, ok := ctx.Value(scenarioKey{}).(*orderScenario)
	if !ok || state == nil {
		return nil, errors.New("missing scenario state in context")
	}
	return state, nil
}

// scopeMeal appends the per-scenario runID to human-readable feature meal names so parallel
// scenarios stay isolated in PostgreSQL and the shared OpenAPI stub without UUID noise in .feature files.
func (s *orderScenario) scopeMeal(rawMeal string) string {
	if scoped, ok := s.scopedMeals[rawMeal]; ok {
		return scoped
	}
	scoped := rawMeal + "-" + s.runID
	s.scopedMeals[rawMeal] = scoped
	return scoped
}

func (s *orderScenario) postOrder(ctx context.Context, meal string) error {
	payload, err := json.Marshal(map[string]string{"meal": meal})
	if err != nil {
		return fmt.Errorf("marshal order payload: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseURL+"/v1/orders", bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("build POST /v1/orders request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("execute POST /v1/orders: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read POST /v1/orders response: %w", err)
	}
	s.lastMeal = meal
	s.lastStatus = resp.StatusCode
	s.lastBody = body
	return nil
}

func (s *orderScenario) getOrder(ctx context.Context, orderID string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/v1/orders/%s", s.baseURL, orderID), nil)
	if err != nil {
		return fmt.Errorf("build GET /v1/orders/%s request: %w", orderID, err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("execute GET /v1/orders/%s: %w", orderID, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read GET /v1/orders/%s response: %w", orderID, err)
	}
	s.lastStatus = resp.StatusCode
	s.lastBody = body
	return nil
}

func restaurantAcceptsOrdersFor(ctx context.Context, rawMeal string) error {
	state, err := scenarioFromContext(ctx)
	if err != nil {
		return err
	}
	meal := state.scopeMeal(rawMeal)
	orderID := "ord-" + state.runID
	state.expectedOrderID = orderID
	state.stub.StubOrder(state.t, meal, http.StatusOK, orderID)
	return nil
}

func restaurantUnavailableFor(ctx context.Context, rawMeal string) error {
	state, err := scenarioFromContext(ctx)
	if err != nil {
		return err
	}
	meal := state.scopeMeal(rawMeal)
	state.stub.StubOrder(state.t, meal, http.StatusServiceUnavailable, "")
	return nil
}

func customerOrders(ctx context.Context, rawMeal string) error {
	state, err := scenarioFromContext(ctx)
	if err != nil {
		return err
	}
	return state.postOrder(ctx, state.scopeMeal(rawMeal))
}

func customerSubmitsBlankMeal(ctx context.Context) error {
	state, err := scenarioFromContext(ctx)
	if err != nil {
		return err
	}
	return state.postOrder(ctx, "   ")
}

func customerRetrievesUnknownOrder(ctx context.Context) error {
	state, err := scenarioFromContext(ctx)
	if err != nil {
		return err
	}
	return state.getOrder(ctx, "ord-missing-"+state.runID)
}

func orderConfirmedFor(ctx context.Context, rawMeal string) error {
	state, err := scenarioFromContext(ctx)
	if err != nil {
		return err
	}
	if state.lastStatus != http.StatusCreated {
		return fmt.Errorf("expected status %d, got %d (body: %s)", http.StatusCreated, state.lastStatus, string(state.lastBody))
	}
	var got map[string]any
	if err := json.Unmarshal(state.lastBody, &got); err != nil {
		return fmt.Errorf("decode create order JSON %q: %w", string(state.lastBody), err)
	}
	want := map[string]any{
		"order_id": state.expectedOrderID,
		"meal":     state.scopeMeal(rawMeal),
	}
	if !reflect.DeepEqual(got, want) {
		return fmt.Errorf("created order mismatch: got %v, want %v", got, want)
	}
	state.createdOrder = got
	return nil
}

func retrievingOrderReturnsSameConfirmedOrder(ctx context.Context) error {
	state, err := scenarioFromContext(ctx)
	if err != nil {
		return err
	}
	if state.expectedOrderID == "" || state.createdOrder == nil {
		return errors.New("no confirmed order recorded in scenario state")
	}
	if err := state.getOrder(ctx, state.expectedOrderID); err != nil {
		return err
	}
	if state.lastStatus != http.StatusOK {
		return fmt.Errorf("expected status %d, got %d (body: %s)", http.StatusOK, state.lastStatus, string(state.lastBody))
	}
	var got map[string]any
	if err := json.Unmarshal(state.lastBody, &got); err != nil {
		return fmt.Errorf("decode get order JSON %q: %w", string(state.lastBody), err)
	}
	if !reflect.DeepEqual(got, state.createdOrder) {
		return fmt.Errorf("fetched order mismatch: got %v, want %v", got, state.createdOrder)
	}
	return nil
}

func orderRejectedAsInvalid(ctx context.Context) error {
	return assertStatus(ctx, http.StatusBadRequest)
}

func orderReportedAsNotFound(ctx context.Context) error {
	return assertStatus(ctx, http.StatusNotFound)
}

func orderFailsRestaurantUnavailable(ctx context.Context) error {
	return assertStatus(ctx, http.StatusBadGateway)
}

func assertStatus(ctx context.Context, wantStatus int) error {
	state, err := scenarioFromContext(ctx)
	if err != nil {
		return err
	}
	if state.lastStatus != wantStatus {
		return fmt.Errorf("expected status %d, got %d (body: %s)", wantStatus, state.lastStatus, string(state.lastBody))
	}
	return nil
}

func restaurantReceivedOrdersForMeal(ctx context.Context, want int, rawMeal string) error {
	state, err := scenarioFromContext(ctx)
	if err != nil {
		return err
	}
	meal := state.scopeMeal(rawMeal)
	got := state.stub.RecordedCalls(state.t, meal)
	if got != want {
		return fmt.Errorf("expected %d restaurant call(s) for %q, got %d", want, meal, got)
	}
	return nil
}

func restaurantReceivedOrdersForLastMeal(ctx context.Context, want int) error {
	state, err := scenarioFromContext(ctx)
	if err != nil {
		return err
	}
	got := state.stub.RecordedCalls(state.t, state.lastMeal)
	if got != want {
		return fmt.Errorf("expected %d restaurant call(s) for %q, got %d", want, state.lastMeal, got)
	}
	return nil
}
