package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"
)

const (
	tavilyAPIURL = "https://api.tavily.com/search"
	defaultTimeout = 30 * time.Second
)

// TavilyClient is a client for interacting with the Tavily API
type TavilyClient struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

// NewTavilyClient creates a new Tavily client with the given API key
func NewTavilyClient(apiKey string) *TavilyClient {
	return &TavilyClient{
		apiKey:  apiKey,
		baseURL: tavilyAPIURL,
		httpClient: &http.Client{
			Timeout: defaultTimeout,
		},
	}
}

// NewTavilyClientWithHTTPClient creates a new Tavily client with a custom HTTP client
func NewTavilyClientWithHTTPClient(apiKey string, httpClient *http.Client) *TavilyClient {
	return &TavilyClient{
		apiKey:     apiKey,
		baseURL:    tavilyAPIURL,
		httpClient: httpClient,
	}
}

// Search performs a search using the Tavily API
func (c *TavilyClient) Search(ctx context.Context, req *TavilySearchRequest) (*TavilySearchResponse, error) {
	// Validate the request
	if err := validateRequest(req); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	// Marshal the request to JSON
	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))
	httpReq.Header.Set("Content-Type", "application/json")

	// Execute the HTTP request
	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to execute HTTP request: %w", err)
	}
	defer httpResp.Body.Close()

	// Read the response body
	body, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Check for non-OK status codes
	if httpResp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d: %s", httpResp.StatusCode, string(body))
	}

	// Parse the response
	var response TavilySearchResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &response, nil
}

// validateRequest validates the search request parameters
func validateRequest(req *TavilySearchRequest) error {
	if req.Query == "" {
		return fmt.Errorf("query is required")
	}

	if req.MaxResults < 1 || req.MaxResults > 50 {
		return fmt.Errorf("max_results must be between 1 and 50")
	}

	if req.ChunksPerSource < 1 || req.ChunksPerSource > 10 {
		return fmt.Errorf("chunks_per_source must be between 1 and 10")
	}

	if req.SearchDepth != "" && req.SearchDepth != "basic" && req.SearchDepth != "advanced" {
		return fmt.Errorf("search_depth must be 'basic' or 'advanced'")
	}

	if req.Topic != "" && req.Topic != "general" && req.Topic != "news" {
		return fmt.Errorf("topic must be 'general' or 'news'")
	}

	// Validate date format if provided
	if req.StartDate != nil {
		if !isValidDate(*req.StartDate) {
			return fmt.Errorf("start_date must be in YYYY-MM-DD format")
		}
	}

	if req.EndDate != nil {
		if !isValidDate(*req.EndDate) {
			return fmt.Errorf("end_date must be in YYYY-MM-DD format")
		}
	}

	// Validate include_raw_content if provided
	if req.IncludeRawContent != nil {
		if *req.IncludeRawContent != "" && *req.IncludeRawContent != "html" && *req.IncludeRawContent != "markdown" {
			return fmt.Errorf("include_raw_content must be 'html', 'markdown', or null")
		}
	}

	return nil
}

// isValidDate checks if a string is a valid date in YYYY-MM-DD format
func isValidDate(date string) bool {
	// Use regex to validate format
	matched, _ := regexp.MatchString(`^\d{4}-\d{2}-\d{2}$`, date)
	if !matched {
		return false
	}

	// Try to parse the date
	_, err := time.Parse("2006-01-02", date)
	return err == nil
}

// DefaultSearchRequest creates a search request with default values
func DefaultSearchRequest(query string) *TavilySearchRequest {
	rawContent := "markdown"
	return &TavilySearchRequest{
		Query:                   query,
		AutoParameters:          false,
		Topic:                   "general",
		SearchDepth:             "basic",
		ChunksPerSource:         3,
		MaxResults:              20,
		IncludeAnswer:           false,
		IncludeRawContent:       &rawContent,
		IncludeImages:           false,
		IncludeImageDescriptions: false,
		IncludeFavicon:          false,
		IncludeUsage:            true,
	}
}