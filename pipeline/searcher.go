package pipeline

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"DeepResearchTerminal/tools"
)

// Searcher performs a web search. Implemented by the real Tavily client and
// by FakeSearcher for mock runs.
type Searcher interface {
	Search(ctx context.Context, req *tools.TavilySearchRequest) (*tools.TavilySearchResponse, error)
}

// FakeSearcher answers searches from a recorded JSON fixture instead of the
// live API. The fixture path is fixed at construction.
type FakeSearcher struct {
	Path string
}

// NewFakeSearcher returns a FakeSearcher backed by the given fixture file.
func NewFakeSearcher(path string) *FakeSearcher {
	return &FakeSearcher{Path: path}
}

// Search returns the response recorded in the fixture. Fails fast when the
// fixture is missing or unparseable; there is no silent fallback.
func (f *FakeSearcher) Search(ctx context.Context, req *tools.TavilySearchRequest) (*tools.TavilySearchResponse, error) {
	data, err := os.ReadFile(f.Path)
	if err != nil {
		return nil, fmt.Errorf("mock fixture %q: read: %w", f.Path, err)
	}

	var resp tools.TavilySearchResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("mock fixture %q: parse: %w", f.Path, err)
	}

	return &resp, nil
}
