# Benchmarks & Open-Source Go Standards

**Contents**
- [Bug-Class Detection Matrix](#bug-class-detection-matrix)
- [Open-Source Go Precedents](#open-source-go-precedents)
- [Suite Gating: testing.Short() vs. //go:build e2e](#suite-gating-testingshort-vs-gobuild-e2e)
- [Measured Local Benchmarks](#measured-local-benchmarks)

---

## Bug-Class Detection Matrix

| Bug Class | `inprocess -race` | `binary -race -cover` | `container` | `GoStub` / `WireMock` | `OpenAPIStub` |
| :--- | :---: | :---: | :---: | :---: | :---: |
| Routing, JSON codecs, SQL queries & constraints | Yes | Yes | Yes | Yes | Yes |
| Concurrency & data races (`t.Parallel()` + `-race`) | **Yes** | **Yes** | Rarely (usually built without `-race`) | — | — |
| `main()`, env parsing, startup order, `SIGTERM` shutdown | No | **Yes** | Yes | — | — |
| `Dockerfile`, distroless runtime, CA certs, non-root perms | No | No | **Yes** | — | — |
| Outbound client drifting from downstream API spec | — | — | — | No (manual only) | **Yes** |
| Test fixtures drifting from downstream schema | — | — | — | No | **Yes** |

---

## Open-Source Go Precedents

| Pattern | Notable Go OSS Projects |
| :--- | :--- |
| **In-process composition root (`Start` / `run`)** | Mat Ryer / Grafana HTTP services, Tailscale control-plane harnesses, Caddy (`caddytest`) |
| **Compiled binary + `GOCOVERDIR` + `covdata`** | HashiCorp Vault/Consul acceptance tests, Kubernetes e2e, Go toolchain |
| **Containerized SUT + real DB via `testcontainers-go`** | Ory (Kratos, Hydra, Keto) |
| **Template DB cloning (`CREATE DATABASE ... TEMPLATE`)** | `pgtestdb`, Ory, CockroachDB |
| **Go `httptest` / `httprr` downstream stubs** | Go stdlib, Prometheus, Grafana, Tailscale |
| **OpenAPI contract validation** | `kin-openapi` / `oapi-codegen` validation harnesses |
| **Gherkin / Go-native BDD authoring** | `cucumber/godog` (`hyperledger/aries-framework-go`), `onsi/ginkgo` (`kubernetes/kubernetes`, `cert-manager`) — see [Gherkin & BDD E2E Testing in Go](gherkin-and-bdd.md) |

---

## Suite Gating: `testing.Short()` vs. `//go:build e2e`

- **`testing.Short()` (used here, Go stdlib / Tailscale style):** `go test ./...` compiles **all** E2E code on every change so recipes never bitrot during refactors, while `go test -short ./...` skips Docker-heavy tests immediately.
- **`//go:build e2e` (Kubernetes / Grafana / HashiCorp style):** Keeps `go test ./...` fast without `-short`, at the risk of E2E packages failing to compile later if CI skips `-tags=e2e`.

---

## Measured Local Benchmarks

Measured on **macOS arm64 + Rancher Desktop `29.9.2`** with warm images (`TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE=/var/run/docker.sock`):

| Package | Tests Run | Package Time |
| :--- | :--- | :--- |
| `e2e/01-inprocess-gostub` | `TestInProcessGoStub` (4 scenarios) | `1.697s` (`1.36s` test body) |
| `e2e/02-inprocess-openapistub` | `TestInProcessOpenAPIStub` (4 scenarios) + `TestOpenAPIStubCatchesContractViolation` (2 subtests) | `2.053s` (`1.14s` + `0.00s`) |
| `e2e/03-binary-gostub` | `TestBinaryE2E` (4 scenarios) + `TestBinaryLifecycle` (2 subtests) | `4.547s` (`2.11s` + `1.90s`) |
| `e2e/04-container-wiremock` | `TestContainerWireMock` (4 scenarios) | `5.178s` (`4.00s` test body) |
| `e2e/05-inprocess-openapistub-godog` | `TestInProcessOpenAPIStubGodog` (4 Gherkin scenarios / 14 steps) + `TestOpenAPIStubCatchesContractViolation` (2 subtests) | `1.622s` (`1.25s` test body; `3.030s` with `-race`) |

**`GOCOVERDIR` Binary E2E Coverage (`make test-e2e-cover`, running `TestBinaryE2E` alone):** `76.2%` total (`cmd/api` `71.4%`, `internal/httpapi` `82.7%`, `internal/orders` `80.8%`, `internal/postgres` `72.7%`, `internal/restaurant` `78.3%`, `internal/server` `72.0%`).

```bash
make test-e2e
make test-e2e-cover
```
