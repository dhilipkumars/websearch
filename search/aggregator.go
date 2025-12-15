package search

import (
	"strings"
)

// Aggregate Combine and deduplicate search results
func Aggregate(resultsList ...[]SearchResult) []SearchResult {
	seen := make(map[string]bool)
	var aggregated []SearchResult

	for _, results := range resultsList {
		for _, r := range results {
			if r.URL == "" {
				continue
			}
			// Normalize URL slightly (trim trailing slash)
			normalizedURL := strings.TrimRight(r.URL, "/")
			if seen[normalizedURL] {
				continue
			}
			seen[normalizedURL] = true
			aggregated = append(aggregated, r)
		}
	}
	return aggregated
}
