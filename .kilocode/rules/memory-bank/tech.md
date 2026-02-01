# Tech

*Technologies used*: Golang

*Development setup*: 
- Configuration file: [`configuration.toml`](configuration.toml.example)
- Example configuration provided in [`configuration.toml.example`](configuration.toml.example)
- Git ignore excludes actual configuration file (`.gitignore`)

*Technical constraints*: None identified currently.

*Dependencies*: 
- github.com/pelletier/go-toml/v2 (for TOML configuration parsing)

*External APIs*:
- **Tavily API**: Web search service (https://api.tavily.com/search)
  - Requires API key in configuration
  - Supports markdown content extraction
  - Configurable search parameters (depth, max results, time range, etc.)
- **LLM API**: For AI-powered content processing
  - Configurable model (e.g., glm-4.7)
  - Configurable base URL and API key

*Tool usage patterns*:
- Tavily API provides both web search and page scraping with markdown conversion
- Playwright will be used for custom page scraping implementation
- Concurrent research execution with configurable number of researchers
- Iterative content cleaning with diff review and linting
