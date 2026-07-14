package tools

import "net/http"

// TavilyClient is a client for interacting with the Tavily API
type TavilyClient struct {
	APIKey     string
	BaseURL    string
	HttpClient *http.Client
}

// TavilySearchRequest represents a search request to the Tavily API
type TavilySearchRequest struct {
	Query                    string   `json:"query"`
	AutoParameters           bool     `json:"auto_parameters"`
	Topic                    string   `json:"topic"`
	SearchDepth              string   `json:"search_depth"`
	ChunksPerSource          int      `json:"chunks_per_source"`
	MaxResults               int      `json:"max_results"`
	TimeRange                *string  `json:"time_range,omitempty"`
	StartDate                *string  `json:"start_date,omitempty"`
	EndDate                  *string  `json:"end_date,omitempty"`
	IncludeAnswer            bool     `json:"include_answer"`
	IncludeRawContent        *string  `json:"include_raw_content,omitempty"`
	IncludeImages            bool     `json:"include_images"`
	IncludeImageDescriptions bool     `json:"include_image_descriptions"`
	IncludeFavicon           bool     `json:"include_favicon"`
	IncludeDomains           []string `json:"include_domains,omitempty"`
	ExcludeDomains           []string `json:"exclude_domains,omitempty"`
	Country                  *string  `json:"country,omitempty"`
	IncludeUsage             bool     `json:"include_usage"`
}

// TavilySearchResponse represents the response from the Tavily API
type TavilySearchResponse struct {
	Answer       string         `json:"answer,omitempty"`
	Query        string         `json:"query"`
	ResponseTime float64        `json:"response_time"`
	Images       []TavilyImage  `json:"images,omitempty"`
	Results      []TavilyResult `json:"results"`
	Usage        *TavilyUsage   `json:"usage,omitempty"`
}

// TavilyResult represents a single search result
type TavilyResult struct {
	Title         string  `json:"title"`
	URL           string  `json:"url"`
	Content       string  `json:"content,omitempty"`
	Score         float64 `json:"score"`
	RawContent    string  `json:"raw_content,omitempty"`
	PublishedDate string  `json:"published_date,omitempty"`
}

// TavilyImage represents an image in the search results
type TavilyImage struct {
	URL         string `json:"url"`
	Description string `json:"description,omitempty"`
}

// TavilyUsage represents usage statistics from the API
type TavilyUsage struct {
	ContextTokens int `json:"context_tokens"`
	SearchResults int `json:"search_results"`
	ContentTokens int `json:"content_tokens"`
}
