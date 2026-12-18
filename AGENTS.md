# Repository Agent Instructions

Shared standards for all projects in this repository. Project-specific `AGENTS.md` files supplement these defaults and take precedence where they define local conventions.

## Architectural and Design Guidelines

### Package Naming & Domain-Driven Design (DDD)

- **Use Domain-Driven Design (DDD) principles to name packages**:
  - Name packages after concepts in the business domain and the **Ubiquitous Language** (e.g., `transactions`, `accounts`, `spending`).
  - **Do NOT use generic or technical package names** such as `domain`, `models`, `entities`, `types`, `common`, or `util`.
  - Packages must represent domain concepts, subdomains, or bounded contexts rather than technical categories.
  - Keep infrastructure adapters (e.g. `truelayer`, `sheets`, `secrets`) strictly decoupled from core domain concepts; domain packages and core services must never depend on third-party provider packages.

## Testing

### 1. Necessity & Coverage

- **Search existing tests first.** Treat every test as a maintenance liability until it proves unique, observable domain value.
- **Avoid redundant or non-behavioural tests:**
  - Duplicates already proven at the same or outer boundary (e.g. unit tests for wiring already covered by an HTTP integration test).
  - Extra inputs in the same equivalence partition that hit no new branch, boundary, or invariant.
  - Tautologies and glue checks (asserting mock setup, trivial getters/setters, pure DTO copies, language/framework built-ins).
  - Combinatorial integration repeats beyond 1 happy + 1 unhappy wiring check when a unit-test matrix covers the permutations.
- **Make implicit coverage explicit carefully:** When an existing test exercises a behaviour without asserting it, add an in-place assertion only if the driving inputs are already visible in that test (never assert on hidden builder defaults). Otherwise, add a focused subtest, table row, or scenario in that suite.
- **Protect committed tests:** Do not add duplicates; ask before deleting or consolidating pre-existing committed tests.

### 2. Test Boundary & Test Doubles

- **Default to black-box integration tests** from an external client (`http.Client`, gRPC client, or queue consumer) hitting the full wired server. If a project does not yet have a real-DB or integration test harness, ask before introducing container/DB test infrastructure for a small change.
- **Use real stateful infrastructure** (databases, and caches/brokers where practical); never use `sqlmock` or mock internal `app`, `domain`, or repository interfaces.
- **Stub downstream services at the bottom-most layer:** Prefer an HTTP/network stub server (e.g. `httptest.NewServer`, WireMock) so real outbound clients, headers, URLs, and codecs are exercised; fall back to a lowest transport/client double only if network stubbing is impractical.
- **Reserve isolated, mock-free unit tests** strictly for:
  1. High-combination matrices,
  2. Math, financial formulas, parsing, or pure data manipulation, or
  3. Defensive guards unreachable via external entry points.
  If a unit test requires mocking collaborator interfaces, write it as a black-box integration test instead.

### 3. Setup, Structure & Assertions

- **Expose only load-bearing literals:** Show only values the assertion depends on (e.g. `withCountry("FRA")`); hide incidental IDs, dates, amounts, and valid downstream payloads inside defaulting builders/helpers.
- **Use domain language and single-source relations:** Name helpers and fixtures after domain state (`establishedShop` vs. `newerShop`, `withRecentReportingPeriod(clock)`) rather than mechanical verbs (`insertRow`), positional labels (`shopA`), or magic-literal excuse comments.
- **Keep tests parallel-safe and order-sensitive:** Isolate parallel tests with unique root IDs (never `TRUNCATE` shared tables) and vary seeded series deterministically (`base + i*step`) so reversals or flat-value bugs surface.
- **Structure cleanly:**
  - Separate happy and unhappy test tables/paths (avoid `if tc.wantErr != nil` branching) and keep only varied fields in table structs.
  - Keep shared setup / `Background` unmodified across every case; remove it if any case overrides it.
  - Keep single assertions inline rather than wrapping them in one-line helper functions.
  - For Gherkin (`.feature`) files: use plain 1–3 sentence feature summaries (no `As a / I want`), tag `@HappyPath` / `@UnhappyPath`, and prefer inline prose with units over 1-row, 1–2 column tables.
- **Assert unconditionally:** Never hide assertions inside `if` guards or unguarded `for` loops—assert collection preconditions (`require.NotEmpty`, `require.Len`) first. Keep live-safe relationship invariants separate from hermetic exact-value regressions (prefix intentional bug pins with `(Bug)`), report `delta = actual - expected` on exact numeric failures rather than loosening tolerances, and run the full affected test suite after changes.

## READMEs

Structure every project `README.md` as a **Diátaxis front door**:

1. **Explanation (The Why & System Context) — inline at top:**
   - State the concrete domain problem the project solves, why it exists as a separate unit, upstream callers/triggers, downstream dependencies, and key trade-offs or non-goals. Do not merely restate the tech stack.
   - If the business or architectural *Why* cannot be verified from code, ADRs, or git history, ask targeted questions rather than inventing generic filler.
   - Include a C4-style Mermaid `flowchart LR` system context diagram whenever the project crosses service, queue, or database boundaries (quote labels with parentheses/brackets, e.g. `id["Service (gRPC)"]`). Omit it for standalone libraries or CLIs with no external I/O.
2. **Tutorial (0-to-First-Success Path) — inline, linear & verified:**
   - Provide one copy-pasteable onboarding sequence verified against real project manifests (`Makefile`, `package.json`, `go.mod`, `docker-compose.yml`, `.env.example`):
     1. **Prerequisites:** Only non-standard runtime versions, system binaries, VPN/auth, or secrets bootstrap.
     2. **Setup & Run:** Exact commands to install dependencies, seed/start local state, and run the project.
     3. **Verify It Works:** Exact `curl`, CLI invocation, or smoke test paired with expected output or status code.
   - Keep optional flags, alternative workflows, and debugging out of Getting Started.
3. **How-To (Day-2 Recipes) — inline only non-obvious workflows:**
   - Include concise recipes only for non-obvious recurring tasks (e.g. targeted tests, DB migrations, code/mock/proto generation).
4. **Reference (Env vars, APIs, CLI flags) — link to source of truth:**
   - Replace directory trees, full env-var tables, copy-pasted script lists, and raw JSON payloads with clickable links to `.env.example`, config structs, OpenAPI/proto specs, `Makefile`, or `docs/`.
   - Document inline only the few variables or flags whose defaults are surprising or dangerous.

- **Refactoring & hygiene:** Preserve genuine tribal knowledge (non-obvious flags, auth prerequisites, operational gotchas), verify every command, port, and relative link against the codebase, and omit open-source boilerplate (badges, license blurbs, code of conduct) unless already present.

## GitHub Actions

- **Pin third-party `uses:` to the latest release commit SHA** with the version tag as an inline comment (`uses: owner/action@<40-char-sha> # vX.Y.Z`) — never mutable tags or branches. Check the latest upstream release and resolve the commit SHA via `git ls-remote https://github.com/<owner>/<repo>.git refs/tags/<tag> refs/tags/<tag>^{}` (use the `^{}` SHA when present for annotated tags).
