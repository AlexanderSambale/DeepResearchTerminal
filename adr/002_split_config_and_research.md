# ADR-002: Split Config and Research

## Context

The original configuration contains both LLM/search-engine settings and research-specific settings. These have different concerns and lifecycles — configuration should persist across research sessions, while research parameters change per invocation.

## Decision

- Split the original config into a dedicated **configuration file** and **research file**.
- Configuration file path: `$HOME/.config/DeepResearchTerminal/configuration.toml`, or `$DEEP_RESEARCH_CONFIG` env var if set or with flag `--config <path>`.
- Configuration file keeps only: `llm` and `search_engine` sections.
- Research file holds the `[research]` section: topic, max iterations, concurrent researchers, results directory, etc.
- CLI gains a `--research-config <path>` option to specify the research file location.
- If no research path is given and no research section is found: **prompt the user interactively**, one variable at a time, starting with `topic` then `directory`.

## Consequences

- Separation of concerns: config persists, research is ephemeral.
- Config path is deterministic via env var or flag — predictable in CI/repeatable runs.
- Fail-fast: missing research file triggers interactive prompt instead of silent defaults.
- Slightly more setup friction: user must create or find the config file before first run.

## Tests

- Given: config file path resolved from env var or flag → When: load configuration → Then: returns correct llm and search_engine sections.
- Given: no config file exists → When: load configuration → Then: returns error prompting user to create config.
- Given: CLI invoked without `--research-config` → When: no research section found → Then: prompts user for topic first, then directory.
- Given: `--research-config` provided → When: research file loads → Then: all research variables use values from file (no prompts).

## Status

Accepted. Implemented in `config/config.go` and `config/config_test.go`.
