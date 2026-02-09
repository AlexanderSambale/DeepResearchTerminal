# Tech

*Technologies used*: Golang 1.25.5

*Development setup*: 
- Configuration file: [`configuration.toml`](configuration.toml.example)
- Example configuration provided in [`configuration.toml.example`](configuration.toml.example)
- Git ignore excludes actual configuration file (`.gitignore`)
- VSCode launch configuration in [`.vscode/launch.json`](.vscode/launch.json:1) passes config file path as argument
- Build command: `go build -o deepresearch ./cmd/main.go`

*Technical constraints*: None identified currently.

*Dependencies*: 
- github.com/spf13/viper v1.21.0 (for command-line flag parsing and configuration management)
- github.com/spf13/pflag v1.0.10 (for POSIX-compliant command-line flag parsing)
- github.com/pelletier/go-toml/v2 v2.2.4 (indirect, for TOML configuration parsing via Viper)

*External APIs*:
- **Tavily API**: Web search service (https://api.tavily.com/search)
  - Requires API key in configuration
  - Supports markdown content extraction
  - Configurable search parameters (depth, max results, time range, etc.)
- **LLM API**: For AI-powered content processing
  - Configurable model (e.g., glm-4.7)
  - Configurable base URL and API key
  - Default base URL: https://chat-ai.academiccloud.de/v1

*Tool usage patterns*:
- Tavily API provides both web search and page scraping with markdown conversion
- Go's native http package used for Tavily API calls with proper timeout and context support
- Playwright will be used for custom page scraping implementation
- Concurrent research execution with configurable number of researchers
- Iterative content cleaning with diff review and linting
- Viper v1.21.0 for flexible command-line argument parsing with short and long options
- Flag override mechanism: command-line flags override config file values
- Configuration precedence: flags > environment variables > config file > defaults
- API key masking for secure display (shows first 4 and last 4 characters)
