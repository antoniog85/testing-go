# Gherkin & BDD E2E Testing in Go

**Contents**
- [Common E2E Authoring Approaches in Go (Industry & OSS Standards)](#common-e2e-authoring-approaches-in-go-industry--oss-standards)
- [Declarative vs. Imperative Gherkin](#declarative-vs-imperative-gherkin)
- [Side-by-Side Comparison in This Lab (`02` vs. `05`)](#side-by-side-comparison-in-this-lab-02-vs-05)
- [Value vs. Downsides of Gherkin in Go](#value-vs-downsides-of-gherkin-in-go)
- [Decision Matrix by Go Team Archetype](#decision-matrix-by-go-team-archetype)

---

## Common E2E Authoring Approaches in Go (Industry & OSS Standards)

Across the Go ecosystem, teams write black-box E2E tests using one of three authoring paradigms:

| Approach | Typical Stack | Go OSS Precedents | Core Trade-Off |
| :--- | :--- | :--- | :--- |
| **Plain `testing` + `testify`/`go-cmp` + domain helpers** *(recipes `01`–`04`)* | `testing.T`, `t.Run`, `t.Parallel()`, `t.Cleanup()`, `testify` | Go stdlib, Grafana, Prometheus, Tailscale, HashiCorp Vault/Consul, Ory, CockroachDB | **Dominant Go default.** Zero DSL overhead, full `gopls` refactoring, direct stack traces; readability depends on helper discipline. |
| **Go-native BDD (`onsi/ginkgo` + `gomega`)** | `Describe`/`Context`/`It`, `BeforeEach`/`DeferCleanup`, `Eventually` | `kubernetes/kubernetes` (`test/e2e`), `cert-manager`, `kubebuilder`/`controller-runtime`, Cilium, Istio | **Kubernetes/operator standard.** Strong async polling (`Eventually`) and sharded parallel specs; custom DSL closures obscure control flow and variable scoping. |
| **Gherkin / Cucumber (`cucumber/godog`)** *(recipe `05`)* | `.feature` files (`Given`/`When`/`Then`) + Go regex step bindings | `hyperledger/aries-framework-go` (`test/bdd`), `cucumber/godog/_examples`, OpenShift/Kubernetes operator acceptance suites | **Niche in Go OSS.** Produces business-readable specs and Cucumber reports, at the cost of regex step glue and runtime-only step binding. |

> **Plain-Go Given/When/Then pattern:** Many Go teams get ~80% of BDD's readability without regex glue by naming domain helpers (`givenRestaurantAcceptsOrder`, `whenCustomerOrders`, `thenOrderIsConfirmed`) inside standard `t.Run` subtests—keeping compile-time type safety and `gopls` jump-to-definition.

---

## Declarative vs. Imperative Gherkin

When teams adopt Gherkin for HTTP APIs, `.feature` files split into two starkly different styles:

| Declarative Domain Language *(used in [`orders.feature`](../e2e/05-inprocess-openapistub-godog/features/orders.feature))* | Imperative HTTP DSL *(common anti-pattern)* |
| :--- | :--- |
| ```gherkin<br>@HappyPath<br>Scenario: Places an order and persists the confirmed order ID<br>  Given the restaurant accepts orders for "margherita"<br>  When a customer orders "margherita"<br>  Then the order is confirmed for "margherita"<br>  And retrieving that order returns the same confirmed order<br>  And the restaurant received 1 order request for "margherita"<br>``` | ```gherkin<br>Scenario: Places an order and persists the confirmed order ID<br>  Given stub "POST /restaurant/v1/orders" returns 200 '{"order_id":"ord-1"}'<br>  When I send POST "/v1/orders" with body '{"meal":"margherita"}'<br>  Then the response status code should be 201<br>  And JSON path "$.order_id" should equal "ord-1"<br>  When I send GET "/v1/orders/ord-1"<br>  Then the response status code should be 200<br>``` |

**Why imperative HTTP Gherkin is widely treated as an anti-pattern in Go:**
1. **Worst of both worlds:** You still pay the full `godog` regex-glue and `context.Context` state-bag tax, yet non-engineers cannot read raw JSON paths and HTTP status codes any better than Go code.
2. **Brittle to contract refactors:** Renaming a route (`/v1/orders` -> `/v2/orders`) or JSON field forces edits across every `.feature` file instead of one helper function in Go.
3. **Parallel-collision hazard:** Hardcoded IDs like `"ord-1"` in `.feature` payloads break under `Concurrency > 1` against a shared PostgreSQL instance unless step glue parses and rewrites JSON bodies dynamically.

---

## Side-by-Side Comparison in This Lab (`02` vs. `05`)

Recipes [`02-inprocess-openapistub`](../e2e/02-inprocess-openapistub/README.md) and [`05-inprocess-openapistub-godog`](../e2e/05-inprocess-openapistub-godog/README.md) run the **exact same 4 scenarios** against the **exact same in-process `server.Start`, `OpenAPIStub`, and Testcontainers PostgreSQL**—isolating only the test-authoring layer:

| Dimension | Plain Go (`02-inprocess-openapistub`) | Gherkin / `godog` (`05-inprocess-openapistub-godog`) |
| :--- | :--- | :--- |
| **Authoring code (4 scenarios)** | **104 lines** total in [suite.go](../e2e/suite/suite.go) | **329 lines** total (**28 lines** in [orders.feature](../e2e/05-inprocess-openapistub-godog/features/orders.feature) + **301 lines** in [steps_test.go](../e2e/05-inprocess-openapistub-godog/steps_test.go)) |
| **Compile-time safety & IDE nav** | Full Go type checking; `gopls` jump-to-definition, rename, and unused-helper checks | Regex strings bound at runtime; renaming a step breaks at test execution (caught by `Strict: true`), not compile time |
| **Parallelism & state isolation** | Local Go variables inside `t.Run` + `t.Parallel()` ([suite.go#L25-L42](../e2e/suite/suite.go#L25-L42)) | `Before` hook allocates a `runID` into `context.Context` (`orderScenario`) and transparently scopes `"margherita"` -> `"margherita-<runID>"` for `Concurrency: 4` |
| **Failure diagnostics** | Direct `testify` diff + exact Go file and line number | Step error reported on subtest alongside `pretty` Gherkin trace; OpenAPI contract violations surface via `t.Cleanup` on the parent test just like `02` |
| **Measured local runtime** | `2.234s` package (`1.18s` test body) in `make test-e2e`; `2.791s` under `-race` | `1.622s` standalone (`1.25s` test body, `8.6ms` Godog steps); `3.030s` under `-race` |

*(Notice that even excluding `inprocess_test.go` and `openapistub_test.go`—which are identical to `02` except for calling `runGodogSuite`—moving 4 scenarios into declarative Gherkin more than **tripled** the authoring surface, from 104 lines to 329 lines, to hide HTTP mechanics and per-scenario UUIDs behind natural language. On larger suites where steps are heavily reused across dozens of scenarios, that fixed glue ratio amortizes somewhat, though step-parameter proliferation remains.)*

---

## Value vs. Downsides of Gherkin in Go

### Where Gherkin Brings Genuine Value
- **True Three-Amigos collaboration:** Product managers, QA engineers, or compliance reviewers actively read, critique, or co-author `.feature` PRs before/during implementation.
- **Multi-actor stateful workflows:** Protocols or business sagas with distinct participants and state transitions (such as DIDComm exchanges in `hyperledger/aries-framework-go`) read more clearly as `Given`/`When`/`Then` narratives than nested HTTP assertions.
- **Living acceptance documentation & tag reporting:** Regulated domains needing audit-friendly specs (`@HappyPath`, `@UnhappyPath`) and Cucumber JSON/HTML test reports decoupled from Go source files.

### Downsides (The "Gherkin Tax" in Go)
- **Two-layer maintenance:** Every domain behavior change requires updating both `.feature` prose and Go regex step definitions in `steps_test.go`.
- **Runtime-only binding & weak `gopls` refactoring:** Typos in step text, mismatched regex capture groups, or ambiguous matches only surface when `godog` runs—and IDEs cannot rename or find references across `.feature` -> Go seamlessly.
- **Hidden mutable scenario bag (`context.Context`):** Steps communicate implicitly via a mutable struct in `context.Context` (`lastStatus`, `createdOrder`, `lastMeal`) rather than explicit Go function parameters and return values, making step ordering dependencies subtle.
- **Parallel ID-scoping indirection:** Keeping `.feature` files readable ("margherita") while running concurrently against real PostgreSQL requires transparent `runID` scoping in step glue ([`scopeMeal`](../e2e/05-inprocess-openapistub-godog/steps_test.go#L105-L112)).
- **Awkward fit for technical checks:** Assertions like `stub.RecordedCalls`, HTTP header/cache behavior, `OpenAPIStub` contract self-tests, `-race` stress tests, and `SIGTERM` binary lifecycle checks ([`03-binary-gostub`](../e2e/03-binary-gostub/README.md)) feel unnatural in business prose and still belong in plain Go tests.
- **The phantom stakeholder trap:** The most common failure mode in industry is an engineer-only team paying the full two-layer glue tax for `.feature` files that nobody outside engineering ever reads.

---

## Decision Matrix by Go Team Archetype

| Go Team / System Archetype | Recommended Approach | Rationale |
| :--- | :--- | :--- |
| **Engineer-only Go backend team** *(default)* | **Plain `testing` + `testify` + domain helpers** (`02` + `03`/`04` gates) | Zero glue tax, compile-time safety, native `t.Parallel()`/`-race`, and fast refactoring. Use well-named `t.Run` subtests and domain helpers for readability. |
| **QA / PM-collaborative product team** | **`godog` only if non-Go stakeholders review `.feature` PRs**; otherwise plain `testing` | Gherkin only pays off when `.feature` files are genuinely shared artifacts. If QA writes Go or only reads Jira/PR descriptions, plain Go wins. |
| **Regulated / high-domain-complexity / multi-actor protocols** | **Hybrid: `godog` for core acceptance specs + plain Go for edge cases & infra** | Keep high-level compliance/protocol journeys in declarative `.feature` specs; keep validation matrices, OpenAPI checks, `SIGTERM`, and container smoke tests in plain Go. |
| **Kubernetes / operator infrastructure suites** | **`onsi/ginkgo` + `gomega`** (when matching `controller-runtime` conventions) | Aligns with upstream K8s E2E tooling and async cluster reconciliation (`Eventually`), without regex step indirection. |
