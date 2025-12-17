package search

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

type DuckDuckGoSearcher struct{}

func (d *DuckDuckGoSearcher) Search(query string) ([]SearchResult, error) {
	requestUrl := fmt.Sprintf("https://html.duckduckgo.com/html/?q=%s", url.QueryEscape(query))

	req, err := http.NewRequest("GET", requestUrl, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.114 Safari/537.36")

	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("status code error: %d %s", resp.StatusCode, resp.Status)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, err
	}

	var results []SearchResult
	doc.Find(".result").Each(func(i int, s *goquery.Selection) {
		title := s.Find(".result__a").Text()
		snippet := s.Find(".result__snippet").Text()
		link, exists := s.Find(".result__a").Attr("href")

		if exists && strings.TrimSpace(title) != "" {
			decodedLink := cleanDuckDuckGoLink(link)
			results = append(results, SearchResult{
				Title:   strings.TrimSpace(title),
				URL:     decodedLink,
				Snippet: strings.TrimSpace(snippet),
				Source:  "duckduckgo",
			})
		}
	})

	return results, nil
}

func cleanDuckDuckGoLink(link string) string {
	u, err := url.Parse(link)
	if err != nil {
		return link
	}
	// DDG sometimes wraps links in /l/?uddg=...
	if strings.Contains(link, "duckduckgo.com/l/") {
		if q := u.Query(); q.Get("uddg") != "" {
			return q.Get("uddg")
		}
	}
	return link
}
