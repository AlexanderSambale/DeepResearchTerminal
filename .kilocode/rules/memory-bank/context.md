# Context

*Current work focus*: CLI application with configuration parsing is complete. Ready to implement research workflow tools.

*Recent changes*:
- Created Go module with go.mod (version 1.25.5)
- Implemented configuration parser in config/config.go with structs matching TOML format
- Created CLI entry point in cmd/main.go with Viper v1.21.0 for command-line flag parsing
- Updated CLI flags following Viper v2 best practices:
  - Added comprehensive flag support for all configuration options
  - Implemented flag override mechanism (flags override config file values)
  - Added help flag (-h, --help) with detailed usage information
  - Set default values for common configuration options
  - Used Viper instance instead of global singleton (best practice)
- Updated configuration structure to match TOML format ([llm], [search_engine], [research] sections)
- Added support for both short (-c, -v, -h) and long (--config, --version, --help) flag options
- Added validation for required configuration fields
- Configured VSCode launch.json to pass configuration file path as argument
- Configuration uses uppercase keys (MODEL, BASE_URL, API_KEY, TAVILY_API_KEY, TOPIC, etc.) in TOML file
- API key masking implemented for secure display in configuration output

*Next steps*: Implement research workflow tools (web search, page scraper, file manager, content cleaner, RAG builder, URL validator).
