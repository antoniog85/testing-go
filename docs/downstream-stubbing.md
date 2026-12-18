# Downstream Service Stubbing

**Contents**
- [Real TCP / HTTP Wire Fidelity](#real-tcp--http-wire-fidelity)
- [Comparing Stubbing Strategies](#comparing-stubbing-strategies)
- [When to Choose OpenAPIStub vs. WireMock](#when-to-choose-openapistub-vs-wiremock)

---

## Real TCP / HTTP Wire Fidelity

**Both `OpenAPIStub` and `WireMock` execute a real HTTP request over a real TCP socket.** `httptest.NewServer()`—used by [gostub_test.go](../e2e/01-inprocess-gostub/gostub_test.go) and [openapistub_test.go](../e2e/02-inprocess-openapistub/openapistub_test.go)—must not be confused with `httptest.NewRecorder()` (in-memory only). `NewServer()` binds a real loopback port (`127.0.0.1:<ephemeral>`) running `net/http.Server`, so [restaurant.Client](../internal/restaurant/client.go) opens a real TCP connection, serializes real HTTP bytes, enforces `http.Client.Timeout`, and parses a real HTTP response.

---

## Comparing Stubbing Strategies

| Dimension | `GoStub` (`01`, `03`) | `OpenAPIStub` (`02`) | `WireMock` (`04`) |
| :--- | :--- | :--- | :--- |
| **Real TCP / HTTP socket?** | **Yes** (`httptest.NewServer`) | **Yes** (`httptest.NewServer`) | **Yes** (Jetty container) |
| **Contract / schema validation** | None | **Built-in (`kin-openapi`)**: flags both client request drift and stub response drift against [restaurant-openapi.yaml](../api/restaurant-openapi.yaml) | None by default (serves any JSON registered via `/__admin/mappings`) |
| **Speed & reliability** | **Highest**: <1 ms start, zero container/JVM overhead | **Highest**: <1 ms start + deterministic cleanup | **Heavier**: extra container startup, JVM memory, HTTP admin round-trips |
| **Fault injection & assertions** | Full Go control (headers, delays, TCP resets) | Full Go control + automatic schema checks | Declarative JSON (`equalToJson`, delays, connection faults) |
| **Containerized SUT networking** | Needs `testcontainers.WithHostPortAccess` (`host.testcontainers.internal`) | Needs `testcontainers.WithHostPortAccess` | **Native**: sits on shared Docker bridge (`http://wiremock:8080`) |
| **Cross-language reuse** | Go-only | Go-only | **Language-agnostic** (Go, Node, Playwright, k6, QA) |

*(A fourth OSS option—record/replay proxies like `rsc.io/httprr` or `go-vcr`—captures real downstream traffic for deterministic replay, at the cost of periodic re-recording and secret scrubbing.)*

---

## When to Choose OpenAPIStub vs. WireMock

- **Choose `OpenAPIStub`** for Go-driven E2E suites (`inprocess` or compiled `binary`): identical wire-level HTTP realism to WireMock, faster and less flaky, and catches client and fixture drift automatically.
- **Choose `WireMock`** when the SUT runs inside Docker/Compose/Kubernetes alongside other containers or when non-Go tools/teams share the same standalone mock server.
