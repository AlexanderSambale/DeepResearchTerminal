# ADR-001: Tavily Results Writer

## Context

Tavily search responses contain multiple results. Each result needs to be written as a markdown file with score, url, date, and content.

## Decision

- Create `results` package with `writer.go` and `writer_test.go`
- `WriteResults(response, outputDir) ([]string, error)` writes one file per result
- `SanitizeTitle(title) string` removes filename-invalid characters
- Frontmatter contains score, url, date; body contains title (h1) and content
- `raw_content` is ignored per ADR specification

## Consequences

- **+** Pure composition: `sanitize` → `buildMarkdown` → `writeFile`
- **+** Fail-fast: nil response, mkdir errors, write errors all return errors
- **-** No concurrency: single-threaded file writes (sufficient for research results)

## Tests

- Gherkin-style TDD: 15 tests covering sanitization, file creation, frontmatter, content, raw_content ignore, directory creation, nil/empty handling

## Status

Accepted. Implemented in `results/writer.go` and `results/writer_test.go`.
