package search

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

type YahooSearcher struct{}

func (y *YahooSearcher) Search(query string) ([]SearchResult, error) {
	// Yahoo search URL
	requestUrl := fmt.Sprintf("https://search.yahoo.com/search?p=%s", url.QueryEscape(query))

	req, err := http.NewRequest("GET", requestUrl, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")

	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("yahoo status code: %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, err
	}

	var results []SearchResult
	// Yahoo generic result container: div.algo
	doc.Find("div.algo").Each(func(i int, s *goquery.Selection) {
		titleElement := s.Find("h3.title a")
		title := titleElement.Text()
		href, exists := titleElement.Attr("href")
		if !exists {
			return
		}

		// Clean yahoo tracking links if necessary, usually they redirect or contain the real url
		// For simple scraping, we take the href. Sometimes it wraps in /r/ or similar.

		snippet := s.Find("div.compText").Text()
		if snippet == "" {
			snippet = s.Find("p.lh-16").Text()
		}

		results = append(results, SearchResult{
			Title:   strings.TrimSpace(title),
			URL:     href,
			Snippet: strings.TrimSpace(snippet),
			Source:  "yahoo",
		})
	})

	return results, nil
}
