# PostgreSQL Lifecycle & Parallel Test Isolation

**Contents**
- [Real PostgreSQL & Embedded Migrations](#real-postgresql--embedded-migrations)
- [Recommended E2E Isolation Strategies](#recommended-e2e-isolation-strategies)
- [Why Per-Test Transaction Rollback (BEGIN / ROLLBACK) Is Not Recommended for E2E](#why-per-test-transaction-rollback-begin--rollback-is-not-recommended-for-e2e)

---

## Real PostgreSQL & Embedded Migrations

[e2e/testpg/postgres.go](../e2e/testpg/postgres.go) boots `postgres:17-alpine` via `testcontainers-go` (with an optional `TEST_DATABASE_URL` override for fast host re-runs), and [internal/postgres/migrate.go](../internal/postgres/migrate.go) runs real `//go:embed` SQL migrations under `pg_advisory_lock`. Never use `sqlmock` or SQLite substitutes for Postgres E2E tests—they miss real constraint, `pgxpool`, and serialization behavior.

---

## Recommended E2E Isolation Strategies

| Strategy | How It Works | Trade-Offs |
| :--- | :--- | :--- |
| **Unique domain IDs on a shared DB** *(used in [suite.go](../e2e/suite/suite.go))* | Every `t.Parallel()` test generates unique `meal` and `order_id` values (`margherita-<uuid>`, `ord-<uuid>`) and never runs `TRUNCATE`. | Fastest; works unchanged across in-process, binary, and container SUTs; surfaces missing `WHERE` clauses and concurrency bugs. |
| **Per-test `CREATE DATABASE ... TEMPLATE`** *(`pgtestdb`, Ory, CockroachDB)* | Migrates a template DB once, then clones a fresh DB per test in ~10–30 ms. | Required when endpoints execute unscoped global queries (`GET /orders` returning all rows), but forces booting a separate SUT instance per test. |

---

## Why Per-Test Transaction Rollback (`BEGIN` / `ROLLBACK`) Is Not Recommended for E2E

Wrapping each test in an uncommitted PostgreSQL transaction (`BEGIN` before the test, `ROLLBACK` in `t.Cleanup`, e.g., via `DATA-DOG/go-txdb` or passing a `*pgx.Tx` down to the store) works for narrow repository tests, **not** for E2E suites:

1. **Forces test-only seams & breaks process/container boundaries:** Sharing one uncommitted transaction across `POST`, `GET`, and test setup requires injecting a test SQL driver or pinning `*pgx.Tx` in production wiring—impossible when the SUT runs as a compiled binary (`03`) or Docker container (`04`).
2. **Collapses pool & concurrency realism:** Pinning queries to one connection hides `pgxpool` exhaustion, cross-connection isolation (`READ COMMITTED` / `SERIALIZABLE`), and concurrent lock contention or deadlocks.
3. **Conflicts with production transactions:** PostgreSQL lacks true nested transactions, so production code that calls `BEGIN`/`COMMIT` (e.g., [migrate.go](../internal/postgres/migrate.go) or multi-statement writes) either fails or relies on savepoint-rewriting drivers with altered locking semantics.
4. **Hides commit-time failures:** `DEFERRABLE INITIALLY DEFERRED` constraints, serialization errors (`SQLSTATE 40001`), `LISTEN`/`NOTIFY`, and post-commit visibility only trigger on a real `COMMIT`.
5. **Where it *does* fit:** Restrict transaction rollback strictly to isolated repository-layer tests that never cross an HTTP/server boundary.
