package pipeline_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"DeepResearchTerminal/config"
	"DeepResearchTerminal/pipeline"
	"DeepResearchTerminal/tools"
)

// ─────────────────────────────────────────────────────────────
// Gherkin: WriteConfigArtifact
// ─────────────────────────────────────────────────────────────

// Scenario: WriteConfigArtifact masks both API keys fully
//
//	Given a config with real API keys
//	When WriteConfigArtifact is called
//	Then config.toml shows "***" for both keys and no key material leaks
func TestWriteConfigArtifact_MasksKeys(t *testing.T) {
	t.Parallel()

	outDir := t.TempDir()
	cfg := validConfig()
	cfg.LLM.APIKey = "llm-secret-value"
	cfg.SearchEngine.TavilyAPIKey = "tvly-secret-value"

	if err := pipeline.WriteConfigArtifact(cfg, outDir); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content := readFile(t, filepath.Join(outDir, "config.toml"))
	assertContains(t, content, `API_KEY = "***"`)
	assertContains(t, content, `TAVILY_API_KEY = "***"`)
	assertNotContains(t, content, "llm-secret-value")
	assertNotContains(t, content, "tvly-secret-value")
}

// Scenario: WriteConfigArtifact renders non-secret fields verbatim
//
//	Given a config with topic, model and directories set
//	When WriteConfigArtifact is called
//	Then config.toml carries those values as TOML strings
func TestWriteConfigArtifact_RendersFields(t *testing.T) {
	t.Parallel()

	outDir := t.TempDir()
	cfg := validConfig()

	if err := pipeline.WriteConfigArtifact(cfg, outDir); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content := readFile(t, filepath.Join(outDir, "config.toml"))
	assertContains(t, content, "[llm]")
	assertContains(t, content, "[search_engine]")
	assertContains(t, content, "[research]")
	assertContains(t, content, `MODEL = "model"`)
	assertContains(t, content, `TOPIC = "AI research"`)
	assertContains(t, content, `RESULTS_DIRECTORY = "/tmp/r"`)
	assertContains(t, content, `RESULT_DIRECTORY = "/tmp/j"`)
	assertContains(t, content, "MAX_RESEARCHER_ITERATIONS = 5")
}

// Scenario: WriteConfigArtifact creates the output directory
//
//	Given an output directory that does not exist
//	When WriteConfigArtifact is called
//	Then config.toml is written and the directory exists
func TestWriteConfigArtifact_CreatesDirectory(t *testing.T) {
	t.Parallel()

	outDir := filepath.Join(t.TempDir(), "nested", "out")

	if err := pipeline.WriteConfigArtifact(validConfig(), outDir); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	info, err := os.Stat(filepath.Join(outDir, "config.toml"))
	if err != nil {
		t.Fatalf("config.toml not written: %v", err)
	}
	if info.Size() == 0 {
		t.Error("config.toml is empty")
	}
}

// ─────────────────────────────────────────────────────────────
// Gherkin: WriteSearchArtifact
// ─────────────────────────────────────────────────────────────

// Scenario: WriteSearchArtifact writes JSON equal to the fixture
//
//	Given a search response
//	When WriteSearchArtifact is called
//	Then search.json parses back to the same query and results
func TestWriteSearchArtifact_RoundTrips(t *testing.T) {
	t.Parallel()

	outDir := t.TempDir()
	resp := fixtureResponse(t)

	if err := pipeline.WriteSearchArtifact(resp, outDir); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var got tools.TavilySearchResponse
	if err := json.Unmarshal([]byte(readFile(t, filepath.Join(outDir, "search.json"))), &got); err != nil {
		t.Fatalf("search.json is not valid JSON: %v", err)
	}

	assertEqStr(t, "query", got.Query, "sample query")
	assertEqInt(t, "results", len(got.Results), 2)
	assertEqStr(t, "results[0].title", got.Results[0].Title, "First Result")
	assertEqStr(t, "results[0].content", got.Results[0].Content, "first body")
}

// Scenario: WriteSearchArtifact is pretty printed
//
//	Given a search response with results
//	When WriteSearchArtifact is called
//	Then search.json is indented across multiple lines
func TestWriteSearchArtifact_PrettyPrinted(t *testing.T) {
	t.Parallel()

	outDir := t.TempDir()

	if err := pipeline.WriteSearchArtifact(fixtureResponse(t), outDir); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertContains(t, readFile(t, filepath.Join(outDir, "search.json")), "\n  \"results\"")
}

// Scenario: WriteSearchArtifact rejects a nil response
//
//	Given a nil search response
//	When WriteSearchArtifact is called
//	Then an error is returned
func TestWriteSearchArtifact_NilResponse(t *testing.T) {
	t.Parallel()

	err := pipeline.WriteSearchArtifact(nil, t.TempDir())

	if err == nil {
		t.Fatal("want error, got nil")
	}
}

// ─────────────────────────────────────────────────────────────
// Helpers
// ─────────────────────────────────────────────────────────────

// validConfig returns a config with all required fields populated.
func validConfig() *config.Config {
	return &config.Config{
		LLM: config.LLMConfig{
			Model:   "model",
			BaseURL: "https://base.url",
			APIKey:  "llm-key",
		},
		SearchEngine: config.SearchEngineConfig{
			TavilyAPIKey: "tavily-key",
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

// fixtureResponse parses fixtureJSON into a search response.
func fixtureResponse(t *testing.T) *tools.TavilySearchResponse {
	t.Helper()

	var resp tools.TavilySearchResponse
	if err := json.Unmarshal([]byte(fixtureJSON), &resp); err != nil {
		t.Fatalf("fixture is not valid JSON: %v", err)
	}
	return &resp
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %q: %v", path, err)
	}
	return string(data)
}

func assertNotContains(t *testing.T, got, sub string) {
	t.Helper()
	if strings.Contains(got, sub) {
		t.Errorf("unexpected %q in %q", sub, got)
	}
}
