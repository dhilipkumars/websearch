package search

import (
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
			}
			// If error, we just skip that provider (best effort)
		}(p)
	}

	wg.Wait()
	return Aggregate(resultsList...)
}
