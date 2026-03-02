# evalkit

[![CI](https://github.com/devaloi/evalkit/actions/workflows/ci.yml/badge.svg)](https://github.com/devaloi/evalkit/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/Go-1.25-blue.svg)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

A framework for running evaluation suites against LLM outputs — YAML-defined test cases, pluggable scoring strategies, parallel execution, comparison mode, and JSON + markdown reporting.

## Features

- **YAML-defined eval suites** — test cases, expected outputs, scoring strategy, and metadata all declared in YAML
- **Multiple scoring strategies** — exact match, contains, regex, JSON schema validation, Levenshtein distance, semantic similarity
- **Provider-agnostic** — works with any LLM via a `Provider` interface; ships with OpenAI adapter
- **Parallel execution** — configurable concurrency with errgroup, progress reporting, timeout per-case
- **Comparison mode** — run the same suite across multiple providers/models, produce side-by-side comparison
- **Rich reporting** — JSON (machine-readable) + markdown (human-readable) with pass/fail, scores, latency, and aggregates
- **CLI-driven** — usable in CI/CD pipelines

## Install

```bash
go install github.com/devaloi/evalkit/cmd/evalkit@latest
```

Or build from source:

```bash
git clone https://github.com/devaloi/evalkit.git
cd evalkit
make build
```

## Quick Start

1. Create a suite file:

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
```

2. Set your API key:

```bash
export OPENAI_API_KEY=sk-...
```

3. Run the suite:

```bash
evalkit run suite.yaml --format json
evalkit run suite.yaml --format markdown --output results.md
evalkit run suite.yaml --concurrency 5
```

## Suite YAML Format

```yaml
name: suite-name              # Required: unique suite identifier
description: Suite description # Optional
provider: openai               # Provider name
model: gpt-4                   # Model to use
scorer: exact                  # Default scorer for all cases
timeout_per_case: 30s          # Optional: per-case timeout
cases:
  - name: case-name            # Case identifier
    prompt: "Your prompt"      # Required: the prompt to send
    expected: "Expected output" # Expected output for scoring
    expected_schema:            # For json_schema scorer
      type: object
      required: [name]
    scorer: contains           # Optional: override suite-level scorer
```

## Scorer Reference

| Scorer | Score Range | Description |
|--------|-------------|-------------|
| `exact` | 0.0 or 1.0 | Exact string match (trimmed, case-insensitive) |
| `contains` | 0.0 or 1.0 | Expected is substring of actual |
| `regex` | 0.0 or 1.0 | Expected is regex pattern, matches actual |
| `levenshtein` | 0.0–1.0 | 1 - (edit_distance / max_length) |
| `json_schema` | 0.0 or 1.0 | Actual output validates against expected JSON schema |
| `similarity` | 0.0–1.0 | Cosine similarity of embedding vectors |

A score of ≥ 0.5 is considered a **pass**.

## CLI Usage

### Run a suite

```bash
evalkit run <suite.yaml> [flags]

Flags:
  --provider      Provider name (default: from suite)
  --model         Model name (default: from suite)
  --concurrency   Concurrency level (default: 1)
  --output        Output file path (default: stdout)
  --format        Output format: json or markdown (default: json)
```

### Compare across providers

```bash
evalkit compare <suite.yaml> --providers openai:gpt-4,openai:gpt-3.5-turbo

Flags:
  --providers     Comma-separated provider:model pairs (required)
  --concurrency   Concurrency level (default: 1)
  --output        Output file path (default: stdout)
  --format        Output format: json or markdown (default: json)
```

### Validate a suite

```bash
evalkit validate <suite.yaml>
```

## Adding Custom Providers

Implement the `Provider` interface:

```go
type Provider interface {
    Name() string
    Complete(ctx context.Context, prompt string, model string) (string, error)
}
```

Example:

```go
type MyProvider struct{}

func (m *MyProvider) Name() string { return "my-provider" }

func (m *MyProvider) Complete(ctx context.Context, prompt, model string) (string, error) {
    // Call your LLM API here
    return response, nil
}
```

## Comparison Mode

Run the same suite across multiple providers to compare performance:

```bash
evalkit compare suites/classification.yaml \
  --providers openai:gpt-4,openai:gpt-3.5-turbo \
  --format markdown \
  --output comparison.md
```

This produces a side-by-side table showing scores, pass/fail status, and latency for each provider.

## Project Structure

```
evalkit/
├── cmd/evalkit/          # CLI entry point
├── internal/
│   ├── config/           # Configuration (API keys, defaults)
│   ├── suite/            # Suite + TestCase structs, YAML parsing, validation
│   ├── provider/         # Provider interface, OpenAI adapter, mock provider
│   ├── scorer/           # All scorers + registry
│   ├── runner/           # Sequential and parallel runners
│   ├── compare/          # Multi-provider comparison
│   └── report/           # JSON and markdown reporters
└── suites/               # Example evaluation suites
```

## Development

```bash
make build      # Build the binary
make test       # Run tests with race detector
make lint       # Run golangci-lint
make clean      # Clean build artifacts
```

## License

[MIT](LICENSE)

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). PRs welcome — run `make all` before submitting.
