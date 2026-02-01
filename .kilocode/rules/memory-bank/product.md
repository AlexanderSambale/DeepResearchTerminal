# Product

*Purpose*: DeepResearchTerminal is a terminal-based deep research agent that automates comprehensive research workflows using AI-powered tools.

*Problems it solves*:
- Manual research is time-consuming and requires multiple tools for web searching, content scraping, and analysis
- Researchers need to gather, clean, and organize information from multiple sources efficiently
- Building RAG (Retrieval-Augmented Generation) systems requires structured, cleaned content
- Testing source URLs and validating research results is often a manual process

*How it works*:
1. Reads configuration from [`configuration.toml`](configuration.toml.example) containing:
   - LLM settings (model, base URL, API key)
   - Tavily API key for web search
   - Research topic and parameters (max iterations, concurrent researchers)
2. Executes research workflow using multiple tools:
   - **Web Search Tool**: Uses Tavily API (with plans for custom implementation)
   - **Page Scraper Tool**: Uses Playwright for web scraping
   - **File Manager Tool**: Manages research directories and files
   - **Markdown Rendering Tool**: Converts and renders content in markdown format
3. Processes research results:
   - Creates research directory
   - Saves raw requests
   - Cleans raw content through iterative review and linting
   - Saves cleaned content
   - Builds RAG from the content
   - Tests source URLs

*User experience goals*:
- Simple terminal-based interface
- Configuration-driven research setup
- Automated content cleaning and validation
- Structured output suitable for RAG systems
- Concurrent research execution for efficiency
