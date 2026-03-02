# Contributing to evalkit

Thank you for your interest in contributing!

## Development Setup

```bash
git clone https://github.com/devaloi/evalkit.git
cd evalkit
go build ./...
go test ./...
```

### Prerequisites

- Go 1.22+

## Running Tests

```bash
make test         # Run all tests (no real LLM calls — uses mock scorer)
make lint         # Run golangci-lint
make all          # Format, vet, lint, test, build
```

## Project Structure

```
internal/
  eval/           # Core evaluation engine
  scorer/         # Scoring strategies (exact, contains, regex, semantic)
  runner/         # Parallel test suite runner
  report/         # JSON + markdown report generation
suites/           # Example YAML evaluation suites
```

## Adding a New Scorer

1. Implement `Scorer` interface in `internal/scorer/`
2. Register it in `scorer.FromConfig()`
3. Write tests in `internal/scorer/`
4. Document it in README scorer reference

## Pull Request Guidelines

- One feature or fix per PR
- Run `make all` before submitting
- Add tests for new scorers or runners

## Reporting Issues

Open a GitHub issue with Go version, YAML suite snippet, and expected vs actual evaluation results.
