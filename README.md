# Go End-to-End Testing Strategies Lab

This repository compares **4 curated, self-contained Go E2E testing approaches** side-by-side against one minimal Food Ordering API (`POST /v1/orders` sends a `meal` to a downstream restaurant service, stores `(order_id, meal)` in PostgreSQL, and serves `GET /v1/orders/{orderID}`) with **zero test-only production code**:

1. **[01-inprocess-gostub](e2e/01-inprocess-gostub/README.md)** — In-process `server.Start` on `127.0.0.1:0` + programmable `httptest.NewServer`
2. **[02-inprocess-openapistub](e2e/02-inprocess-openapistub/README.md)** — In-process `server.Start` + `kin-openapi` contract-validated stub
3. **[03-binary-gostub](e2e/03-binary-gostub/README.md)** — Out-of-process compiled binary (`go build -cover` + `GOCOVERDIR` + `SIGTERM`) + `httptest.NewServer`
4. **[04-container-wiremock](e2e/04-container-wiremock/README.md)** — Containerized API (`Dockerfile`) + WireMock + PostgreSQL on a shared Docker network

```mermaid
flowchart LR
    Tests["Black-Box E2E Suite (e2e/suite)"] -->|"POST / GET JSON"| API["Food Ordering API (cmd/api)"]
    API -->|"POST /restaurant/v1/orders"| Stub["Restaurant Stub (GoStub / OpenAPIStub / WireMock)"]
    API -->|"pgxpool + SQL migrations"| PG[("PostgreSQL 17 (Testcontainers)")]
```

**Design trade-offs and non-goals:**
- **Self-contained recipes, shared contract:** Each numbered folder owns its full SUT launcher, stub implementation, and approach-specific tests, while sharing only the 4-scenario black-box HTTP suite ([e2e/suite/suite.go](e2e/suite/suite.go)) and Postgres helper ([e2e/testpg/postgres.go](e2e/testpg/postgres.go)).
- **Pure black-box verification:** Tests verify Postgres persistence strictly through `POST /v1/orders` and `GET /v1/orders/{orderID}` (zero SQL queries in `e2e/`).
- **Zero test-only seams:** No `testing.Testing()`, fake clocks, SQL driver mocks, or test flags exist in `cmd/` or `internal/`.

---

## Getting Started

### Prerequisites

- **Go 1.26+**
- **Docker** (Rancher Desktop or Docker Desktop running) for PostgreSQL, WireMock, and the containerized SUT recipe. On macOS with Rancher Desktop or Colima, export `TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE=/var/run/docker.sock` so Testcontainers' Ryuk reaper mounts the VM socket path.

### Setup & Run

1. Run static checks and fast non-Docker tests (compiles all 4 recipe packages and runs OpenAPI contract validation checks):

```bash
make vet
make test-short
```

2. Run all 4 E2E recipe packages (starts PostgreSQL, WireMock, and builds the API container via Testcontainers):

```bash
make test-e2e
```

### Verify It Works

`make test-short` exits `0` with `TestOpenAPIStubCatchesContractViolation` passing and Docker-backed tests skipped. `make test-e2e` exits `0` after running all 4 recipe suites (`TestInProcessGoStub`, `TestInProcessOpenAPIStub`, `TestBinaryE2E`, `TestBinaryLifecycle`, `TestContainerWireMock`) plus `TestOpenAPIStubCatchesContractViolation`.

---

## Day-2 Recipes

### Run a Single Approach Folder

```bash
make test-e2e-01   # 01-inprocess-gostub
make test-e2e-02   # 02-inprocess-openapistub
make test-e2e-03   # 03-binary-gostub
make test-e2e-04   # 04-container-wiremock
```

### Run the Race Detector on In-Process Suites

```bash
make test-e2e-race
```

### Collect E2E Binary Coverage (`GOCOVERDIR`)

```bash
make test-e2e-cover
```

Compiles `./cmd/api` with `go build -cover`, sends `SIGTERM` on cleanup so counters flush cleanly, and prints package and per-function statement coverage via `go tool covdata` and `go tool cover`.

### Reuse a Local PostgreSQL Instance for Host Recipes (`01`–`03`)

```bash
TEST_DATABASE_URL="postgres://postgres:postgres@127.0.0.1:5432/orders?sslmode=disable" make test-e2e-01
```

*(Recipe `04-container-wiremock` always starts a networked Postgres container so the API container can reach `postgres:5432`.)*

---

## Reference

- Documentation index & recommended strategy: [docs/README.md](docs/README.md)
- Industry standards & measured benchmarks: [docs/benchmarks-and-oss.md](docs/benchmarks-and-oss.md)
- Shared black-box HTTP suite & stub contract: [e2e/suite/suite.go](e2e/suite/suite.go), [e2e/suite/stub.go](e2e/suite/stub.go)
- PostgreSQL test helper: [e2e/testpg/postgres.go](e2e/testpg/postgres.go)
- Downstream OpenAPI 3.0 contract: [api/restaurant-openapi.yaml](api/restaurant-openapi.yaml)
- Runtime environment configuration: [internal/server/config.go](internal/server/config.go)
- Build & test targets: [Makefile](Makefile)
- Production container image: [Dockerfile](Dockerfile)
