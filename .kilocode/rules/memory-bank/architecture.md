# Architecture

*System Overview*: DeepResearchTerminal is a terminal-based deep research agent that orchestrates multiple tools to perform automated research. The system reads configuration from [`configuration.toml`](configuration.toml.example) and executes a research workflow using AI-powered tools.

*Source Code Paths*:

- `cmd/main.go` - CLI application entry point
- `config/config.go` - Configuration parsing and validation
- `go.mod` - Go module definition
- `.vscode/launch.json` - VSCode launch configuration
- `tools/tavily_types.go` - Tavily API type definitions
- `tools/tavily.go` - Tavily API client implementation using curl

*Design Patterns*: Not applicable at this stage.

*Critical Implementation Paths*:

1. Configuration loading from TOML file
2. Web search integration via Tavily API
3. Page scraping using Playwright
4. Content cleaning pipeline with iterative review
5. RAG generation from cleaned content
6. Source URL validation

*Component Architecture*:

- **Configuration Module**: Loads and parses [`configuration.toml`](configuration.toml.example) with sections:
  - `[llm]`: LLM model, base URL, and API key
  - `[search_engine]`: Tavily API key for web search
  - `[research]`: Research topic, iterations, concurrent researchers, and directories
- **CLI Module**: Command-line interface using Viper v2 with comprehensive flag support
- **Web Search Tool** ([`tools/tavily.go`](tools/tavily.go:1)): Integrates with Tavily API for web searches
  - Uses Go's native http package for API calls
  - Supports all 18 API parameters (query, topic, search_depth, max_results, etc.)
  - Includes comprehensive validation and error handling
  - Provides [`DefaultSearchRequest()`](tools/tavily.go:1) helper for common use cases
  - Context support for timeout/cancellation
  - Configurable HTTP client with [`NewTavilyClientWithHTTPClient()`](tools/tavily.go:1)
- **Page Scraper Tool**: Uses Playwright for web page scraping
- **File Manager Tool**: Manages research directories and file operations
- **Markdown Rendering Tool**: Converts content to markdown format
- **Content Cleaner**: Iterative cleaning with diff review and linting
- **RAG Builder**: Generates retrieval-augmented generation content
- **URL Validator**: Tests and validates source URLs

*Research Workflow*:

```
Configuration → Web Search → Page Scraping → Raw Content → 
Content Cleaning (iterative) → Clean Content → RAG Building → URL Testing
```
