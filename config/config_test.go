package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"DeepResearchTerminal/config"
)

// writeTempConfig creates a temp yaml file, returns its path. Caller owns cleanup.
func writeTempConfig(t *testing.T, yaml string) string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "test.yaml")
	if err := os.WriteFile(p, []byte(yaml), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	return p
}

// ─────────────────────────────────────────────────────────────
// Gherkin: LoadConfig
// ─────────────────────────────────────────────────────────────

// Scenario: LoadConfig returns error for missing file
//
//	Given no config file at the supplied path
//	When LoadConfig is called
//	Then error is returned
func TestLoadConfig_MissingFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "nonexistent.yaml")
	_, err := config.LoadConfig(path)

	if err == nil {
		t.Fatal("want error, got nil")
	}
	if !strings.Contains(err.Error(), "failed to read config file") {
		t.Fatalf("error message: %q", err)
	}
}

// Scenario: LoadConfig returns error for invalid YAML
//
//	Given an invalid YAML config file
//	When LoadConfig is called
//	Then error is returned
func TestLoadConfig_InvalidYaml(t *testing.T) {
	t.Parallel()

	yaml := ": invalid yaml {{{"
	path := writeTempConfig(t, yaml)
	_, err := config.LoadConfig(path)

	if err == nil {
		t.Fatal("want error, got nil")
	}
}

// Scenario: LoadConfig loads valid config
//
//	Given a valid YAML config with all fields
//	When LoadConfig is called
//	Then populated Config is returned
func TestLoadConfig_ValidYaml(t *testing.T) {
	t.Parallel()

	yaml := `
llm:
  MODEL: "gpt-4"
  BASE_URL: "https://api.openai.com/v1"
  API_KEY: "sk-abc123def456"

search_engine:
  TAVILY_API_KEY: "tv-sk-xyz789"

research:
  TOPIC: "Go concurrency"
  MAX_RESEARCHER_ITERATIONS: 5
  MAX_CONCURRENT_RESEARCHERS: 3
  RESULTS_DIRECTORY: "/tmp/results"
  RESULT_DIRECTORY: "/tmp/result"
`
	path := writeTempConfig(t, yaml)

	cfg, err := config.LoadConfig(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertEqStr(t, "LLM.Model", cfg.LLM.Model, "gpt-4")
	assertEqStr(t, "LLM.BaseURL", cfg.LLM.BaseURL, "https://api.openai.com/v1")
	assertEqStr(t, "LLM.APIKey", cfg.LLM.APIKey, "sk-abc123def456")
	assertEqStr(t, "SearchEngine.TavilyAPIKey", cfg.SearchEngine.TavilyAPIKey, "tv-sk-xyz789")
	assertEqStr(t, "Research.Topic", cfg.Research.Topic, "Go concurrency")
	assertEqInt(t, "Research.MaxResearcherIterations", cfg.Research.MaxResearcherIterations, 5)
	assertEqInt(t, "Research.MaxConcurrentResearchers", cfg.Research.MaxConcurrentResearchers, 3)
	assertEqStr(t, "Research.ResultsDirectory", cfg.Research.ResultsDirectory, "/tmp/results")
	assertEqStr(t, "Research.ResultDirectory", cfg.Research.ResultDirectory, "/tmp/result")
}

// Scenario: LoadConfig handles empty values
//
//	Given a valid YAML config with empty values
//	When LoadConfig is called
//	Then fields are empty strings (no panic)
func TestLoadConfig_EmptyValues(t *testing.T) {
	t.Parallel()

	yaml := `
llm:
  MODEL: ""
  BASE_URL: ""
  API_KEY: ""

search_engine:
  TAVILY_API_KEY: ""

research:
  TOPIC: ""
  MAX_RESEARCHER_ITERATIONS: 0
  MAX_CONCURRENT_RESEARCHERS: 0
  RESULTS_DIRECTORY: ""
  RESULT_DIRECTORY: ""
`
	path := writeTempConfig(t, yaml)

	cfg, err := config.LoadConfig(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertEqStr(t, "LLM.Model", cfg.LLM.Model, "")
	assertEqStr(t, "LLM.BaseURL", cfg.LLM.BaseURL, "")
	assertEqStr(t, "LLM.APIKey", cfg.LLM.APIKey, "")
	assertEqStr(t, "Research.Topic", cfg.Research.Topic, "")
	assertEqInt(t, "Research.MaxResearcherIterations", cfg.Research.MaxResearcherIterations, 0)
}

// ─────────────────────────────────────────────────────────────
// Gherkin: Validate
// ─────────────────────────────────────────────────────────────

// Scenario: Validate passes for complete config
//
//	Given a Config with all required valid fields
//	When Validate is called
//	Then nil error is returned
func TestValidate_Pass(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{
		LLM: config.LLMConfig{
			Model:   "gpt-4",
			BaseURL: "https://api.openai.com/v1",
			APIKey:  "sk-abc123def456",
		},
		SearchEngine: config.SearchEngineConfig{
			TavilyAPIKey: "tv-sk-xyz789",
		},
		Research: config.ResearchConfig{
			Topic:                    "AI research",
			MaxResearcherIterations:  5,
			MaxConcurrentResearchers: 3,
			ResultsDirectory:         "/tmp/r",
			ResultDirectory:          "/tmp/j",
		},
	}

	err := cfg.Validate()
	if err != nil {
		t.Fatalf("want nil, got: %v", err)
	}
}

// Scenario: Validate fails when MODEL is empty
//
//	Given a Config with empty MODEL
//	When Validate is called
//	Then error mentions "MODEL"
func TestValidate_MissingModel(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{
		LLM: config.LLMConfig{
			Model:   "",
			BaseURL: "https://api.openai.com/v1",
			APIKey:  "sk-abc123def456",
		},
		SearchEngine: config.SearchEngineConfig{
			TavilyAPIKey: "tv-sk-xyz789",
		},
		Research: config.ResearchConfig{
			Topic:                    "AI research",
			MaxResearcherIterations:  5,
			MaxConcurrentResearchers: 3,
			ResultsDirectory:         "/tmp/r",
			ResultDirectory:          "/tmp/j",
		},
	}

	err := cfg.Validate()
	assertErrContains(t, err, "MODEL")
}

// Scenario: Validate fails when BASE_URL is empty
//
//	Given a Config with empty BASE_URL
//	When Validate is called
//	Then error mentions "BASE_URL"
func TestValidate_MissingBaseURL(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{
		LLM: config.LLMConfig{
			Model:   "gpt-4",
			BaseURL: "",
			APIKey:  "sk-abc123def456",
		},
		SearchEngine: config.SearchEngineConfig{
			TavilyAPIKey: "tv-sk-xyz789",
		},
		Research: config.ResearchConfig{
			Topic:                    "AI research",
			MaxResearcherIterations:  5,
			MaxConcurrentResearchers: 3,
			ResultsDirectory:         "/tmp/r",
			ResultDirectory:          "/tmp/j",
		},
	}

	err := cfg.Validate()
	assertErrContains(t, err, "BASE_URL")
}

// Scenario: Validate fails when API_KEY is empty
//
//	Given a Config with empty API_KEY
//	When Validate is called
//	Then error mentions "API_KEY"
func TestValidate_EmptyAPIKey(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{
		LLM: config.LLMConfig{
			Model:   "gpt-4",
			BaseURL: "https://api.openai.com/v1",
			APIKey:  "",
		},
		SearchEngine: config.SearchEngineConfig{
			TavilyAPIKey: "tv-sk-xyz789",
		},
		Research: config.ResearchConfig{
			Topic:                    "AI research",
			MaxResearcherIterations:  5,
			MaxConcurrentResearchers: 3,
			ResultsDirectory:         "/tmp/r",
			ResultDirectory:          "/tmp/j",
		},
	}

	err := cfg.Validate()
	assertErrContains(t, err, "API_KEY")
}

// Scenario: Validate fails when API_KEY is a placeholder
//
//	Given a Config with a placeholder API_KEY
//	When Validate is called
//	Then error mentions "API_KEY"
func TestValidate_PlaceholderAPIKey(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{
		LLM: config.LLMConfig{
			Model:   "gpt-4",
			BaseURL: "https://api.openai.com/v1",
			APIKey:  "<your-api-key-here>",
		},
		SearchEngine: config.SearchEngineConfig{
			TavilyAPIKey: "tv-sk-xyz789",
		},
		Research: config.ResearchConfig{
			Topic:                    "AI research",
			MaxResearcherIterations:  5,
			MaxConcurrentResearchers: 3,
			ResultsDirectory:         "/tmp/r",
			ResultDirectory:          "/tmp/j",
		},
	}

	err := cfg.Validate()
	assertErrContains(t, err, "API_KEY")
}

// Scenario: Validate fails when TAVILY_API_KEY is empty
//
//	Given a Config with empty TAVILY_API_KEY
//	When Validate is called
//	Then error mentions "TAVILY_API_KEY"
func TestValidate_EmptyTavilyKey(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{
		LLM: config.LLMConfig{
			Model:   "gpt-4",
			BaseURL: "https://api.openai.com/v1",
			APIKey:  "sk-abc123def456",
		},
		SearchEngine: config.SearchEngineConfig{
			TavilyAPIKey: "",
		},
		Research: config.ResearchConfig{
			Topic:                    "AI research",
			MaxResearcherIterations:  5,
			MaxConcurrentResearchers: 3,
			ResultsDirectory:         "/tmp/r",
			ResultDirectory:          "/tmp/j",
		},
	}

	err := cfg.Validate()
	assertErrContains(t, err, "TAVILY_API_KEY")
}

// Scenario: Validate fails when TAVILY_API_KEY is a placeholder
//
//	Given a Config with placeholder TAVILY_API_KEY
//	When Validate is called
//	Then error mentions "TAVILY_API_KEY"
func TestValidate_PlaceholderTavilyKey(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{
		LLM: config.LLMConfig{
			Model:   "gpt-4",
			BaseURL: "https://api.openai.com/v1",
			APIKey:  "sk-abc123def456",
		},
		SearchEngine: config.SearchEngineConfig{
			TavilyAPIKey: "<your-key>",
		},
		Research: config.ResearchConfig{
			Topic:                    "AI research",
			MaxResearcherIterations:  5,
			MaxConcurrentResearchers: 3,
			ResultsDirectory:         "/tmp/r",
			ResultDirectory:          "/tmp/j",
		},
	}

	err := cfg.Validate()
	assertErrContains(t, err, "TAVILY_API_KEY")
}

// Scenario: Validate fails when TOPIC is empty
//
//	Given a Config with empty TOPIC
//	When Validate is called
//	Then error mentions "TOPIC"
func TestValidate_EmptyTopic(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{
		LLM: config.LLMConfig{
			Model:   "gpt-4",
			BaseURL: "https://api.openai.com/v1",
			APIKey:  "sk-abc123def456",
		},
		SearchEngine: config.SearchEngineConfig{
			TavilyAPIKey: "tv-sk-xyz789",
		},
		Research: config.ResearchConfig{
			Topic:                    "",
			MaxResearcherIterations:  5,
			MaxConcurrentResearchers: 3,
			ResultsDirectory:         "/tmp/r",
			ResultDirectory:          "/tmp/j",
		},
	}

	err := cfg.Validate()
	assertErrContains(t, err, "TOPIC")
}

// Scenario: Validate fails when MAX_RESEARCHER_ITERATIONS is zero
//
//	Given a Config with MAX_RESEARCHER_ITERATIONS = 0
//	When Validate is called
//	Then error mentions "MAX_RESEARCHER_ITERATIONS"
func TestValidate_ZeroMaxIterations(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{
		LLM: config.LLMConfig{
			Model:   "gpt-4",
			BaseURL: "https://api.openai.com/v1",
			APIKey:  "sk-abc123def456",
		},
		SearchEngine: config.SearchEngineConfig{
			TavilyAPIKey: "tv-sk-xyz789",
		},
		Research: config.ResearchConfig{
			Topic:                    "AI research",
			MaxResearcherIterations:  0,
			MaxConcurrentResearchers: 3,
			ResultsDirectory:         "/tmp/r",
			ResultDirectory:          "/tmp/j",
		},
	}

	err := cfg.Validate()
	assertErrContains(t, err, "MAX_RESEARCHER_ITERATIONS")
}

// Scenario: Validate fails when MAX_RESEARCHER_ITERATIONS is negative
//
//	Given a Config with MAX_RESEARCHER_ITERATIONS = -1
//	When Validate is called
//	Then error mentions "MAX_RESEARCHER_ITERATIONS"
func TestValidate_NegativeMaxIterations(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{
		LLM: config.LLMConfig{
			Model:   "gpt-4",
			BaseURL: "https://api.openai.com/v1",
			APIKey:  "sk-abc123def456",
		},
		SearchEngine: config.SearchEngineConfig{
			TavilyAPIKey: "tv-sk-xyz789",
		},
		Research: config.ResearchConfig{
			Topic:                    "AI research",
			MaxResearcherIterations:  -1,
			MaxConcurrentResearchers: 3,
			ResultsDirectory:         "/tmp/r",
			ResultDirectory:          "/tmp/j",
		},
	}

	err := cfg.Validate()
	assertErrContains(t, err, "MAX_RESEARCHER_ITERATIONS")
}

// Scenario: Validate fails when MAX_CONCURRENT_RESEARCHERS is zero
//
//	Given a Config with MAX_CONCURRENT_RESEARCHERS = 0
//	When Validate is called
//	Then error mentions "MAX_CONCURRENT_RESEARCHERS"
func TestValidate_ZeroMaxConcurrent(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{
		LLM: config.LLMConfig{
			Model:   "gpt-4",
			BaseURL: "https://api.openai.com/v1",
			APIKey:  "sk-abc123def456",
		},
		SearchEngine: config.SearchEngineConfig{
			TavilyAPIKey: "tv-sk-xyz789",
		},
		Research: config.ResearchConfig{
			Topic:                    "AI research",
			MaxResearcherIterations:  5,
			MaxConcurrentResearchers: 0,
			ResultsDirectory:         "/tmp/r",
			ResultDirectory:          "/tmp/j",
		},
	}

	err := cfg.Validate()
	assertErrContains(t, err, "MAX_CONCURRENT_RESEARCHERS")
}

// Scenario: Validate fails when RESULTS_DIRECTORY is empty
//
//	Given a Config with empty RESULTS_DIRECTORY
//	When Validate is called
//	Then error mentions "RESULTS_DIRECTORY"
func TestValidate_EmptyResultsDir(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{
		LLM: config.LLMConfig{
			Model:   "gpt-4",
			BaseURL: "https://api.openai.com/v1",
			APIKey:  "sk-abc123def456",
		},
		SearchEngine: config.SearchEngineConfig{
			TavilyAPIKey: "tv-sk-xyz789",
		},
		Research: config.ResearchConfig{
			Topic:                    "AI research",
			MaxResearcherIterations:  5,
			MaxConcurrentResearchers: 3,
			ResultsDirectory:         "",
			ResultDirectory:          "/tmp/j",
		},
	}

	err := cfg.Validate()
	assertErrContains(t, err, "RESULTS_DIRECTORY")
}

// Scenario: Validate fails when RESULT_DIRECTORY is empty
//
//	Given a Config with empty RESULT_DIRECTORY
//	When Validate is called
//	Then error mentions "RESULT_DIRECTORY"
func TestValidate_EmptyResultDir(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{
		LLM: config.LLMConfig{
			Model:   "gpt-4",
			BaseURL: "https://api.openai.com/v1",
			APIKey:  "sk-abc123def456",
		},
		SearchEngine: config.SearchEngineConfig{
			TavilyAPIKey: "tv-sk-xyz789",
		},
		Research: config.ResearchConfig{
			Topic:                    "AI research",
			MaxResearcherIterations:  5,
			MaxConcurrentResearchers: 3,
			ResultsDirectory:         "/tmp/r",
			ResultDirectory:          "",
		},
	}

	err := cfg.Validate()
	assertErrContains(t, err, "RESULT_DIRECTORY")
}

// ─────────────────────────────────────────────────────────────
// Gherkin: String
// ─────────────────────────────────────────────────────────────

// Scenario: String includes all field values and labels
//
//	Given a Config with valid API keys
//	When String() is called
//	Then output contains all values and labels
func TestString_NoMask(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{
		LLM: config.LLMConfig{
			Model:   "gpt-4",
			BaseURL: "https://api.openai.com/v1",
			APIKey:  "sk-abc123def456",
		},
		SearchEngine: config.SearchEngineConfig{
			TavilyAPIKey: "tv-key-xyz789abc123",
		},
		Research: config.ResearchConfig{
			Topic:                    "DeepResearch",
			MaxResearcherIterations:  5,
			MaxConcurrentResearchers: 3,
			ResultsDirectory:         "/tmp/r",
			ResultDirectory:          "/tmp/j",
		},
	}

	out := cfg.String()
	assertContains(t, out, "gpt-4")
	assertContains(t, out, "https://api.openai.com/v1")
	assertContains(t, out, "Configuration:")
	assertContains(t, out, "DeepResearch")
}

// Scenario: String masks short API keys
//
//	Given a Config with short API keys (<= 8 chars)
//	When String() is called
//	Then output shows "***"
func TestString_MaskShortKey(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{
		LLM: config.LLMConfig{
			Model:   "test",
			BaseURL: "https://test",
			APIKey:  "short",
		},
		SearchEngine: config.SearchEngineConfig{
			TavilyAPIKey: "shortkey",
		},
		Research: config.ResearchConfig{
			Topic:                    "topic",
			MaxResearcherIterations:  1,
			MaxConcurrentResearchers: 1,
			ResultsDirectory:         "/tmp",
			ResultDirectory:          "/tmp",
		},
	}

	out := cfg.String()
	assertContains(t, out, "***")
	assertNotContains(t, out, "short")
}

// Scenario: String masks long API keys
//
//	Given a Config with long API keys (> 8 chars)
//	When String() is called
//	Then output shows key[:4] + "..." + key[len-4:]
func TestString_MaskLongKey(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{
		LLM: config.LLMConfig{
			Model:   "test",
			BaseURL: "https://test",
			APIKey:  "sk-my-long-api-key-12345",
		},
		SearchEngine: config.SearchEngineConfig{
			TavilyAPIKey: "tv-api-key-98765",
		},
		Research: config.ResearchConfig{
			Topic:                    "topic",
			MaxResearcherIterations:  1,
			MaxConcurrentResearchers: 1,
			ResultsDirectory:         "/tmp",
			ResultDirectory:          "/tmp",
		},
	}

	out := cfg.String()
	assertContains(t, out, "sk-m...2345")
	assertContains(t, out, "tv-a...8765")
}

// Scenario: String includes all labels
//
//	Given a Config with all fields populated
//	When String() is called
//	Then output includes every label
func TestString_AllLabels(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{
		LLM: config.LLMConfig{
			Model:   "gpt-4",
			BaseURL: "https://api.openai.com/v1",
			APIKey:  "sk-abc123def456",
		},
		SearchEngine: config.SearchEngineConfig{
			TavilyAPIKey: "tv-sk-xyz789",
		},
		Research: config.ResearchConfig{
			Topic:                    "AI research",
			MaxResearcherIterations:  5,
			MaxConcurrentResearchers: 3,
			ResultsDirectory:         "/tmp/r",
			ResultDirectory:          "/tmp/j",
		},
	}

	out := cfg.String()
	labels := []string{
		"Configuration:", "LLM:", "Model:", "Base URL:", "API Key:",
		"Search Engine:", "Tavily API Key:", "Research:", "Topic:",
		"Max Researcher Iterations:", "Max Concurrent Researchers:",
		"Results Directory:", "Result Directory:",
	}
	for _, label := range labels {
		if !strings.Contains(out, label) {
			t.Errorf("missing label %q", label)
		}
	}
}

// ─────────────────────────────────────────────────────────────
// Gherkin: LoadConfigWithDefaults
// ─────────────────────────────────────────────────────────────

// Scenario: LoadConfigWithDefaults fills keys the file omits
//
//	Given a config file that omits llm and most research keys
//	When LoadConfigWithDefaults is called with DefaultValues
//	Then omitted fields take their default values
func TestLoadConfigWithDefaults_AppliesDefaults(t *testing.T) {
	t.Parallel()

	yaml := `
research:
  TOPIC: "quantum computing"
  RESULT_DIRECTORY: "qc"
`
	path := writeTempConfig(t, yaml)

	cfg, err := config.LoadConfigWithDefaults(path, config.DefaultValues())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertEqStr(t, "LLM.Model", cfg.LLM.Model, config.DefaultModel)
	assertEqStr(t, "LLM.BaseURL", cfg.LLM.BaseURL, config.DefaultBaseURL)
	assertEqInt(t, "Research.MaxResearcherIterations", cfg.Research.MaxResearcherIterations, config.DefaultMaxIterations)
	assertEqInt(t, "Research.MaxConcurrentResearchers", cfg.Research.MaxConcurrentResearchers, config.DefaultMaxConcurrent)
	assertEqStr(t, "Research.ResultsDirectory", cfg.Research.ResultsDirectory, config.DefaultResultsDir)
	assertEqStr(t, "Research.Topic", cfg.Research.Topic, "quantum computing")
	assertEqStr(t, "Research.ResultDirectory", cfg.Research.ResultDirectory, "qc")
}

// Scenario: LoadConfigWithDefaults lets the file win over defaults
//
//	Given a config file that defines a key also present in the defaults
//	When LoadConfigWithDefaults is called
//	Then the file value is used, not the default
func TestLoadConfigWithDefaults_FileOverridesDefaults(t *testing.T) {
	t.Parallel()

	yaml := `
llm:
  MODEL: "gpt-4"
research:
  TOPIC: "t"
  MAX_RESEARCHER_ITERATIONS: 7
`
	path := writeTempConfig(t, yaml)

	cfg, err := config.LoadConfigWithDefaults(path, config.DefaultValues())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertEqStr(t, "LLM.Model", cfg.LLM.Model, "gpt-4")
	assertEqInt(t, "Research.MaxResearcherIterations", cfg.Research.MaxResearcherIterations, 7)
}

// Scenario: LoadConfig applies no defaults
//
//	Given a config file that omits keys
//	When LoadConfig is called
//	Then omitted fields stay zero valued
func TestLoadConfig_NoDefaultsApplied(t *testing.T) {
	t.Parallel()

	yaml := `
research:
  TOPIC: "t"
`
	path := writeTempConfig(t, yaml)

	cfg, err := config.LoadConfig(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertEqStr(t, "LLM.Model", cfg.LLM.Model, "")
	assertEqInt(t, "Research.MaxResearcherIterations", cfg.Research.MaxResearcherIterations, 0)
	assertEqStr(t, "Research.ResultsDirectory", cfg.Research.ResultsDirectory, "")
}

// ─────────────────────────────────────────────────────────────
// Gherkin: ValidateMock
// ─────────────────────────────────────────────────────────────

// Scenario: ValidateMock accepts placeholder API keys
//
//	Given a config whose API keys are placeholders
//	When ValidateMock is called
//	Then nil error is returned
func TestValidateMock_AcceptsPlaceholderKeys(t *testing.T) {
	t.Parallel()

	cfg := mockConfig()
	cfg.LLM.APIKey = "<your-llm-key-here>"
	cfg.SearchEngine.TavilyAPIKey = "<your-tavily-key-here>"

	if err := cfg.ValidateMock(); err != nil {
		t.Fatalf("want nil, got: %v", err)
	}
}

// Scenario: ValidateMock accepts empty API keys
//
//	Given a config with empty API keys
//	When ValidateMock is called
//	Then nil error is returned
func TestValidateMock_AcceptsEmptyKeys(t *testing.T) {
	t.Parallel()

	cfg := mockConfig()
	cfg.LLM.APIKey = ""
	cfg.SearchEngine.TavilyAPIKey = ""

	if err := cfg.ValidateMock(); err != nil {
		t.Fatalf("want nil, got: %v", err)
	}
}

// Scenario: ValidateMock still rejects an empty TOPIC
//
//	Given a config with empty TOPIC
//	When ValidateMock is called
//	Then error mentions "TOPIC"
func TestValidateMock_EmptyTopic(t *testing.T) {
	t.Parallel()

	cfg := mockConfig()
	cfg.Research.Topic = ""

	err := cfg.ValidateMock()
	assertErrContains(t, err, "TOPIC")
}

// Scenario: ValidateMock still rejects empty directories
//
//	Given a config with empty RESULTS_DIRECTORY
//	When ValidateMock is called
//	Then error mentions "RESULTS_DIRECTORY"
func TestValidateMock_EmptyResultsDir(t *testing.T) {
	t.Parallel()

	cfg := mockConfig()
	cfg.Research.ResultsDirectory = ""

	err := cfg.ValidateMock()
	assertErrContains(t, err, "RESULTS_DIRECTORY")
}

// Scenario: ValidateMock still rejects zero iterations
//
//	Given a config with MAX_RESEARCHER_ITERATIONS = 0
//	When ValidateMock is called
//	Then error mentions "MAX_RESEARCHER_ITERATIONS"
func TestValidateMock_ZeroIterations(t *testing.T) {
	t.Parallel()

	cfg := mockConfig()
	cfg.Research.MaxResearcherIterations = 0

	err := cfg.ValidateMock()
	assertErrContains(t, err, "MAX_RESEARCHER_ITERATIONS")
}

// Scenario: ValidateMock still rejects a missing MODEL
//
//	Given a config with empty MODEL
//	When ValidateMock is called
//	Then error mentions "MODEL"
func TestValidateMock_MissingModel(t *testing.T) {
	t.Parallel()

	cfg := mockConfig()
	cfg.LLM.Model = ""

	err := cfg.ValidateMock()
	assertErrContains(t, err, "MODEL")
}

// mockConfig returns a valid config with non-secret fields populated.
func mockConfig() *config.Config {
	return &config.Config{
		LLM: config.LLMConfig{
			Model:   "gpt-4",
			BaseURL: "https://api.openai.com/v1",
			APIKey:  "sk-real",
		},
		SearchEngine: config.SearchEngineConfig{
			TavilyAPIKey: "tv-real",
		},
		Research: config.ResearchConfig{
			Topic:                    "AI research",
			MaxResearcherIterations:  5,
			MaxConcurrentResearchers: 3,
			ResultsDirectory:         "/tmp/r",
			ResultDirectory:          "/tmp/j",
		},
	}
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

func assertContains(t *testing.T, got, sub string) {
	t.Helper()
	if !strings.Contains(got, sub) {
		t.Errorf("want %q in %q", sub, got)
	}
}

func assertNotContains(t *testing.T, got, sub string) {
	t.Helper()
	if strings.Contains(got, sub) {
		t.Errorf("unexpected %q in %q", sub, got)
	}
}

func assertErrContains(t *testing.T, err error, sub string) {
	t.Helper()
	if err == nil {
		t.Fatalf("want error containing %q, got nil", sub)
	}
	if !strings.Contains(err.Error(), sub) {
		t.Fatalf("want error containing %q, got %q", sub, err)
	}
}
