package pipeline_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"DeepResearchTerminal/pipeline"
	"DeepResearchTerminal/tools"
)

// ─────────────────────────────────────────────────────────────
// Gherkin: Run
// ─────────────────────────────────────────────────────────────

// Scenario: Run produces all artifact kinds
//
//	Given a config and a fake searcher backed by a fixture
//	When Run is called with a temp output directory
//	Then config.toml, search.json and one markdown file per result exist
func TestRun_WritesAllArtifacts(t *testing.T) {
	t.Parallel()

	outDir := t.TempDir()
	searcher := pipeline.NewFakeSearcher(writeFixture(t, fixtureJSON))

	if err := pipeline.Run(context.Background(), validConfig(), outDir, searcher); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertFileExists(t, filepath.Join(outDir, "config.toml"))
	assertFileExists(t, filepath.Join(outDir, "search.json"))
	assertFileExists(t, filepath.Join(outDir, "First Result.md"))
	assertFileExists(t, filepath.Join(outDir, "Second Result.md"))
}

// Scenario: Run writes the search response verbatim into search.json
//
//	Given a fake searcher backed by a fixture
//	When Run is called
//	Then search.json parses back to the fixture query and results
func TestRun_SearchArtifactMatchesFixture(t *testing.T) {
	t.Parallel()

	outDir := t.TempDir()
	searcher := pipeline.NewFakeSearcher(writeFixture(t, fixtureJSON))

	if err := pipeline.Run(context.Background(), validConfig(), outDir, searcher); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var got tools.TavilySearchResponse
	if err := json.Unmarshal([]byte(readFile(t, filepath.Join(outDir, "search.json"))), &got); err != nil {
		t.Fatalf("search.json is not valid JSON: %v", err)
	}

	assertEqStr(t, "query", got.Query, "sample query")
	assertEqInt(t, "results", len(got.Results), 2)
}

// Scenario: Run masks API keys in the config artifact
//
//	Given a config with real API keys
//	When Run is called
//	Then config.toml shows "***" for both keys
func TestRun_MasksKeysInConfigArtifact(t *testing.T) {
	t.Parallel()

	outDir := t.TempDir()
	cfg := validConfig()
	cfg.LLM.APIKey = "llm-secret-value"
	cfg.SearchEngine.TavilyAPIKey = "tvly-secret-value"
	searcher := pipeline.NewFakeSearcher(writeFixture(t, fixtureJSON))

	if err := pipeline.Run(context.Background(), cfg, outDir, searcher); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content := readFile(t, filepath.Join(outDir, "config.toml"))
	assertContains(t, content, `API_KEY = "***"`)
	assertNotContains(t, content, "secret-value")
}

// Scenario: Run writes result markdown with frontmatter and body
//
//	Given a fake searcher backed by a fixture
//	When Run is called
//	Then each markdown file carries the title as h1 and the content body
func TestRun_ResultMarkdownShape(t *testing.T) {
	t.Parallel()

	outDir := t.TempDir()
	searcher := pipeline.NewFakeSearcher(writeFixture(t, fixtureJSON))

	if err := pipeline.Run(context.Background(), validConfig(), outDir, searcher); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content := readFile(t, filepath.Join(outDir, "First Result.md"))
	assertContains(t, content, "# First Result")
	assertContains(t, content, "first body")
	assertContains(t, content, "https://example.com/one")
}

// Scenario: Run propagates a searcher failure
//
//	Given a searcher that fails
//	When Run is called
//	Then Run returns a wrapped error
func TestRun_SearcherError(t *testing.T) {
	t.Parallel()

	err := pipeline.Run(context.Background(), validConfig(), t.TempDir(), failingSearcher{})

	if err == nil {
		t.Fatal("want error, got nil")
	}
	assertContains(t, err.Error(), "search")
}

// ─────────────────────────────────────────────────────────────
// Helpers
// ─────────────────────────────────────────────────────────────

// failingSearcher always fails, standing in for a broken API client.
type failingSearcher struct{}

func (failingSearcher) Search(context.Context, *tools.TavilySearchRequest) (*tools.TavilySearchResponse, error) {
	return nil, errors.New("api down")
}

func assertFileExists(t *testing.T, path string) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("missing artifact %q: %v", path, err)
	}
	if info.Size() == 0 {
		t.Errorf("artifact %q is empty", path)
	}
}
