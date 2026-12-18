# Documentation Index

Navigation index for setup guides, architectural trade-offs, and reference benchmarks.

## Table of Contents

| Category | Document | Purpose |
| :--- | :--- | :--- |
| **Tutorial & How-To** | [Root README](../README.md) | 0-to-1 prerequisites, `make` commands, local Postgres reuse, and `GOCOVERDIR` coverage |
| **How-To (Recipes)** | [01-inprocess-gostub](../e2e/01-inprocess-gostub/README.md), [02-inprocess-openapistub](../e2e/02-inprocess-openapistub/README.md), [03-binary-gostub](../e2e/03-binary-gostub/README.md), [04-container-wiremock](../e2e/04-container-wiremock/README.md), [05-inprocess-openapistub-godog](../e2e/05-inprocess-openapistub-godog/README.md) | Self-contained runnable E2E implementations and trade-offs per recipe |
| **Explanation** | [SUT Process Boundaries](sut-boundaries.md) | How in-process, compiled binary (`GOCOVERDIR`), and containerized servers compare |
| **Explanation** | [Downstream Service Stubbing](downstream-stubbing.md) | Real TCP wire fidelity across `GoStub`, `OpenAPIStub`, and `WireMock` |
| **Explanation** | [PostgreSQL Lifecycle & Isolation](postgres-isolation.md) | Real migrations, parallel isolation (`unique IDs` vs `TEMPLATE`), and why `BEGIN`/`ROLLBACK` fails for E2E |
| **Explanation** | [Gherkin & BDD E2E Testing in Go](gherkin-and-bdd.md) | Go authoring paradigms (`testing`, `ginkgo`, `godog`), `02` vs. `05` comparison, and team decision matrix |
| **Reference** | [Benchmarks & OSS Standards](benchmarks-and-oss.md) | Bug-class matrix, Go OSS precedents, suite gating, and measured local timings/coverage |

---

## Recommended Production Strategy

For real Go services, running *every* test inside Docker + WireMock is rarely optimal: slower feedback discourages edge-case coverage, extra containers add CI flakes, and `-race` is usually disabled in container builds. Use a layered pyramid instead:

1. **Main E2E suite (~95% of scenarios): In-process `server.Start` (`-race`) + `OpenAPIStub` + real PostgreSQL** ([02-inprocess-openapistub](../e2e/02-inprocess-openapistub)) — gives full TCP wire fidelity, native `-race`/`-coverpkg`, and IDE breakpoints without per-test `os/exec` overhead.
2. **Binary lifecycle check (2–3 tests): Compiled binary** ([03-binary-gostub](../e2e/03-binary-gostub)) — proves `main()`, bad-config non-zero exits, and `SIGTERM` graceful shutdown. *(Only run the full ~95% suite against `go build -race -cover` + `GOCOVERDIR` instead of in-process if `cmd/` has heavy CLI/reload logic or legacy package globals prevent parallel in-process servers.)*
3. **Packaging gate (1–2 CI smoke tests): Containerized SUT + `WireMock`** ([04-container-wiremock](../e2e/04-container-wiremock)) — catches `Dockerfile`, distroless runtime/CA cert, and entrypoint regressions without paying container overhead on every scenario.

**Two high-leverage extensions for production:**
- **Source the OpenAPI spec from the real downstream service** (CI artifact or published schema repo) instead of hand-maintaining [api/restaurant-openapi.yaml](../api/restaurant-openapi.yaml).
- **Add targeted read-only SQL assertions strictly for DB-only invariants** (such as verifying unexposed downstream fields were not stored or checking row counts/indexes), while keeping most tests pure black-box HTTP.

---

## Which Recipe to Open

| Recipe | Best For |
| :--- | :--- |
| **[01-inprocess-gostub](../e2e/01-inprocess-gostub)** | Fastest daily dev loop, `-race`, IDE debugging |
| **[02-inprocess-openapistub](../e2e/02-inprocess-openapistub)** | Preventing downstream client & fixture contract drift |
| **[03-binary-gostub](../e2e/03-binary-gostub)** | CI E2E gate, `SIGTERM` shutdown, and `GOCOVERDIR` coverage |
| **[04-container-wiremock](../e2e/04-container-wiremock)** | `Dockerfile` & multi-container network parity |
| **[05-inprocess-openapistub-godog](../e2e/05-inprocess-openapistub-godog)** | Declarative Gherkin `.feature` specs via `cucumber/godog` |
