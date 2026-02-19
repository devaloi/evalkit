# A07: evalkit — LLM Evaluation Framework in Go

**Catalog ID:** A07 | **Size:** M | **Language:** Go
**Repo name:** `evalkit`
**One-liner:** A framework for running evaluation suites against LLM outputs — YAML-defined test cases, pluggable scoring strategies, parallel execution, comparison mode, and JSON + markdown reporting.

---

## Why This Stands Out

- **YAML-defined eval suites** — test cases, expected outputs, scoring strategy, and metadata all declared in YAML — no Go code needed to write evals
- **Multiple scoring strategies** — exact match, contains, regex, JSON schema validation, Levenshtein distance, semantic similarity (via embeddings), and custom scorer functions
- **Provider-agnostic** — works with any LLM via a `Provider` interface; ship with OpenAI adapter, trivially extend to Anthropic, local models, or mock providers
- **Parallel execution** — configurable concurrency with `errgroup`, progress reporting, timeout per-case
- **Comparison mode** — run the same suite across multiple providers/models, produce side-by-side comparison report
- **Rich reporting** — results output as structured JSON (machine-readable) + markdown report (human-readable) with pass/fail, scores, latency, and aggregates
- **CLI-driven** — `evalkit run suite.yaml`, `evalkit compare suite.yaml`, `evalkit validate suite.yaml` — usable in CI/CD pipelines

---

## Architecture

```
evalkit/
├── cmd/
│   └── evalkit/
│       └── main.go              # CLI: run, compare, validate
├── internal/
│   ├── config/
│   │   └── config.go            # API keys, default concurrency, timeout
│   ├── suite/
│   │   ├── suite.go             # Suite + TestCase structs, YAML parsing
│   │   ├── suite_test.go
│   │   └── validator.go         # Validate suite YAML structure
│   ├── provider/
│   │   ├── provider.go          # Provider interface: Complete(prompt) (string, error)
│   │   ├── openai.go            # OpenAI adapter (net/http, no SDK)
│   │   ├── openai_test.go
│   │   └── mock.go              # Mock provider for tests (returns canned responses)
│   ├── scorer/
│   │   ├── scorer.go            # Scorer interface: Score(expected, actual) (float64, error)
│   │   ├── exact.go             # Exact string match → 1.0 or 0.0
│   │   ├── contains.go          # Substring match → 1.0 or 0.0
│   │   ├── regex.go             # Regex match → 1.0 or 0.0
│   │   ├── levenshtein.go       # Normalized edit distance → 0.0–1.0
│   │   ├── json_schema.go       # Validates actual output against JSON schema → 1.0 or 0.0
│   │   ├── similarity.go        # Cosine similarity via embedding provider
│   │   ├── registry.go          # Scorer registry: lookup by name string
│   │   └── scorer_test.go       # Tests for all scorers
│   ├── runner/
│   │   ├── runner.go            # Execute suite: iterate cases, call provider, score
│   │   ├── runner_test.go
│   │   ├── parallel.go          # Parallel runner with errgroup + semaphore
│   │   └── parallel_test.go
│   ├── compare/
│   │   ├── compare.go           # Run suite across multiple providers, collect side-by-side
│   │   └── compare_test.go
│   └── report/
│       ├── report.go            # Result structs: SuiteResult, CaseResult, score, latency
│       ├── json.go              # Output results as JSON
│       ├── markdown.go          # Output results as markdown table
│       └── report_test.go
├── suites/
│   ├── classification.yaml      # Example: text classification eval
│   ├── extraction.yaml          # Example: entity extraction eval
│   └── summarization.yaml       # Example: summarization quality eval
├── go.mod
├── go.sum
├── Makefile
├── .env.example
├── .gitignore
├── .golangci.yml
├── LICENSE
└── README.md
```

---

## Suite Definition (YAML)

```yaml
name: classification-eval
description: Evaluate text classification accuracy
provider: openai
model: gpt-4
scorer: exact
timeout_per_case: 30s
cases:
  - name: positive-review
    prompt: |
      Classify the following review as positive, negative, or neutral.
      Review: "This product is amazing, I love it!"
      Classification:
    expected: "positive"

  - name: negative-review
    prompt: |
      Classify the following review as positive, negative, or neutral.
      Review: "Terrible quality, broke after one day."
      Classification:
    expected: "negative"

  - name: json-output
    prompt: |
      Extract entities from: "John works at Google in NYC"
      Return JSON: {"name": "", "company": "", "city": ""}
    expected_schema:
      type: object
      required: [name, company, city]
    scorer: json_schema
```

---

## Scorer Interface

```go
type Scorer interface {
    Name() string
    Score(expected, actual string) (float64, error)
}
```

| Scorer | Score Range | Description |
|--------|-------------|-------------|
| `exact` | 0.0 or 1.0 | Exact string match (trimmed, case-insensitive) |
| `contains` | 0.0 or 1.0 | Expected is substring of actual |
| `regex` | 0.0 or 1.0 | Expected is regex pattern, matches actual |
| `levenshtein` | 0.0–1.0 | 1 - (edit_distance / max_length) |
| `json_schema` | 0.0 or 1.0 | Actual output validates against expected JSON schema |
| `similarity` | 0.0–1.0 | Cosine similarity of embedding vectors |

---

## Provider Interface

```go
type Provider interface {
    Name() string
    Complete(ctx context.Context, prompt string, model string) (string, error)
}
```

---

## Tech Stack

| Component | Choice |
|-----------|--------|
| Language | Go 1.26 |
| YAML | `gopkg.in/yaml.v3` |
| CLI | `cobra` + `pflag` |
| HTTP (OpenAI) | `net/http` (stdlib, no SDK) |
| Concurrency | `errgroup` + semaphore channel |
| JSON Schema | `santhosh-tekuri/jsonschema/v6` |
| Levenshtein | `agnivade/levenshtein` |
| Testing | stdlib + mock provider |
| Linting | golangci-lint |

---

## Phased Build Plan

### Phase 1: Foundation

**1.1 — Project setup**
- `go mod init github.com/devaloi/evalkit`
- Directory structure, Makefile, `.gitignore`, `.golangci.yml`

**1.2 — Suite parsing**
- Suite struct: Name, Description, Provider, Model, Scorer, TimeoutPerCase, Cases
- TestCase struct: Name, Prompt, Expected, ExpectedSchema, Scorer (override)
- Parse from YAML file
- Tests: valid suite, missing required fields, per-case scorer override

**1.3 — Suite validator**
- Validate: suite has name, at least one case, each case has prompt, scorer name is recognized
- Return structured errors listing all validation failures
- Tests: valid suite → pass, missing cases → error, unknown scorer → error

### Phase 2: Providers + Scorers

**2.1 — Provider interface + mock**
- Provider interface: `Complete(ctx, prompt, model) (string, error)`
- Mock provider: accepts map of prompt → response for deterministic tests
- Tests: mock returns canned response, unknown prompt → error

**2.2 — OpenAI adapter**
- HTTP POST to `https://api.openai.com/v1/chat/completions`
- Accept API key from config/env
- Parse response, extract assistant message content
- Tests with httptest mock server: success response, error response, timeout

**2.3 — Scorers**
- Implement all 6 scorers in the table above
- Scorer registry: map name string → Scorer instance, lookup function
- Tests for each: exact (match/no-match), contains (present/absent), regex (match/no-match), levenshtein (identical → 1.0, completely different → ~0.0), json_schema (valid/invalid), similarity (high/low)

### Phase 3: Runner + Comparison

**3.1 — Sequential runner**
- Iterate cases, call provider, score result, collect CaseResult (score, latency, pass/fail, actual output)
- SuiteResult: suite metadata, list of CaseResults, aggregate score (mean), pass count, fail count, total latency
- Tests with mock provider: all pass, some fail, provider error handled

**3.2 — Parallel runner**
- Configurable concurrency (default 5)
- `errgroup` with semaphore channel for bounded parallelism
- Per-case timeout via `context.WithTimeout`
- Progress callback (optional) for CLI progress reporting
- Tests: verify concurrency limit respected, timeout cancels slow cases

**3.3 — Comparison mode**
- Accept list of provider+model pairs
- Run same suite against each
- Collect ComparisonResult: map of provider → SuiteResult
- Tests: 2 mock providers, compare results side-by-side

### Phase 4: Reporting + CLI + Polish

**4.1 — JSON reporter**
- Marshal SuiteResult / ComparisonResult to indented JSON
- Write to file or stdout
- Tests: output is valid JSON, contains expected fields

**4.2 — Markdown reporter**
- Generate markdown table: case name, expected, actual, score, latency, pass/fail
- Summary row: total cases, pass rate, mean score, total latency
- Comparison mode: multi-column table with provider names as headers
- Tests: output contains expected headers and rows

**4.3 — CLI commands**
- `evalkit run <suite.yaml> --provider openai --model gpt-4 --concurrency 5 --output results.json --format json|markdown`
- `evalkit compare <suite.yaml> --providers openai:gpt-4,openai:gpt-3.5-turbo --output comparison.md`
- `evalkit validate <suite.yaml>` — validate suite without running
- Rich terminal output with pass/fail indicators

**4.4 — Example suites**
- `classification.yaml` — sentiment classification with exact scorer
- `extraction.yaml` — entity extraction with json_schema scorer
- `summarization.yaml` — summarization quality with contains + levenshtein scorers

**4.5 — README**
- Badges, install, quick start
- Suite YAML format reference
- Scorer reference table
- CLI usage examples
- Adding custom providers
- Comparison mode walkthrough

---

## Commit Plan

1. `chore: scaffold project with directory structure`
2. `feat: add suite YAML parsing and validation`
3. `feat: add provider interface and mock provider`
4. `feat: add OpenAI provider adapter`
5. `feat: add exact, contains, and regex scorers`
6. `feat: add levenshtein and json_schema scorers`
7. `feat: add similarity scorer with embedding support`
8. `feat: add scorer registry with name lookup`
9. `feat: add sequential suite runner with result collection`
10. `feat: add parallel runner with configurable concurrency`
11. `feat: add comparison mode for multi-provider evaluation`
12. `feat: add JSON and markdown report generators`
13. `feat: add CLI with run, compare, and validate commands`
14. `feat: add example evaluation suites`
15. `docs: add README with suite format reference and CLI usage`
