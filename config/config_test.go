package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"DeepResearchTerminal/config"
)

// writeTempConfig creates a temp toml file, returns its path. Caller owns cleanup.
func writeTempConfig(t *testing.T, toml string) string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "test.toml")
	if err := os.WriteFile(p, []byte(toml), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	return p
}

// ─────────────────────────────────────────────────────────────
// Gherkin: LoadConfig (LLM + Search Engine)
// ─────────────────────────────────────────────────────────────

// Scenario: LoadConfig returns error for missing file
//
//	Given no config file at the supplied path
//	When LoadConfig is called
//	Then error is returned
func TestLoadConfig_MissingFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "nonexistent.toml")
	_, err := config.LoadConfig(path)

	if err == nil {
		t.Fatal("want error, got nil")
	}
	if !strings.Contains(err.Error(), "failed to read config file") {
		t.Fatalf("error message: %q", err)
	}
}

// Scenario: LoadConfig returns error for invalid TOML
//
//	Given an invalid TOML config file
//	When LoadConfig is called
//	Then error is returned
func TestLoadConfig_InvalidToml(t *testing.T) {
	t.Parallel()

	toml := `= invalid toml {{{`
	path := writeTempConfig(t, toml)
	_, err := config.LoadConfig(path)

	if err == nil {
		t.Fatal("want error, got nil")
	}
}

// Scenario: LoadConfig loads valid config with LLM and search_engine
//
//	Given a valid TOML config with llm and search_engine sections
//	When LoadConfig is called
//	Then populated Config is returned with correct fields
func TestLoadConfig_ValidToml(t *testing.T) {
	t.Parallel()

	toml := `
[llm]
MODEL = "gpt-4"
BASE_URL = "https://api.openai.com/v1"
API_KEY = "sk-abc123def456"

[search_engine]
TAVILY_API_KEY = "tv-sk-xyz789"
`
	path := writeTempConfig(t, toml)

	cfg, err := config.LoadConfig(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertEqStr(t, "LLM.Model", cfg.LLM.Model, "gpt-4")
	assertEqStr(t, "LLM.BaseURL", cfg.LLM.BaseURL, "https://api.openai.com/v1")
	assertEqStr(t, "LLM.APIKey", cfg.LLM.APIKey, "sk-abc123def456")
	assertEqStr(t, "SearchEngine.TavilyAPIKey", cfg.SearchEngine.TavilyAPIKey, "tv-sk-xyz789")
}

// Scenario: LoadConfig handles empty values without panic
//
//	Given a valid TOML config with empty values
//	When LoadConfig is called
//	Then fields are empty strings (no panic)
func TestLoadConfig_EmptyValues(t *testing.T) {
	t.Parallel()

	toml := `
[llm]
MODEL = ""
BASE_URL = ""
API_KEY = ""

[search_engine]
TAVILY_API_KEY = ""
`
	path := writeTempConfig(t, toml)

	cfg, err := config.LoadConfig(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertEqStr(t, "LLM.Model", cfg.LLM.Model, "")
	assertEqStr(t, "LLM.BaseURL", cfg.LLM.BaseURL, "")
	assertEqStr(t, "LLM.APIKey", cfg.LLM.APIKey, "")
	assertEqStr(t, "SearchEngine.TavilyAPIKey", cfg.SearchEngine.TavilyAPIKey, "")
}

// ─────────────────────────────────────────────────────────────
// Gherkin: LoadResearch
// ─────────────────────────────────────────────────────────────

// Scenario: LoadResearch returns error for missing file
//
//	Given no research file at the supplied path
//	When LoadResearch is called
//	Then error is returned
func TestLoadResearch_MissingFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "nonexistent.toml")
	_, err := config.LoadResearch(path)

	if err == nil {
		t.Fatal("want error, got nil")
	}
	if !strings.Contains(err.Error(), "failed to read research file") {
		t.Fatalf("error message: %q", err)
	}
}

// Scenario: LoadResearch loads valid research config
//
//	Given a valid TOML config with research section
//	When LoadResearch is called
//	Then populated ResearchConfig is returned with correct fields
func TestLoadResearch_ValidToml(t *testing.T) {
	t.Parallel()

	toml := `
[research]
TOPIC = "AI research"
MAX_RESEARCHER_ITERATIONS = 15
MAX_CONCURRENT_RESEARCHERS = 3
RESULTS_DIRECTORY = "/tmp/results"
`
	path := writeTempConfig(t, toml)

	rc, err := config.LoadResearch(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertEqStr(t, "Research.Topic", rc.Topic, "AI research")
	assertEqInt(t, "Research.MaxResearcherIterations", rc.MaxResearcherIterations, 15)
	assertEqInt(t, "Research.MaxConcurrentResearchers", rc.MaxConcurrentResearchers, 3)
	assertEqStr(t, "Research.ResultsDirectory", rc.ResultsDirectory, "/tmp/results")
}

// Scenario: LoadResearch handles empty values
//
//	Given a valid TOML config with empty research values
//	When LoadResearch is called
//	Then fields are empty/zero (no panic)
func TestLoadResearch_EmptyValues(t *testing.T) {
	t.Parallel()

	toml := `
[research]
TOPIC = ""
MAX_RESEARCHER_ITERATIONS = 0
MAX_CONCURRENT_RESEARCHERS = 0
RESULTS_DIRECTORY = ""
`
	path := writeTempConfig(t, toml)

	rc, err := config.LoadResearch(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertEqStr(t, "Research.Topic", rc.Topic, "")
	assertEqInt(t, "Research.MaxResearcherIterations", rc.MaxResearcherIterations, 0)
	assertEqInt(t, "Research.MaxConcurrentResearchers", rc.MaxConcurrentResearchers, 0)
	assertEqStr(t, "Research.ResultsDirectory", rc.ResultsDirectory, "")
}

// Scenario: LoadResearch reads example_data/research.toml
//
//  Given the example_data/research.toml file on disk
//  When LoadResearch is called with that path
//  Then ResearchConfig matches the file's content
func TestLoadResearch_FromExampleFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join("..", "example_data", "research.toml")

	rc, err := config.LoadResearch(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertContains(t, rc.Topic, "Write a paper")
	assertContains(t, rc.Topic, "interpersonal")
	assertContains(t, rc.Topic, "relations")
	assertEqInt(t, "Research.MaxResearcherIterations", rc.MaxResearcherIterations, 15)
	assertEqInt(t, "Research.MaxConcurrentResearchers", rc.MaxConcurrentResearchers, 3)
	assertEqStr(t, "Research.ResultsDirectory", rc.ResultsDirectory, "./results")
}

// ─────────────────────────────────────────────────────────────
// Gherkin: Validate (Config)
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
	}

	err := cfg.Validate()
	assertErrContains(t, err, "TAVILY_API_KEY")
}

// ─────────────────────────────────────────────────────────────
// Gherkin: ValidateResearch
// ─────────────────────────────────────────────────────────────

// Scenario: ValidateResearch passes for complete research config
//
//	Given a ResearchConfig with all required valid fields
//	When ValidateResearch is called
//	Then nil error is returned
func TestValidateResearch_Pass(t *testing.T) {
	t.Parallel()

	rc := &config.ResearchConfig{
		Topic:                     "AI research",
		MaxResearcherIterations:   15,
		MaxConcurrentResearchers: 3,
		ResultsDirectory:          "/tmp/results",
	}

	err := rc.Validate()
	if err != nil {
		t.Fatalf("want nil, got: %v", err)
	}
}

// Scenario: ValidateResearch fails when TOPIC is empty
//
//	Given a ResearchConfig with empty TOPIC
//	When ValidateResearch is called
//	Then error mentions "TOPIC"
func TestValidateResearch_EmptyTopic(t *testing.T) {
	t.Parallel()

	rc := &config.ResearchConfig{
		Topic:                     "",
		MaxResearcherIterations:   15,
		MaxConcurrentResearchers: 3,
		ResultsDirectory:          "/tmp/results",
	}

	err := rc.Validate()
	assertErrContains(t, err, "TOPIC")
}

// Scenario: ValidateResearch fails when MAX_RESEARCHER_ITERATIONS is zero
//
//	Given a ResearchConfig with MAX_RESEARCHER_ITERATIONS = 0
//	When ValidateResearch is called
//	Then error mentions "MAX_RESEARCHER_ITERATIONS"
func TestValidateResearch_ZeroMaxIterations(t *testing.T) {
	t.Parallel()

	rc := &config.ResearchConfig{
		Topic:                     "AI research",
		MaxResearcherIterations:   0,
		MaxConcurrentResearchers: 3,
		ResultsDirectory:          "/tmp/results",
	}

	err := rc.Validate()
	assertErrContains(t, err, "MAX_RESEARCHER_ITERATIONS")
}

// Scenario: ValidateResearch fails when MAX_RESEARCHER_ITERATIONS is negative
//
//	Given a ResearchConfig with MAX_RESEARCHER_ITERATIONS = -1
//	When ValidateResearch is called
//	Then error mentions "MAX_RESEARCHER_ITERATIONS"
func TestValidateResearch_NegativeMaxIterations(t *testing.T) {
	t.Parallel()

	rc := &config.ResearchConfig{
		Topic:                     "AI research",
		MaxResearcherIterations:   -1,
		MaxConcurrentResearchers: 3,
		ResultsDirectory:          "/tmp/results",
	}

	err := rc.Validate()
	assertErrContains(t, err, "MAX_RESEARCHER_ITERATIONS")
}

// Scenario: ValidateResearch fails when MAX_CONCURRENT_RESEARCHERS is zero
//
//	Given a ResearchConfig with MAX_CONCURRENT_RESEARCHERS = 0
//	When ValidateResearch is called
//	Then error mentions "MAX_CONCURRENT_RESEARCHERS"
func TestValidateResearch_ZeroMaxConcurrent(t *testing.T) {
	t.Parallel()

	rc := &config.ResearchConfig{
		Topic:                     "AI research",
		MaxResearcherIterations:   15,
		MaxConcurrentResearchers: 0,
		ResultsDirectory:          "/tmp/results",
	}

	err := rc.Validate()
	assertErrContains(t, err, "MAX_CONCURRENT_RESEARCHERS")
}

// Scenario: ValidateResearch fails when RESULTS_DIRECTORY is empty
//
//	Given a ResearchConfig with empty RESULTS_DIRECTORY
//	When ValidateResearch is called
//	Then error mentions "RESULTS_DIRECTORY"
func TestValidateResearch_EmptyResultsDir(t *testing.T) {
	t.Parallel()

	rc := &config.ResearchConfig{
		Topic:                     "AI research",
		MaxResearcherIterations:   15,
		MaxConcurrentResearchers: 3,
		ResultsDirectory:          "",
	}

	err := rc.Validate()
	assertErrContains(t, err, "RESULTS_DIRECTORY")
}

// ─────────────────────────────────────────────────────────────
// Gherkin: String
// ─────────────────────────────────────────────────────────────

// Scenario: String masks API keys
//
//	Given a Config with valid API keys
//	When String() is called
//	Then output contains masked keys
func TestString_MaskAPIKeys(t *testing.T) {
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
	}

	out := cfg.String()
	assertContains(t, out, "sk-a...f456")
	assertContains(t, out, "tv-s...z789")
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
	}

	out := cfg.String()
	labels := []string{
		"Configuration:", "LLM:", "Model:", "Base URL:", "API Key:",
		"Search Engine:", "Tavily API Key:",
	}
	for _, label := range labels {
		if !strings.Contains(out, label) {
			t.Errorf("missing label %q", label)
		}
	}
}

// Scenario: ResearchString includes all research fields
//
//	Given a ResearchConfig with all fields populated
//	When String() is called
//	Then output includes every research field
func TestResearchString_AllFields(t *testing.T) {
	t.Parallel()

	rc := &config.ResearchConfig{
		Topic:                     "AI research",
		MaxResearcherIterations:   15,
		MaxConcurrentResearchers: 3,
		ResultsDirectory:          "/tmp/results",
	}

	out := rc.String()
	labels := []string{
		"Research:", "Topic:", "Max Researcher Iterations:",
		"Max Concurrent Researchers:", "Results Directory:",
	}
	for _, label := range labels {
		if !strings.Contains(out, label) {
			t.Errorf("missing label %q", label)
		}
	}
}

// ─────────────────────────────────────────────────────────────
// Gherkin: ResolveConfigPath
// ─────────────────────────────────────────────────────────────

// Scenario: ResolveConfigPath returns empty when env var is not set
//
//	Given DEEP_RESEARCH_CONFIG env var is not set
//	When ResolveConfigPath is called
//	Then empty string is returned
func TestResolveConfigPath_Empty(t *testing.T) {
	t.Parallel()

	// Ensure env var is not set
	os.Unsetenv("DEEP_RESEARCH_CONFIG")
	path := config.ResolveConfigPath()

	if path != "" {
		t.Fatalf("want empty, got %q", path)
	}
}

// Scenario: ResolveConfigPath returns env var value when set
//
//	Given DEEP_RESEARCH_CONFIG env var is set
//	When ResolveConfigPath is called
//	Then env var value is returned
func TestResolveConfigPath_WithEnvVar(t *testing.T) {
	t.Parallel()

	os.Setenv("DEEP_RESEARCH_CONFIG", "/tmp/test-config.toml")
	defer os.Unsetenv("DEEP_RESEARCH_CONFIG")

	path := config.ResolveConfigPath()

	if path != "/tmp/test-config.toml" {
		t.Fatalf("want /tmp/test-config.toml, got %q", path)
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
