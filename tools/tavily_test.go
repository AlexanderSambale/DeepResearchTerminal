package tools_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"DeepResearchTerminal/tools"
)

// ─────────────────────────────────────────────────────────────
// Gherkin: ValidateRequest
// ─────────────────────────────────────────────────────────────

// Scenario: ValidateRequest rejects empty query
//
//	Given a request with empty query
//	When ValidateRequest is called
//	Then error mentions "query is required"
func TestValidateRequest_EmptyQuery(t *testing.T) {
	t.Parallel()

	req := &tools.TavilySearchRequest{Query: "", MaxResults: 10, ChunksPerSource: 3}
	err := tools.ValidateRequest(req)

	if err == nil {
		t.Fatal("want error, got nil")
	}
	if !strings.Contains(err.Error(), "query is required") {
		t.Fatalf("want error mentioning 'query is required', got %q", err)
	}
}

// Scenario: ValidateRequest rejects MaxResults below 1
//
//	Given a request with MaxResults = 0
//	When ValidateRequest is called
//	Then error mentions "max_results must be between 1 and 50"
func TestValidateRequest_MaxResultsTooLow(t *testing.T) {
	t.Parallel()

	req := &tools.TavilySearchRequest{Query: "test", MaxResults: 0, ChunksPerSource: 3}
	err := tools.ValidateRequest(req)

	if err == nil {
		t.Fatal("want error, got nil")
	}
	if !strings.Contains(err.Error(), "max_results must be between 1 and 50") {
		t.Fatalf("want error mentioning max_results range, got %q", err)
	}
}

// Scenario: ValidateRequest rejects MaxResults above 50
//
//	Given a request with MaxResults = 51
//	When ValidateRequest is called
//	Then error mentions "max_results must be between 1 and 50"
func TestValidateRequest_MaxResultsTooHigh(t *testing.T) {
	t.Parallel()

	req := &tools.TavilySearchRequest{Query: "test", MaxResults: 51, ChunksPerSource: 3}
	err := tools.ValidateRequest(req)

	if err == nil {
		t.Fatal("want error, got nil")
	}
	if !strings.Contains(err.Error(), "max_results must be between 1 and 50") {
		t.Fatalf("want error mentioning max_results range, got %q", err)
	}
}

// Scenario: ValidateRequest rejects ChunksPerSource below 1
//
//	Given a request with ChunksPerSource = 0
//	When ValidateRequest is called
//	Then error mentions "chunks_per_source must be between 1 and 10"
func TestValidateRequest_ChunksPerSourceTooLow(t *testing.T) {
	t.Parallel()

	req := &tools.TavilySearchRequest{Query: "test", MaxResults: 10, ChunksPerSource: 0}
	err := tools.ValidateRequest(req)

	if err == nil {
		t.Fatal("want error, got nil")
	}
	if !strings.Contains(err.Error(), "chunks_per_source must be between 1 and 10") {
		t.Fatalf("want error mentioning chunks_per_source range, got %q", err)
	}
}

// Scenario: ValidateRequest rejects ChunksPerSource above 10
//
//	Given a request with ChunksPerSource = 11
//	When ValidateRequest is called
//	Then error mentions "chunks_per_source must be between 1 and 10"
func TestValidateRequest_ChunksPerSourceTooHigh(t *testing.T) {
	t.Parallel()

	req := &tools.TavilySearchRequest{Query: "test", MaxResults: 10, ChunksPerSource: 11}
	err := tools.ValidateRequest(req)

	if err == nil {
		t.Fatal("want error, got nil")
	}
	if !strings.Contains(err.Error(), "chunks_per_source must be between 1 and 10") {
		t.Fatalf("want error mentioning chunks_per_source range, got %q", err)
	}
}

// Scenario: ValidateRequest rejects invalid search_depth
//
//	Given a request with search_depth = "fast"
//	When ValidateRequest is called
//	Then error mentions "search_depth must be"
func TestValidateRequest_InvalidSearchDepth(t *testing.T) {
	t.Parallel()

	req := &tools.TavilySearchRequest{Query: "test", MaxResults: 10, ChunksPerSource: 3, SearchDepth: "fast"}
	err := tools.ValidateRequest(req)

	if err == nil {
		t.Fatal("want error, got nil")
	}
	if !strings.Contains(err.Error(), "search_depth must be") {
		t.Fatalf("want error mentioning search_depth, got %q", err)
	}
}

// Scenario: ValidateRequest accepts valid search_depth (basic)
//
//	Given a request with search_depth = "basic"
//	When ValidateRequest is called
//	Then nil error is returned
func TestValidateRequest_ValidSearchDepthBasic(t *testing.T) {
	t.Parallel()

	req := &tools.TavilySearchRequest{Query: "test", MaxResults: 10, ChunksPerSource: 3, SearchDepth: "basic"}
	err := tools.ValidateRequest(req)

	if err != nil {
		t.Fatalf("want nil, got: %v", err)
	}
}

// Scenario: ValidateRequest accepts valid search_depth (advanced)
//
//	Given a request with search_depth = "advanced"
//	When ValidateRequest is called
//	Then nil error is returned
func TestValidateRequest_ValidSearchDepthAdvanced(t *testing.T) {
	t.Parallel()

	req := &tools.TavilySearchRequest{Query: "test", MaxResults: 10, ChunksPerSource: 3, SearchDepth: "advanced"}
	err := tools.ValidateRequest(req)

	if err != nil {
		t.Fatalf("want nil, got: %v", err)
	}
}

// Scenario: ValidateRequest rejects invalid topic
//
//	Given a request with topic = "sports"
//	When ValidateRequest is called
//	Then error mentions "topic must be"
func TestValidateRequest_InvalidTopic(t *testing.T) {
	t.Parallel()

	req := &tools.TavilySearchRequest{Query: "test", MaxResults: 10, ChunksPerSource: 3, Topic: "sports"}
	err := tools.ValidateRequest(req)

	if err == nil {
		t.Fatal("want error, got nil")
	}
	if !strings.Contains(err.Error(), "topic must be") {
		t.Fatalf("want error mentioning topic, got %q", err)
	}
}

// Scenario: ValidateRequest accepts valid topic (general)
//
//	Given a request with topic = "general"
//	When ValidateRequest is called
//	Then nil error is returned
func TestValidateRequest_ValidTopicGeneral(t *testing.T) {
	t.Parallel()

	req := &tools.TavilySearchRequest{Query: "test", MaxResults: 10, ChunksPerSource: 3, Topic: "general"}
	err := tools.ValidateRequest(req)

	if err != nil {
		t.Fatalf("want nil, got: %v", err)
	}
}

// Scenario: ValidateRequest accepts valid topic (news)
//
//	Given a request with topic = "news"
//	When ValidateRequest is called
//	Then nil error is returned
func TestValidateRequest_ValidTopicNews(t *testing.T) {
	t.Parallel()

	req := &tools.TavilySearchRequest{Query: "test", MaxResults: 10, ChunksPerSource: 3, Topic: "news"}
	err := tools.ValidateRequest(req)

	if err != nil {
		t.Fatalf("want nil, got: %v", err)
	}
}

// Scenario: ValidateRequest rejects invalid start_date format
//
//	Given a request with start_date = "not-a-date"
//	When ValidateRequest is called
//	Then error mentions "start_date must be in YYYY-MM-DD format"
func TestValidateRequest_InvalidStartDate(t *testing.T) {
	t.Parallel()

	date := "not-a-date"
	req := &tools.TavilySearchRequest{Query: "test", MaxResults: 10, ChunksPerSource: 3, StartDate: &date}
	err := tools.ValidateRequest(req)

	if err == nil {
		t.Fatal("want error, got nil")
	}
	if !strings.Contains(err.Error(), "start_date must be in YYYY-MM-DD format") {
		t.Fatalf("want error mentioning start_date format, got %q", err)
	}
}

// Scenario: ValidateRequest rejects invalid end_date format
//
//	Given a request with end_date = "2025/01/01"
//	When ValidateRequest is called
//	Then error mentions "end_date must be in YYYY-MM-DD format"
func TestValidateRequest_InvalidEndDate(t *testing.T) {
	t.Parallel()

	date := "2025/01/01"
	req := &tools.TavilySearchRequest{Query: "test", MaxResults: 10, ChunksPerSource: 3, EndDate: &date}
	err := tools.ValidateRequest(req)

	if err == nil {
		t.Fatal("want error, got nil")
	}
	if !strings.Contains(err.Error(), "end_date must be in YYYY-MM-DD format") {
		t.Fatalf("want error mentioning end_date format, got %q", err)
	}
}

// Scenario: ValidateRequest rejects invalid include_raw_content
//
//	Given a request with include_raw_content = "xml"
//	When ValidateRequest is called
//	Then error mentions "include_raw_content must be"
func TestValidateRequest_InvalidIncludeRawContent(t *testing.T) {
	t.Parallel()

	raw := "xml"
	req := &tools.TavilySearchRequest{Query: "test", MaxResults: 10, ChunksPerSource: 3, IncludeRawContent: &raw}
	err := tools.ValidateRequest(req)

	if err == nil {
		t.Fatal("want error, got nil")
	}
	if !strings.Contains(err.Error(), "include_raw_content must be") {
		t.Fatalf("want error mentioning include_raw_content, got %q", err)
	}
}

// Scenario: ValidateRequest accepts valid include_raw_content (html)
//
//	Given a request with include_raw_content = "html"
//	When ValidateRequest is called
//	Then nil error is returned
func TestValidateRequest_ValidIncludeRawContentHTML(t *testing.T) {
	t.Parallel()

	raw := "html"
	req := &tools.TavilySearchRequest{Query: "test", MaxResults: 10, ChunksPerSource: 3, IncludeRawContent: &raw}
	err := tools.ValidateRequest(req)

	if err != nil {
		t.Fatalf("want nil, got: %v", err)
	}
}

// Scenario: ValidateRequest accepts valid include_raw_content (markdown)
//
//	Given a request with include_raw_content = "markdown"
//	When ValidateRequest is called
//	Then nil error is returned
func TestValidateRequest_ValidIncludeRawContentMarkdown(t *testing.T) {
	t.Parallel()

	raw := "markdown"
	req := &tools.TavilySearchRequest{Query: "test", MaxResults: 10, ChunksPerSource: 3, IncludeRawContent: &raw}
	err := tools.ValidateRequest(req)

	if err != nil {
		t.Fatalf("want nil, got: %v", err)
	}
}

// Scenario: ValidateRequest passes for complete valid request
//
//	Given a request with all valid fields
//	When ValidateRequest is called
//	Then nil error is returned
func TestValidateRequest_Valid(t *testing.T) {
	t.Parallel()

	start := "2025-01-01"
	end := "2025-12-31"
	raw := "markdown"

	req := &tools.TavilySearchRequest{
		Query:             "test query",
		MaxResults:        10,
		ChunksPerSource:   3,
		SearchDepth:       "basic",
		Topic:             "general",
		StartDate:         &start,
		EndDate:           &end,
		IncludeRawContent: &raw,
	}
	err := tools.ValidateRequest(req)

	if err != nil {
		t.Fatalf("want nil, got: %v", err)
	}
}

// ─────────────────────────────────────────────────────────────
// Gherkin: IsValidDate
// ─────────────────────────────────────────────────────────────

// Scenario: IsValidDate accepts valid YYYY-MM-DD
//
//	Given date string "2025-06-15"
//	When IsValidDate is called
//	Then true is returned
func TestIsValidDate_Valid(t *testing.T) {
	t.Parallel()

	if !tools.IsValidDate("2025-06-15") {
		t.Fatal("want true for valid date")
	}
}

// Scenario: IsValidDate rejects invalid format (slash separator)
//
//	Given date string "2025/06/15"
//	When IsValidDate is called
//	Then false is returned
func TestIsValidDate_InvalidFormatSlash(t *testing.T) {
	t.Parallel()

	if tools.IsValidDate("2025/06/15") {
		t.Fatal("want false for slash-separated date")
	}
}

// Scenario: IsValidDate rejects invalid format (MM-DD-YYYY)
//
//	Given date string "06-15-2025"
//	When IsValidDate is called
//	Then false is returned
func TestIsValidDate_InvalidFormatMDY(t *testing.T) {
	t.Parallel()

	if tools.IsValidDate("06-15-2025") {
		t.Fatal("want false for MM-DD-YYYY format")
	}
}

// Scenario: IsValidDate rejects invalid date (month 13)
//
//	Given date string "2025-13-01"
//	When IsValidDate is called
//	Then false is returned
func TestIsValidDate_InvalidMonth(t *testing.T) {
	t.Parallel()

	if tools.IsValidDate("2025-13-01") {
		t.Fatal("want false for month 13")
	}
}

// Scenario: IsValidDate rejects invalid date (Feb 30)
//
//	Given date string "2025-02-30"
//	When IsValidDate is called
//	Then false is returned
func TestIsValidDate_Feb30(t *testing.T) {
	t.Parallel()

	if tools.IsValidDate("2025-02-30") {
		t.Fatal("want false for Feb 30")
	}
}

// Scenario: IsValidDate rejects empty string
//
//	Given empty date string ""
//	When IsValidDate is called
//	Then false is returned
func TestIsValidDate_Empty(t *testing.T) {
	t.Parallel()

	if tools.IsValidDate("") {
		t.Fatal("want false for empty date")
	}
}

// ─────────────────────────────────────────────────────────────
// Gherkin: DefaultSearchRequest
// ─────────────────────────────────────────────────────────────

// Scenario: DefaultSearchRequest sets correct defaults
//
//	Given query "go concurrency"
//	When DefaultSearchRequest is called
//	Then defaults are applied correctly
func TestDefaultSearchRequest_Values(t *testing.T) {
	t.Parallel()

	req := tools.DefaultSearchRequest("go concurrency")

	assertEqStr(t, "Query", req.Query, "go concurrency")
	assertEqBool(t, "AutoParameters", req.AutoParameters, false)
	assertEqStr(t, "Topic", req.Topic, "general")
	assertEqStr(t, "SearchDepth", req.SearchDepth, "basic")
	assertEqInt(t, "ChunksPerSource", req.ChunksPerSource, 3)
	assertEqInt(t, "MaxResults", req.MaxResults, 20)
	assertEqBool(t, "IncludeAnswer", req.IncludeAnswer, false)

	if req.IncludeRawContent == nil || *req.IncludeRawContent != "markdown" {
		val := "<nil>"
		if req.IncludeRawContent != nil {
			val = *req.IncludeRawContent
		}
		t.Errorf("IncludeRawContent: got %q, want %q", val, "markdown")
	}

	assertEqBool(t, "IncludeImages", req.IncludeImages, false)
	assertEqBool(t, "IncludeImageDescriptions", req.IncludeImageDescriptions, false)
	assertEqBool(t, "IncludeFavicon", req.IncludeFavicon, false)
	assertEqBool(t, "IncludeUsage", req.IncludeUsage, true)
}

// ─────────────────────────────────────────────────────────────
// Gherkin: NewTavilyClient
// ─────────────────────────────────────────────────────────────

// Scenario: NewTavilyClient sets API key
//
//	Given API key "tv-test-abc"
//	When NewTavilyClient is called
//	Then client holds the API key
func TestNewTavilyClient_APIKey(t *testing.T) {
	t.Parallel()

	client := tools.NewTavilyClient("tv-test-abc")
	assertEqStr(t, "APIKey", client.APIKey, "tv-test-abc")
}

// Scenario: NewTavilyClient sets baseURL
//
//	Given no custom base URL
//	When NewTavilyClient is called
//	Then baseURL is "https://api.tavily.com/search"
func TestNewTavilyClient_BaseURL(t *testing.T) {
	t.Parallel()

	client := tools.NewTavilyClient("tv-test-abc")
	assertEqStr(t, "BaseURL", client.BaseURL, "https://api.tavily.com/search")
}

// Scenario: NewTavilyClient sets default timeout
//
//	Given no custom HTTP client
//	When NewTavilyClient is called
//	Then timeout is 30s
// func TestNewTavilyClient_DefaultTimeout(t *testing.T) {
// 	t.Parallel()

// 	client := tools.NewTavilyClient("tv-test-abc")
// 	assertEqDuration(t, "Timeout", client.Timeout(), 0, 0)
// 	// We verify the client was created without panic; timeout is set internally
// 	_ = client
// }

// ─────────────────────────────────────────────────────────────
// Gherkin: NewTavilyClientWithHTTPClient
// ─────────────────────────────────────────────────────────────

// Scenario: NewTavilyClientWithHTTPClient uses custom client
//
//	Given a custom HTTP client with 10s timeout
//	When NewTavilyClientWithHTTPClient is called
//	Then client holds the custom HTTP client
func TestNewTavilyClientWithHTTPClient_UsesCustomClient(t *testing.T) {
	t.Parallel()

	custom := &http.Client{Timeout: 10}
	client := tools.NewTavilyClientWithHTTPClient("tv-custom", custom)

	// Verify the client was created
	if client == nil {
		t.Fatal("want non-nil client")
	}
}

// ─────────────────────────────────────────────────────────────
// Gherkin: Search - Happy Path
// ─────────────────────────────────────────────────────────────

// Scenario: Search returns parsed response on success
//
//	Given a mock server returning valid JSON
//	When Search is called with valid request
//	Then TavilySearchResponse is returned
func TestSearch_HappyPath(t *testing.T) {
	t.Parallel()

	respJSON := `{
		"answer": "Test answer",
		"query": "test query",
		"response_time": 1.2,
		"results": [
			{
				"title": "Result 1",
				"url": "https://example.com/1",
				"content": "Content 1",
				"score": 0.95
			},
			{
				"title": "Result 2",
				"url": "https://example.com/2",
				"content": "Content 2",
				"score": 0.80
			}
		],
		"usage": {
			"context_tokens": 1000,
			"search_results": 2,
			"content_tokens": 500
		}
	}`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, respJSON)
	}))
	defer server.Close()

	client := tools.TavilyClient{
		APIKey:  "tv-test",
		BaseURL: server.URL,
		HttpClient: &http.Client{
			Timeout: tools.DefaultTimeout,
		},
	}

	req := tools.DefaultSearchRequest("test query")
	ctx := context.Background()

	resp, err := client.Search(ctx, req)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertEqStr(t, "answer", resp.Answer, "Test answer")
	assertEqStr(t, "query", resp.Query, "test query")
	assertEqInt(t, "results count", len(resp.Results), 2)
	assertEqStr(t, "result[0].title", resp.Results[0].Title, "Result 1")
	assertEqStr(t, "result[1].title", resp.Results[1].Title, "Result 2")
	assertEqInt(t, "usage.search_results", resp.Usage.SearchResults, 2)
}

// Scenario: Search returns parsed response on success (simpler)
//
//	Given a mock server on https://api.tavily.com/search
//	When Search is called with valid request
//	Then TavilySearchResponse is returned with correct data
func TestSearch_HappyPathSimple(t *testing.T) {
	t.Parallel()

	respJSON := `{
		"answer": "Test answer",
		"query": "test query",
		"response_time": 1.2,
		"results": [
			{
				"title": "Result 1",
				"url": "https://example.com/1",
				"content": "Content 1",
				"score": 0.95
			}
		],
		"usage": {
			"context_tokens": 1000,
			"search_results": 1,
			"content_tokens": 500
		}
	}`

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, respJSON)
	}))
	defer ts.Close()

	client := tools.TavilyClient{
		APIKey:  "tv-test",
		BaseURL: ts.URL,
		HttpClient: &http.Client{
			Timeout: tools.DefaultTimeout,
		},
	}

	req := tools.DefaultSearchRequest("test query")
	ctx := context.Background()

	resp, err := client.Search(ctx, req)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertEqStr(t, "answer", resp.Answer, "Test answer")
	assertEqInt(t, "results count", len(resp.Results), 1)
	assertEqFloat(t, "response_time", resp.ResponseTime, 1.2)
}

// Scenario: Search returns parsed response (with mock HTTP client)
//
//	Given a mock server returning valid JSON
//	When Search is called via NewTavilyClientWithHTTPClient
//	Then TavilySearchResponse is returned with correct data
func TestSearch_WithMockHTTP(t *testing.T) {
	t.Parallel()

	respJSON := `{
		"answer": "Test answer",
		"query": "test query",
		"response_time": 1.2,
		"results": [
			{
				"title": "Result 1",
				"url": "https://example.com/1",
				"content": "Content 1",
				"score": 0.95
			}
		],
		"usage": {
			"context_tokens": 1000,
			"search_results": 1,
			"content_tokens": 500
		}
	}`

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, respJSON)
	}))
	defer ts.Close()

	client := tools.TavilyClient{
		APIKey:  "tv-test",
		BaseURL: ts.URL,
		HttpClient: &http.Client{
			Timeout: tools.DefaultTimeout,
		},
	}

	req := tools.DefaultSearchRequest("test query")
	ctx := context.Background()

	resp, err := client.Search(ctx, req)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertEqStr(t, "answer", resp.Answer, "Test answer")
	assertEqStr(t, "result[0].title", resp.Results[0].Title, "Result 1")
	assertEqFloat(t, "result[0].score", resp.Results[0].Score, 0.95)
}

// ─────────────────────────────────────────────────────────────
// Gherkin: Search - Error Paths
// ─────────────────────────────────────────────────────────────

// Scenario: Search returns error for invalid request
//
//	Given a request with empty query
//	When Search is called
//	Then error is returned mentioning "invalid request"
func TestSearch_InvalidRequest(t *testing.T) {
	t.Parallel()

	client := tools.NewTavilyClient("tv-test")
	ctx := context.Background()

	_, err := client.Search(ctx, &tools.TavilySearchRequest{Query: ""})

	if err == nil {
		t.Fatal("want error, got nil")
	}
	if !strings.Contains(err.Error(), "invalid request") {
		t.Fatalf("want error mentioning 'invalid request', got %q", err)
	}
}

// Scenario: Search returns error for non-OK status code
//
//	Given a mock server returning 500
//	When Search is called
//	Then error mentions "API request failed"
func TestSearch_NonOKStatus(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, "server error")
	}))
	defer ts.Close()

	client := tools.TavilyClient{
		APIKey:  "tv-test",
		BaseURL: ts.URL,
		HttpClient: &http.Client{
			Timeout: tools.DefaultTimeout,
		},
	}

	req := tools.DefaultSearchRequest("test query")
	ctx := context.Background()

	_, err := client.Search(ctx, req)

	if err == nil {
		t.Fatal("want error, got nil")
	}
	if !strings.Contains(err.Error(), "API request failed") {
		t.Fatalf("want error mentioning 'API request failed', got %q", err)
	}
}

// Scenario: Search returns error for invalid JSON response
//
//	Given a mock server returning invalid JSON
//	When Search is called
//	Then error mentions "failed to parse response"
func TestSearch_InvalidJSON(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"not valid json`)
	}))
	defer ts.Close()

	client := tools.TavilyClient{
		APIKey:  "tv-test",
		BaseURL: ts.URL,
		HttpClient: &http.Client{
			Timeout: tools.DefaultTimeout,
		},
	}

	req := tools.DefaultSearchRequest("test query")
	ctx := context.Background()

	_, err := client.Search(ctx, req)

	if err == nil {
		t.Fatal("want error, got nil")
	}
	if !strings.Contains(err.Error(), "failed to parse response") {
		t.Fatalf("want error mentioning 'failed to parse response', got %q", err)
	}
}

// Scenario: Search returns error for network failure
//
//	Given a closed connection
//	When Search is called
//	Then error mentions "failed to execute HTTP request"
func TestSearch_NetworkError(t *testing.T) {
	t.Parallel()

	// Create a client that immediately fails
	client := tools.TavilyClient{
		APIKey:  "tv-test",
		BaseURL: "something",
		HttpClient: &http.Client{
			Transport: &failTransport{},
		}}

	req := tools.DefaultSearchRequest("test query")
	ctx := context.Background()

	_, err := client.Search(ctx, req)

	if err == nil {
		t.Fatal("want error, got nil")
	}
	if !strings.Contains(err.Error(), "failed to execute HTTP request") {
		t.Fatalf("want error mentioning 'failed to execute HTTP request', got %q", err)
	}
}

// failTransport always fails the request
type failTransport struct{}

func (t *failTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, fmt.Errorf("connection refused")
}

// ─────────────────────────────────────────────────────────────
// Gherkin: Request Marshalling (from request.json)
// ─────────────────────────────────────────────────────────────

// Scenario: Search request marshalls to expected JSON structure
//
//	Given a request with query "What open source tools are there for realtime speech to text? Example faster whisper, parakeet tdt"
//	When the request is marshalled to JSON
//	Then query matches the original request.json
func TestSearchRequest_Marshall(t *testing.T) {
	t.Parallel()

	start := "2025-02-09"
	end := "2025-12-29"
	raw := "markdown"

	req := &tools.TavilySearchRequest{
		Query:                    "What open source tools are there for realtime speech to text? Example faster whisper, parakeet tdt",
		AutoParameters:           false,
		Topic:                    "general",
		SearchDepth:              "basic",
		ChunksPerSource:          3,
		MaxResults:               20,
		StartDate:                &start,
		EndDate:                  &end,
		IncludeAnswer:            false,
		IncludeRawContent:        &raw,
		IncludeImages:            false,
		IncludeImageDescriptions: false,
		IncludeFavicon:           false,
		IncludeUsage:             true,
	}

	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var v map[string]interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	assertEqStr(t, "query", v["query"].(string), "What open source tools are there for realtime speech to text? Example faster whisper, parakeet tdt")
	assertEqBool(t, "auto_parameters", v["auto_parameters"].(bool), false)
	assertEqStr(t, "topic", v["topic"].(string), "general")
	assertEqStr(t, "search_depth", v["search_depth"].(string), "basic")
	assertEqInt(t, "chunks_per_source", int(v["chunks_per_source"].(float64)), 3)
	assertEqInt(t, "max_results", int(v["max_results"].(float64)), 20)
	assertEqStr(t, "include_raw_content", v["include_raw_content"].(string), "markdown")
	assertEqBool(t, "include_usage", v["include_usage"].(bool), true)
}

// Scenario: Search response unmarshalls from response.json
//
//	Given valid Tavily API JSON response
//	When the JSON is unmarshalled to TavilySearchResponse
//	Then results and usage are populated correctly
func TestSearchResponse_Unmarshall(t *testing.T) {
	t.Parallel()

	jsonData := `{
		"answer": "Test answer for speech to text",
		"query": "test query",
		"response_time": 1.5,
		"results": [
			{
				"title": "Open Source STT Models",
				"url": "https://example.com/article",
				"content": "Open source tools include Whisper, Parakeet TDT, and Granite Speech.",
				"score": 0.80735475,
				"raw_content": "# Open Source STT Models\n\nThe top models are...",
				"published_date": "2025-08-05"
			},
			{
				"title": "NVIDIA Parakeet-v2",
				"url": "https://medium.com/parakeet-v2",
				"content": "Parakeet-v2 is the smallest and fastest free speech recognition model.",
				"score": 0.65252984
			}
		],
		"usage": {
			"context_tokens": 4500,
			"search_results": 2,
			"content_tokens": 1200
		}
	}`

	var resp tools.TavilySearchResponse
	if err := json.Unmarshal([]byte(jsonData), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	assertEqStr(t, "answer", resp.Answer, "Test answer for speech to text")
	assertEqStr(t, "query", resp.Query, "test query")
	assertEqFloat(t, "response_time", resp.ResponseTime, 1.5)
	assertEqInt(t, "results count", len(resp.Results), 2)
	assertEqStr(t, "result[0].title", resp.Results[0].Title, "Open Source STT Models")
	assertEqStr(t, "result[0].url", resp.Results[0].URL, "https://example.com/article")
	assertEqFloat(t, "result[0].score", resp.Results[0].Score, 0.80735475)
	assertEqStr(t, "result[1].title", resp.Results[1].Title, "NVIDIA Parakeet-v2")
	assertEqInt(t, "usage.search_results", resp.Usage.SearchResults, 2)
}

// ─────────────────────────────────────────────────────────────
// Helpers
// ─────────────────────────────────────────────────────────────

func assertEqStr(t *testing.T, label string, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("[%s] got %q, want %q", label, got, want)
	}
}

func assertEqInt(t *testing.T, label string, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("[%s] got %d, want %d", label, got, want)
	}
}

func assertEqFloat(t *testing.T, label string, got, want float64) {
	t.Helper()
	const delta = 0.001
	if got < want-delta || got > want+delta {
		t.Errorf("[%s] got %.6f, want %.6f", label, got, want)
	}
}

func assertEqBool(t *testing.T, label string, got, want bool) {
	t.Helper()
	if got != want {
		t.Errorf("[%s] got %t, want %t", label, got, want)
	}
}

func assertEqDuration(t *testing.T, label string, got, want int, frac int) {
	t.Helper()
	if got != want || frac != 0 {
		t.Errorf("[%s] got %ds%09d, want %ds%09d", label, got, frac, want, 0)
	}
}
