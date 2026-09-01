# DeepResearchTerminal

A terminal-based deep research agent that automates comprehensive research workflows using AI-powered tools.

## Overview

DeepResearchTerminal is a command-line application that orchestrates multiple tools to perform automated research. It reads configuration from a TOML file and executes a research workflow that includes web searching, content scraping, cleaning, and RAG (Retrieval-Augmented Generation) building.

## Features

- **Automated Web Search**: Uses Tavily API for comprehensive web searches
- **Content Scraping**: Leverages Playwright for web page scraping
- **Content Cleaning**: Iterative cleaning with diff review and linting
- **RAG Building**: Generates retrieval-augmented generation content from cleaned sources
- **URL Validation**: Tests and validates source URLs
- **Concurrent Execution**: Configurable number of concurrent researchers for efficiency
- **Configuration-Driven**: Simple TOML-based configuration for easy setup

## Installation

### Prerequisites

- Go 1.21 or higher
- Tavily API key (get one at [https://tavily.com](https://tavily.com))
- LLM API access (e.g., OpenAI, or compatible API)

### Build from Source

```bash
# Clone the repository
git clone <repository-url>
cd DeepResearchTerminal

# Download dependencies
go mod download

# Build the application
go build -o deepresearch ./cmd/ 
```

## Configuration

Create a `configuration.toml` file based on the example provided in [`configuration.toml.example`](configuration.toml.example):

```toml
[llm]
model = "glm-4.7"
base_url = "https://api.example.com/v1"
api_key = "your-llm-api-key"

[search_engine]
api_key = "your-tavily-api-key"

[research]
topic = "Your research topic here"
max_iterations = 5
concurrent_researchers = 3
```

### Configuration Options

| Section | Field | Description |
|---------|-------|-------------|
| `llm` | `model` | The LLM model to use for content processing |
| `llm` | `base_url` | Base URL for the LLM API |
| `llm` | `api_key` | API key for the LLM service |
| `search_engine` | `api_key` | API key for Tavily web search service |
| `research` | `topic` | The research topic to investigate |
| `research` | `max_iterations` | Maximum number of research iterations |
| `research` | `concurrent_researchers` | Number of concurrent research processes |

## Usage

### Basic Usage

```bash
# Display help information
./deepresearch --help

# Run with default configuration file (configuration.toml)
./deepresearch

# Specify a custom configuration file
./deepresearch -config path/to/config.toml
```

### Command-Line Options

| Flag | Description |
|------|-------------|
| `--config <path>` | Path to configuration file (default: `./configuration.toml`) |
| `-c <path>` | Shorthand for `--config` |
| `--research-config <path>` | Path to research configuration file (default: `./research.toml`) |
| `--help` | Display this help message |

### Environment Variables

| Variable | Description |
|----------|-------------|
| `DEEP_RESEARCH_CONFIG` | Path to configuration file (takes precedence over `--config` flag) |

## Architecture

### Research Workflow

```
Configuration → Web Search → Page Scraping → Raw Content → 
Content Cleaning (iterative) → Clean Content → RAG Building → URL Testing
```

### Components

- **Configuration Module**: Loads and parses [`configuration.toml`](configuration.toml.example)
- **Web Search Tool**: Integrates with Tavily API for web searches
- **Page Scraper Tool**: Uses Playwright for web page scraping
- **File Manager Tool**: Manages research directories and file operations
- **Markdown Rendering Tool**: Converts content to markdown format
- **Content Cleaner**: Iterative cleaning with diff review and linting
- **RAG Builder**: Generates retrieval-augmented generation content
- **URL Validator**: Tests and validates source URLs

### Project Structure

```
DeepResearchTerminal/
├── cmd/
│   └── main.go              # CLI application entry point
├── config/
│   └── config.go            # Configuration parsing and validation
├── configuration.toml       # Configuration file (not in git)
├── configuration.toml.example  # Example configuration
├── go.mod                   # Go module definition
├── go.sum                   # Go module checksums
├── LICENSE                  # MIT License
└── README.md                # This file
```

## Development

### Tests

You can run a whole group of tests or a smaller group in only one file, but then you have to also add helper files.

```bash
go test -v ./results/
go test -v ./results/tavily_schema_test.go ./results/test_helpers_test.go
```

### Dependencies

- `github.com/pelletier/go-toml/v2` - TOML configuration parsing

### External APIs

- **Tavily API**: Web search service (<https://api.tavily.com/search>)
  - Supports markdown content extraction
  - Configurable search parameters (depth, max results, time range, etc.)
- **LLM API**: For AI-powered content processing
  - Configurable model, base URL, and API key

## Current Status

**Implemented:**

- Go module setup
- Configuration parser with TOML support
- CLI entry point with flag support
- Validation for required configuration fields

**In Progress:**

- Research workflow tools implementation

**Planned:**

- Web search tool integration
- Page scraper tool with Playwright
- File manager tool
- Content cleaner with iterative review
- RAG builder
- URL validator

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- Tavily API for web search capabilities
- Playwright for web scraping
- The Go community for excellent tooling and libraries
