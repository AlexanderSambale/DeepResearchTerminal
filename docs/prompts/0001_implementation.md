# Implementation Plan 0001 — `--mock` mode

## Goal

Add a `--mock` flag that mocks API calls so the deep-research steps can be
observed via the artifacts they produce. Pipeline: `config → Tavily search →
artifacts`. Single iteration, sequential. No LLM step (deferred), no trace
logging — artifacts are the visibility mechanism.

## Settled decisions

| # | Decision | Value |
| --- | --- | --- |
| Q1 | Goal | `--mock` flag mocking config + API calls |
| Q2 | Source of truth | Code; README is the plan doc (untouched) |
| Q3 | LLM protocol (future) | OpenAI-compatible `/v1/chat/completions` |
| Q4 | Done criteria | `go build` + `go test ./...` green; tests for new code |
| Q5 | Flag granularity | Single `--mock` bool |
| Q6 | Fake mechanism | `Searcher` interface + in-memory fake, wired in `main.go` |
| Q7 | Mocked config | Config file required; only API-key checks relaxed |
| Q8/Q13 | Visibility | Artifacts only, no runtime trace |
| Q9 | Steps | Artifact-producing steps under `RESULTS_DIRECTORY/RESULT_DIRECTORY` |
| Q10 | Step list | config → search → write md (no LLM) |
| Q11 | Iterations | Single iteration, sequential; config values unused for looping |
| Q12 | Layout | Flat: `config.toml`, `search.json`, `<title>.md` |
| Q14 | Non-mock mode | Real pipeline (real Tavily call) |
| Q15 | Artifact names | `config.toml`, `search.json`, `<title>.md` |
| Q16 | Masking | Full mask `***` for both API keys |
| Q17 | Fake source | `example_data/request.json`; fail fast if missing |
| Q18 | Tests | Unit + e2e with `t.TempDir()` (auto-removed) |
| Q19 | Placement | New `pipeline/` package; interface at consumer side |

## Architecture (hexagonal)

```text
cmd/main.go ── wires ──> pipeline.Run
                          ├─ artifacts: config.toml, search.json  (pipeline)
                          ├─ results.WriteResults                 (existing, unchanged)
                          └─ Searcher port ◄── TavilyClient (real) | FakeSearcher (mock)
```

- `pipeline` owns step sequencing and artifact writing.
- `tools` stays a pure Tavily client; `results` stays a pure writer.
- No changes to `TavilyClient.Search` signature (already matches the port).

## Components

### 1. `config/config.go`

- Extract `validate(requireKeys bool)`; `Validate()` = `validate(true)`.
- New `ValidateMock()` = `validate(false)`: accepts empty/`<your-*>` API keys;
  all other checks (topic, iterations, directories) unchanged.

### 2. `pipeline/` (new package)

- `Searcher` interface:
  `Search(ctx context.Context, req *tools.TavilySearchRequest) (*tools.TavilySearchResponse, error)`
- `FakeSearcher`: loads `example_data/request.json`, returns it; error if
  file missing/unparseable (fail fast, wrapped).
- `Run(ctx, cfg *config.Config, outDir string, s Searcher) error` — steps:
  1. Write `config.toml` artifact (masked keys) into `outDir`.
  2. `s.Search(ctx, tools.DefaultSearchRequest(cfg.Research.Topic))`; write
     raw response as pretty-printed `search.json` into `outDir`.
  3. `results.WriteResults(resp, outDir)` for `<title>.md` files.
- `outDir = filepath.Join(cfg.Research.ResultsDirectory, cfg.Research.ResultDirectory)`.
- Masking helper: both keys → `"***"` (no partial leak).

### 3. `cmd/main.go`

- New flag `--mock` (bool, default false); add to help text.
- Mock path: `cfg.ValidateMock()` + `FakeSearcher`.
- Real path: `cfg.Validate()` + `tools.NewTavilyClient(cfg.SearchEngine.TavilyAPIKey)`.
- Real-mode failures fail fast with wrapped errors (no silent fallback).

## Acceptance criteria (Gherkin)

```gherkin
Scenario: mock run produces all artifacts
  Given a valid configuration.toml with placeholder API keys
  When the binary runs with --mock
  Then outDir contains config.toml, search.json, and <title>.md files
  And config.toml shows API_KEY = "***"

Scenario: mock run rejects incomplete config
  Given a config missing TOPIC
  When the binary runs with --mock
  Then it exits with a validation error (non-key checks still enforced)

Scenario: mock run fails fast without fixture
  Given example_data/request.json is absent
  When the binary runs with --mock
  Then it exits with a clear error mentioning the missing fixture
```

## Tests

- `config`: `ValidateMock` accepts placeholders, rejects empty topic/dirs/iterations.
- `pipeline/artifacts`: config masking output; `search.json` parses and equals fixture.
- `pipeline/fake`: returns fixture; missing-file error.
- `pipeline` e2e: `Run` with fake + `t.TempDir()` outDir; assert all three
  artifact kinds exist and have expected shape; dir removed by test framework.
- Existing tests stay green.

## Out of scope

LLM client/step, iteration/concurrency loops, README changes, env-var
switches, runtime trace output, CLI-level process tests.
