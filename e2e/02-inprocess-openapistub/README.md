# 02 — In-Process Server + OpenAPI Contract-Validated Stub

**Pattern:** Same fast in-process server as `01-inprocess-gostub`, paired with an `httptest` stub wrapped in [`kin-openapi`](https://github.com/getkin/kin-openapi) validation against [api/restaurant-openapi.yaml](../../api/restaurant-openapi.yaml).

- **What it adds over `01`:** Every outbound request from our API (`POST /restaurant/v1/orders` JSON schema) and every stubbed JSON response (`order_id` required, `minLength: 1`) is validated against the OpenAPI spec on every test call — catching both client drift and stub drift.
- **Note:** `TestOpenAPIStubCatchesContractViolation` runs with zero Docker dependencies even under `go test -short`.

## Run

```bash
go test -v -count=1 ./e2e/02-inprocess-openapistub
# or fast contract self-check only (no Docker):
go test -short -race -v ./e2e/02-inprocess-openapistub
# or via Makefile:
make test-e2e-02
```
