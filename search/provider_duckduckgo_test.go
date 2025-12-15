package search

import (
	"testing"
)

func TestDuckDuckGoSearch(t *testing.T) {
	searcher := &DuckDuckGoSearcher{}
	results, err := searcher.Search("golang mcp server")
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	if len(results) == 0 {
		t.Log("Warning: No results found (could be rate limit or connectivity)")
	} else {
		t.Logf("Found %d results", len(results))
		for _, r := range results {
			if r.Title == "" {
				t.Error("Empty title in result")
			}
			if r.URL == "" {
				t.Error("Empty URL in result")
			}
		}
	}
}
