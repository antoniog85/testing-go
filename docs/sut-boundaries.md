# SUT Process Boundaries

**Contents**
- [What "In-Process Server" Means](#what-in-process-server-means)
- [Comparing the Three Boundaries](#comparing-the-three-boundaries)
- [Binary Coverage with GOCOVERDIR](#binary-coverage-with-gocoverdir)
- [Avoiding Test-Only Production Seams](#avoiding-test-only-production-seams)

---

## What "In-Process Server" Means

An **in-process server** runs the API server inside the **same OS process (PID)** as `go test`—as goroutines inside the test binary—rather than spawning a child OS process or Docker container:

```text
In-Process (01 & 02)                      Out-of-Process Binary (03) / Container (04)
┌───────────────────────────────────┐     ┌─────────────────┐     ┌──────────────────┐
│ Single OS Process (go test)       │     │ Process 1       │     │ Process 2 (or    │
│                                   │     │ (go test)       │     │ Docker container)│
│  Test goroutines ──TCP──▶ API     │     │  http.Client ───┼─TCP─┼─▶ orders-api     │
│  (http.Client)        (goroutine) │     └─────────────────┘     └──────────────────┘
│                           │       │
│                     TCP   │  TCP  │
└───────────────────────┼───┼───────┘
                        ▼   ▼
                  Postgres  Stub
```

1. **Still a real network server (not `httptest.NewRecorder`):** Unlike unit tests calling `ServeHTTP` in memory, [`server.Start`](../internal/server/server.go#L29-L83) opens a real `pgxpool` connection, runs SQL migrations, binds a loopback TCP socket (`127.0.0.1:0`), and serves HTTP via `http.Server.Serve(ln)`. Tests hit `http://127.0.0.1:<port>` over real TCP.
2. **Zero test-only production code:** [`cmd/api/main.go`](../cmd/api/main.go#L18-L49) and [`startInProcessServer`](../e2e/01-inprocess-gostub/inprocess_test.go#L30-L61) call the exact same `server.LoadConfig`, `server.Start`, and `srv.Shutdown` functions.
3. **Shared-runtime pitfall:** Because test and server share one Go runtime, never mutate process-wide globals (`os.Setenv`, `http.DefaultServeMux`, `slog.SetDefault`) in parallel tests.

---

## Comparing the Three Boundaries

| Dimension | In-Process (`01`, `02`) | Compiled Binary (`03`) | Container (`04`) |
| :--- | :--- | :--- | :--- |
| **Speed** | Fastest (ms startup once Postgres is up) | Medium (`go build -cover` + subprocess spawn) | Slowest (`docker build` + container boot) |
| **Race detector (`-race`)** | Native across test & server goroutines | Requires building binary with `-race` | Rarely enabled in release images |
| **Code coverage** | Standard `go test -coverpkg=./...` | `go build -cover` + `GOCOVERDIR` + `covdata` | Impractical without extracting `GOCOVERDIR` |
| **Debugging & logs** | Direct IDE breakpoints + per-test `slog` buffer | Separate PID (`dlv` attach or stdout logs) | Container logs only |
| **Exercises `main()` & `SIGTERM`** | No | **Yes** | **Yes** |
| **Exercises `Dockerfile` & runtime OS** | No | No | **Yes** (distroless, certs, non-root) |

---

## Binary Coverage with GOCOVERDIR

Since Go 1.20, compiling the production binary with `go build -cover` and running it with `GOCOVERDIR=<dir>` produces statement coverage for black-box E2E tests without any test-only hooks. Counters flush only on clean exit (`main()` returning after `SIGTERM`/`SIGINT`, never `SIGKILL`), so coverage collection also verifies graceful shutdown—demonstrated in `TestBinaryLifecycle/FlushesCoverageCountersOnSIGTERM` ([binary_test.go](../e2e/03-binary-gostub/binary_test.go)).

---

## Avoiding Test-Only Production Seams

- **Ephemeral ports:** `LISTEN_ADDR=127.0.0.1:0` binds a free OS port; [`server.Start`](../internal/server/server.go#L81) logs `"server started"` with `"addr"`, which `03-binary-gostub` parses from stdout instead of reading a test-only port file.
- **Readiness:** Harnesses poll the real `GET /readyz` endpoint (backed by `pool.Ping`) rather than sleeping or calling an `onReady` callback.
- **Keep-alive cleanup:** Test clients register `t.Cleanup(client.CloseIdleConnections)` ([suite.go](../e2e/suite/suite.go#L22)) so parallel `http.Transport` dials never leave idle 0-byte `StateNew` sockets blocking `http.Server.Shutdown`.
