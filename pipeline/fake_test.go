package pipeline_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"DeepResearchTerminal/pipeline"
)

// ─────────────────────────────────────────────────────────────
// Gherkin: FakeSearcher.Search
// ─────────────────────────────────────────────────────────────

// Scenario: FakeSearcher returns the recorded fixture
//
//	Given a fixture file with two results
//	When Search is called
//	Then the response carries the fixture query and both results
func TestFakeSearcher_ReturnsFixture(t *testing.T) {
	t.Parallel()

	searcher := pipeline.NewFakeSearcher(writeFixture(t, fixtureJSON))

	resp, err := searcher.Search(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertEqStr(t, "query", resp.Query, "sample query")
	assertEqInt(t, "results", len(resp.Results), 2)
	assertEqStr(t, "results[0].title", resp.Results[0].Title, "First Result")
	assertEqStr(t, "results[1].url", resp.Results[1].URL, "https://example.com/two")
}

// Scenario: FakeSearcher fails fast when the fixture is missing
//
//	Given no fixture file at the configured path
//	When Search is called
//	Then the error mentions the fixture path
func TestFakeSearcher_MissingFixture(t *testing.T) {
	t.Parallel()

	missing := filepath.Join(t.TempDir(), "absent.json")
	searcher := pipeline.NewFakeSearcher(missing)

	_, err := searcher.Search(context.Background(), nil)

	if err == nil {
		t.Fatal("want error, got nil")
	}
	assertContains(t, err.Error(), missing)
	assertContains(t, err.Error(), "mock fixture")
}

// Scenario: FakeSearcher fails fast when the fixture is unparseable
//
//	Given a fixture file holding invalid JSON
//	When Search is called
//	Then the error mentions the fixture path and parsing
func TestFakeSearcher_UnparseableFixture(t *testing.T) {
	t.Parallel()

	searcher := pipeline.NewFakeSearcher(writeFixture(t, "{not json"))

	_, err := searcher.Search(context.Background(), nil)

	if err == nil {
		t.Fatal("want error, got nil")
	}
	assertContains(t, err.Error(), "parse")
}

// Scenario: FakeSearcher parses the repository fixture
//
//	Given the fixture shipped in example_data
//	When Search is called
//	Then a non-empty result list is returned
func TestFakeSearcher_RepoFixture(t *testing.T) {
	t.Parallel()

	if _, err := os.Stat(repoFixture); err != nil {
		t.Skipf("repo fixture unavailable: %v", err)
	}

	searcher := pipeline.NewFakeSearcher(repoFixture)

	resp, err := searcher.Search(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Results) == 0 {
		t.Fatal("want results in repo fixture")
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
