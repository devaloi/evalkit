# Build evalkit — LLM Evaluation Framework in Go

You are building a **portfolio project** for a Senior AI Engineer's public GitHub. It must be impressive, clean, and production-grade. Read these docs before writing any code:

1. **`A07-go-eval-framework.md`** — Complete project spec: architecture, YAML suite format, scorer interface, provider interface, runner design, comparison mode, reporting, phased build plan, commit plan. This is your primary blueprint. Follow it phase by phase.
2. **`github-portfolio.md`** — Portfolio goals and Definition of Done (Level 1 + Level 2). Understand the quality bar.
3. **`github-portfolio-checklist.md`** — Pre-publish checklist. Every item must pass before you're done.

---

## Instructions

### Read first, build second
Read all three docs completely before writing a single line of code. Understand the YAML suite format, the Scorer interface (6 strategies), the Provider interface (OpenAI adapter + mock), the parallel runner with errgroup, comparison mode, and the dual reporting formats (JSON + markdown).

### Follow the phases in order
The project spec has 4 phases. Do them in order:
1. **Foundation** — project setup, suite YAML parsing, suite validation
2. **Providers + Scorers** — Provider interface with mock and OpenAI adapters, all 6 scorers (exact, contains, regex, levenshtein, json_schema, similarity), scorer registry
3. **Runner + Comparison** — sequential runner, parallel runner with bounded concurrency and per-case timeout, comparison mode across multiple provider/model pairs
4. **Reporting + CLI + Polish** — JSON and markdown report generators, CLI commands (run, compare, validate), example suites, README

### Commit frequently
Follow the commit plan in the spec. Use **conventional commits**. Each commit should be a logical unit.

### Quality non-negotiables
- **YAML-defined suites.** Test cases live in YAML files, not Go code. The suite format must support per-case scorer overrides, expected output, expected JSON schema, and timeout configuration.
- **All 6 scorers implemented.** exact, contains, regex, levenshtein, json_schema, and similarity. Each must implement the `Scorer` interface and be independently testable. The scorer registry maps name strings to implementations.
- **Provider interface.** `Complete(ctx, prompt, model) (string, error)` — clean interface, no vendor lock-in. OpenAI adapter uses `net/http` directly (no SDK). Mock provider for deterministic tests.
- **Parallel execution.** Use `errgroup` with a semaphore channel for bounded parallelism. Each test case gets `context.WithTimeout`. Concurrency is configurable via CLI flag. Progress reporting via callback.
- **Comparison mode.** Run the same suite against N provider+model pairs. Produce side-by-side results. This is the killer feature for model selection.
- **Dual report format.** JSON for programmatic consumption (CI pipelines, dashboards). Markdown for human review (GitHub PR comments, READMEs). Both must be well-structured.
- **Mock provider for all runner tests.** The test suite must not make real API calls. Use the mock provider with canned responses. Use `httptest` for OpenAI adapter tests.
- **Lint clean.** `golangci-lint run` and `go vet` must pass.

### What NOT to do
- Don't make real LLM API calls in tests. Use the mock provider and httptest server exclusively.
- Don't embed test cases in Go code. Suites are YAML files — the framework reads them at runtime.
- Don't use an OpenAI SDK. The adapter uses `net/http` directly to show HTTP client mastery.
- Don't skip the comparison mode. It's the most impressive feature for a portfolio piece.
- Don't leave `// TODO` or `// FIXME` comments anywhere.
- Don't hardcode API keys. Use environment variables loaded via config.

---

## GitHub Username

The GitHub username is **devaloi**. For Go module paths, use `github.com/devaloi/evalkit`. All internal imports must use this module path.

## Start

Read the three docs. Then begin Phase 1 from `A07-go-eval-framework.md`.
