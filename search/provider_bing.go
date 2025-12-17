package search

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

type BingSearcher struct{}

func (b *BingSearcher) Search(query string) ([]SearchResult, error) {
	// Bing search URL
	requestUrl := fmt.Sprintf("https://www.bing.com/search?q=%s", url.QueryEscape(query))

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
		return nil, fmt.Errorf("bing status code: %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, err
	}

	// Bing generic result container: li.b_algo
	var results []SearchResult
	doc.Find("li.b_algo").Each(func(i int, s *goquery.Selection) {
		titleElement := s.Find("h2 a")
		title := titleElement.Text()
		href, exists := titleElement.Attr("href")
		if !exists {
			return
		}

		snippet := s.Find("div.b_caption p").Text()

		results = append(results, SearchResult{
			Title:   strings.TrimSpace(title),
			URL:     href,
			Snippet: strings.TrimSpace(snippet),
			Source:  "bing",
		})
	})

	return results, nil
}
