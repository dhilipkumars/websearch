package search

// SearchResult represents a single search result
type SearchResult struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Snippet string `json:"snippet"`
	Source  string `json:"source"` // e.g., "duckduckgo", "google"
}

// Searcher is the interface that all search engines must implement
type Searcher interface {
	Search(query string) ([]SearchResult, error)
}
