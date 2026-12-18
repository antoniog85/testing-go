# 05 — In-Process Server + OpenAPI Stub + Gherkin (`godog`)

**Pattern:** Same in-process `server.Start`, `kin-openapi` contract-validated stub, and Testcontainers PostgreSQL stack as [`02-inprocess-openapistub`](../02-inprocess-openapistub/README.md), replacing the plain Go HTTP test suite ([`e2e/suite/suite.go`](../suite/suite.go)) with declarative Gherkin specs ([`features/orders.feature`](features/orders.feature)) executed via [`github.com/cucumber/godog`](https://github.com/cucumber/godog).

- **What it isolates vs. `02`:** Exact 1:1 parity across the 4 scenarios (`PlacesOrderAndPersistsOrderID`, `RejectsEmptyMealWithoutCallingRestaurant`, `ReturnsNotFoundForUnknownOrder`, `ReturnsBadGatewayWhenRestaurantFails`) on the same SUT, stub, and database. [`inprocess_test.go`](inprocess_test.go) and [`openapistub_test.go`](openapistub_test.go) are identical to `02-inprocess-openapistub` (save for `package` and calling `runGodogSuite` instead of `suite.Run`), so a `diff` shows strictly the Gherkin delta in [`features/orders.feature`](features/orders.feature) and [`steps_test.go`](steps_test.go).
- **How parallel isolation works:** Each scenario's `Before` hook generates a fresh `runID` so human-readable `.feature` meal names (`"margherita"`, `"diavola"`) map transparently to unique per-scenario IDs (`margherita-<runID>`, `ord-<runID>`), keeping `.feature` prose free of UUIDs while remaining safe under `Concurrency: 4` and `-race`.
- **Deep dive:** See [Gherkin & BDD E2E Testing in Go](../../docs/gherkin-and-bdd.md) for trade-offs, OSS precedents, and a team decision matrix.

## Run

```bash
go test -v -count=1 ./e2e/05-inprocess-openapistub-godog
# with race detector:
go test -race -v -count=1 ./e2e/05-inprocess-openapistub-godog
# filter a single Gherkin scenario via subtest name:
go test -v -count=1 ./e2e/05-inprocess-openapistub-godog -run TestInProcessOpenAPIStubGodog/Places_an_order
# or via Makefile:
make test-e2e-05
```
