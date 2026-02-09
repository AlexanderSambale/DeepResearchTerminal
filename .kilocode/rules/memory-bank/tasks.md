# Tasks

This file documents repetitive tasks and their workflows for future reference.

## Implement Research Workflow Tools

**Last performed:** 2026-02-01 (Web search tool completed)
**Files to modify:**

- Create new package: `tools/` directory with tool implementations
- Create: `tools/tavily_types.go` - Tavily API type definitions ✓
- Create: `tools/tavily.go` - Tavily API client implementation using curl ✓
- Create: `tools/scraper.go` - Page scraper tool using Playwright
- Create: `tools/filemanager.go` - File manager tool for directory/file operations
- Create: `tools/cleaner.go` - Content cleaner with iterative review
- Create: `tools/ragbuilder.go` - RAG builder from cleaned content
- Create: `tools/urlvalidator.go` - URL validator for testing source URLs
- Modify: `cmd/main.go` - Integrate tools into research workflow

**Steps:**

1. Create tools package directory structure ✓
2. Implement web search tool with Tavily API integration ✓
3. Implement page scraper tool with Playwright
4. Implement file manager tool for creating directories and saving files
5. Implement content cleaner with iterative diff review and linting
6. Implement RAG builder to generate retrieval-augmented content
7. Implement URL validator to test source URLs
8. Integrate all tools into main research workflow in cmd/main.go
9. Add error handling and logging throughout the workflow
10. Test the complete research pipeline

**Important notes:**

- Tavily API provides both web search and page scraping with markdown conversion
- Consider using Tavily's built-in scraping capabilities before implementing custom Playwright scraper
- Content cleaning should be iterative with diff review until linting passes
- Research directory structure should be organized with subdirectories for raw, cleaned, and RAG content
- Concurrent research execution should be configurable via MAX_CONCURRENT_RESEARCHERS
- API keys should be masked in logs for security
- All tools should implement a common interface for consistency

**Example workflow:**

```
1. Load configuration
2. Create research directory (results/TOPIC/)
3. Execute web search using Tavily API
4. Save raw search results to raw/ directory
5. Scrape pages from search results
6. Clean content iteratively (diff review → lint → repeat if needed)
7. Save cleaned content to cleaned/ directory
8. Build RAG from cleaned content
9. Save RAG to rag/ directory
10. Validate all source URLs
11. Report completion
