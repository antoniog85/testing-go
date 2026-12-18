# 04 — Containerized API (`Dockerfile`) + Containerized WireMock

**Pattern:** Build the production [`Dockerfile`](../../Dockerfile) and run the Food Ordering API, PostgreSQL (`postgres:17-alpine`), and `wiremock/wiremock` on one isolated Testcontainers bridge network, configuring WireMock via its HTTP Admin API.

- **What it exercises:** Everything in `03`, **plus** the multi-stage `Dockerfile` build, `distroless` runtime image, and real container-to-container DNS/TCP networking (`postgres:5432`, `wiremock:8080`).
- **Trade-offs:** Slowest startup loop and requires a running Docker daemon; no host-port tunnelling required because WireMock sits on the same Docker network.
- **When to use it:** Pre-release / CI parity checks validating image packaging and multi-container networking.

## Run

```bash
go test -v -count=1 ./e2e/04-container-wiremock
# or via Makefile:
make test-e2e-04
```
