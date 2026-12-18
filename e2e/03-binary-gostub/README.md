# 03 — Compiled Instrumented Binary (`GOCOVERDIR`) + Programmable Go Stub

**Pattern:** Compile [`cmd/api`](../../cmd/api/main.go) via `go build -cover`, launch it as a real OS subprocess via `os/exec` with `LISTEN_ADDR=127.0.0.1:0` and `GOCOVERDIR`, discover its bound port from production JSON logs, and stop it with `SIGTERM` so coverage counters flush cleanly.

- **What it exercises:** Everything in `01`, **plus** `main()`, env var validation, exit codes, `SIGTERM` graceful shutdown, and real process isolation with zero test-only production seams.
- **When to use it:** CI E2E gate when you want true OS-process fidelity and binary-level E2E statement coverage (`go tool covdata`).

## Run

```bash
go test -v -count=1 ./e2e/03-binary-gostub
# or collect E2E binary coverage:
make test-e2e-cover
```
