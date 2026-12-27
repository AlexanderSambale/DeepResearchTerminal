package pipeline_test

import (
	"os"
	"path/filepath"
)

// repoFixture is the recorded search response shipped with the repository.
const repoFixture = "../example_data/request.json"

// fixtureJSON is a minimal two-result search response for hermetic tests.
const fixtureJSON = `{
  "query": "sample query",
  "response_time": 1.5,
  "results": [
    {"title": "First Result", "url": "https://example.com/one", "content": "first body", "score": 0.9},
    {"title": "Second Result", "url": "https://example.com/two", "content": "second body", "score": 0.4}
  ]
}`

// writeFixture writes content to a temp file and returns its path.
func writeFixture(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fixture.json")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	return path
}

// readFixture writes nothing; it reads a path for comparison in assertions.
func readFixture(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	return string(data)
}