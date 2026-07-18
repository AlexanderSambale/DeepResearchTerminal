package results

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// TavilySchema represents a simplified schema of the Tavily request/response types.
type TavilySchema struct {
	RequestMethod  string              `json:"request_method"`
	RequestURL     string              `json:"request_url"`
	RequestFields  map[string]interface{} `json:"request_fields"`
	ResponseFields map[string]interface{} `json:"response_fields"`
}

// TavilyRequestSchema represents the fields of a TavilySearchRequest.
var TavilyRequestSchema = TavilySchema{
	RequestMethod: "POST",
	RequestURL:  "https://api.tavily.com/search",
	RequestFields: map[string]interface{}{
		"query":                "string (required)",
		"auto_parameters":      "boolean",
		"topic":                "string (default: 'general')",
		"search_depth":         "string (default: 'basic')",
		"chunks_per_source":    "integer (default: 3)",
		"max_results":          "integer (default: 20)",
		"time_range":           "string",
		"start_date":           "string (YYYY-MM-DD)",
		"end_date":             "string (YYYY-MM-DD)",
		"include_answer":       "boolean",
		"include_raw_content":  "string",
		"include_images":       "boolean",
		"include_image_descriptions": "boolean",
		"include_favicon":      "boolean",
		"include_domains":      "[]string",
		"exclude_domains":      "[]string",
		"country":              "string",
		"include_usage":        "boolean",
	},
}

// TavilyResponseSchema represents the fields of a TavilySearchResponse.
var TavilyResponseSchema = TavilySchema{
	RequestMethod: "POST",
	RequestURL:  "https://api.tavily.com/search",
	ResponseFields: map[string]interface{}{
		"answer":            "string",
		"query":             "string",
		"response_time":     "float64",
		"images":            "[]TavilyImage",
		"results":           "[]TavilyResult",
		"usage":             "TavilyUsage",
	},
}

// SaveTavilySchema writes Tavily schema definitions to a JSON file under the given directory.
// It creates the directory if it does not exist.
// Returns the path of the written file.
func SaveTavilySchema(dir string, schema TavilySchema) (string, error) {
	// Ensure target directory exists
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory %q: %w", dir, err)
	}

	// Marshal schema to JSON
	data, err := json.MarshalIndent(schema, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal schema: %w", err)
	}

	// Write file
	filename := "tavily_schema.json"
	filePath := filepath.Join(dir, filename)
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return "", fmt.Errorf("failed to write schema file: %w", err)
	}

	return filePath, nil
}

// SaveTavilySchemas writes both request and response schemas to separate JSON files under the given directory.
// Returns a slice of written file paths.
func SaveTavilySchemas(dir string) ([]string, error) {
	// Ensure target directory exists
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory %q: %w", dir, err)
	}

	var writtenFiles []string

	// Save request schema
	requestData, err := json.MarshalIndent(TavilyRequestSchema, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request schema: %w", err)
	}
	requestPath := filepath.Join(dir, "tavily_request_schema.json")
	if err := os.WriteFile(requestPath, requestData, 0644); err != nil {
		return nil, fmt.Errorf("failed to write request schema file: %w", err)
	}
	writtenFiles = append(writtenFiles, requestPath)

	// Save response schema
	responseData, err := json.MarshalIndent(TavilyResponseSchema, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal response schema: %w", err)
	}
	responsePath := filepath.Join(dir, "tavily_response_schema.json")
	if err := os.WriteFile(responsePath, responseData, 0644); err != nil {
		return nil, fmt.Errorf("failed to write response schema file: %w", err)
	}
	writtenFiles = append(writtenFiles, responsePath)

	return writtenFiles, nil
}

// LoadTavilySchema reads a Tavily schema from a JSON file.
func LoadTavilySchema(filePath string) (*TavilySchema, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read schema file: %w", err)
	}

	var schema TavilySchema
	if err := json.Unmarshal(data, &schema); err != nil {
		return nil, fmt.Errorf("failed to parse schema file: %w", err)
	}

	return &schema, nil
}
