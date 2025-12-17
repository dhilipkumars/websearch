package search

import (
	"log"
	"sync"
)

// SearchAll queries all configured search engines concurrently and aggregates the results
func SearchAll(query string) []SearchResult {
	var resultsList [][]SearchResult
	var mu sync.Mutex
	var wg sync.WaitGroup

	providers := []Searcher{
		&DuckDuckGoSearcher{},
		&GoogleSearcher{},
		&BingSearcher{},
		&YahooSearcher{},
	}

	for _, p := range providers {
		wg.Add(1)
		go func(picker Searcher) {
			defer wg.Done()
			results, err := picker.Search(query)
			if err == nil && len(results) > 0 {
				mu.Lock()
				resultsList = append(resultsList, results)
				mu.Unlock()
			} else {
				// Log failure for debugging
				// Since we are running as an MCP server, stdout is reserved for JSON-RPC
				// We must log to stderr or the log file we set up in main.go
				// main.go sets log output to a file, so log.Printf is safe
				if err != nil {
					log.Printf("Provider failed: %v", err)
				} else {
					log.Printf("Provider returned 0 results")
				}
			}
		}(p)
	}

	wg.Wait()
	return Aggregate(resultsList...)
}
