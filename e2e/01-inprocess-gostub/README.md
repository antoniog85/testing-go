# 01 — In-Process Server + Programmable Go Stub (`httptest`)

**Pattern:** Start the real production composition root ([`server.Start`](../../internal/server/server.go)) inside the `go test` process on `127.0.0.1:0`, backed by real PostgreSQL and a programmable Go `httptest.NewServer` restaurant stub.

- **What it exercises:** HTTP routing, JSON codecs, domain invariants, downstream HTTP calls, SQL migrations, and PostgreSQL persistence over real TCP sockets.
- **What it skips:** `cmd/api/main.go` OS signal handling (`SIGTERM`), env-exit behavior, and Docker packaging.
- **When to use it:** Default inner-loop E2E suite — fastest execution, full Go `-race` support, and direct IDE breakpoint debugging.

## Run

```bash
go test -v -count=1 ./e2e/01-inprocess-gostub
# or with the race detector:
go test -race -count=1 ./e2e/01-inprocess-gostub
# or via Makefile:
make test-e2e-01
```

See [What "In-Process Server" Means](../../docs/sut-boundaries.md#what-in-process-server-means) for a detailed breakdown of how this works under the hood and its trade-offs vs. compiled binaries and containers.
