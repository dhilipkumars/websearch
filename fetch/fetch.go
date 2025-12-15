package fetch

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// WebPageContent represents the content of a fetched web page
type WebPageContent struct {
	URL     string            `json:"url"`
	Title   string            `json:"title"`
	Content string            `json:"content"` // Text content
	Meta    map[string]string `json:"meta"`
}

// Fetcher fetches and parses a URL
type Fetcher struct {
	Client *http.Client
}

// NewFetcher creates a new Fetcher with a default timeout
func NewFetcher() *Fetcher {
	return &Fetcher{
		Client: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

// Fetch retrieves the URL and returns the parsed content
func (f *Fetcher) Fetch(urlStr string) (*WebPageContent, error) {
	if urlStr == "" {
		return nil, errors.New("url cannot be empty")
	}

	req, err := http.NewRequest("GET", urlStr, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.114 Safari/537.36")

	resp, err := f.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, errors.New("failed to fetch page: " + resp.Status)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, err
	}

	title := strings.TrimSpace(doc.Find("title").Text())
	content := cleanContent(doc.Find("body").Text())

	meta := make(map[string]string)
	doc.Find("meta").Each(func(i int, s *goquery.Selection) {
		name, _ := s.Attr("name")
		property, _ := s.Attr("property")
		content, _ := s.Attr("content")

		key := name
		if key == "" {
			key = property
		}
		if key != "" && content != "" {
			meta[key] = content
		}
	})

	return &WebPageContent{
		URL:     urlStr,
		Title:   title,
		Content: content,
		Meta:    meta,
	}, nil
}

func cleanContent(text string) string {
	// Simple cleanup: remove excess whitespace
	// A more robust solution would involve traversing the DOM and skipping scripts/styles
	lines := strings.Split(text, "\n")
	var cleanLines []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			cleanLines = append(cleanLines, trimmed)
		}
	}
	return strings.Join(cleanLines, "\n")
}
