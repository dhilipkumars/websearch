package search

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

type GoogleSearcher struct{}

func (g *GoogleSearcher) Search(query string) ([]SearchResult, error) {
	// Google search URL
	requestUrl := fmt.Sprintf("https://www.google.com/search?q=%s&num=15", url.QueryEscape(query))

	req, err := http.NewRequest("GET", requestUrl, nil)
	if err != nil {
		return nil, err
	}
	// User-Agent is critical for Google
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
		return nil, fmt.Errorf("google status code: %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, err
	}

	var results []SearchResult
	// Selectors for Google results often change, but generic structure is usually consistent
	// Common container: div.g
	// Selectors for Google results often change, but generic structure is usually consistent
	// Common container: div.g
	doc.Find("div.g").Each(func(i int, s *goquery.Selection) {
		link := s.Find("a").First()
		href, exists := link.Attr("href")
		if !exists || strings.HasPrefix(href, "/search") {
			return
		}

		title := s.Find("h3").Text()
		if title == "" {
			return
		}

		// Snippet usually in a span or div with specific classes, or just the text after the title
		// Generic fallback:
		snippet := s.Find("div[style*='-webkit-line-clamp']").Text()
		if snippet == "" {
			// Try finding generic span text that isn't the title or link
			snippet = s.Text()
			// This is dirty, scraping is dirty.
		}

		results = append(results, SearchResult{
			Title:   strings.TrimSpace(title),
			URL:     href,
			Snippet: strings.TrimSpace(snippet),
			Source:  "google",
		})
	})

	return results, nil
}
