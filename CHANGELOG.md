# Changelog

All notable changes to evalkit are documented here.

## [0.2.0] - 2026-02-20

### Added
- Semantic similarity scorer using cosine distance
- Comparison mode: diff two eval runs side-by-side
- GitHub Actions CI pipeline

### Changed
- Markdown report now includes pass/fail summary table per suite
- Parallel runner uses configurable concurrency limit

## [0.1.0] - 2026-02-18

### Added
- Core evaluation engine: YAML-defined test cases → LLM → score
- Scoring strategies: `exact`, `contains`, `regex`, `semantic`
- Parallel suite runner with goroutine pool
- JSON and markdown report output
- CLI: `evalkit run`, `evalkit compare`, `evalkit report`
- Example suites in `suites/`
- MIT License
