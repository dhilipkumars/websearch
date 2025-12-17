package suite

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dhilipkumars/websearch/client"
)

// Helper to start the server
func startServer(t *testing.T) *client.MCPClient {
	// Build the server first to ensure it's fresh
	cmd := exec.Command("go", "build", "-o", "../../bin/websearch", "../../main.go")
	if err := cmd.Run(); err != nil {
		t.Fatalf("Failed to build server: %v", err)
	}

	serverPath := "../../bin/websearch"
	absPath, _ := filepath.Abs(serverPath)

	c, err := client.NewClient(absPath)
	if err != nil {
		t.Fatalf("Failed to start client: %v", err)
	}
	return c
}

func TestWeatherSearch(t *testing.T) {
	c := startServer(t)
	defer c.Close()

	cities := []string{"New York", "San Francisco", "Chicago", "Miami", "Austin"}

	for _, city := range cities {
		t.Run("Weather_"+city, func(t *testing.T) {
			query := fmt.Sprintf("weather in %s", city)
			fmt.Printf("Searching: %s\n", query)

			res, err := c.CallTool("search_internet", map[string]string{"query": query})
			if err != nil {
				t.Fatalf("Failed to search: %v", err)
			}

			if res == "" {
				t.Logf("Empty result for %s", city)
				return
			}

			// Validate basic JSON structure
			var results []map[string]interface{}
			if err := json.Unmarshal([]byte(res), &results); err != nil {
				t.Errorf("Invalid JSON: %v", err)
			}
			if len(results) == 0 {
				t.Logf("Warning: 0 results found for %s (upstream blocking?)", city)
			} else {
				t.Logf("Found %d results for %s", len(results), city)
			}
			time.Sleep(2 * time.Second)
		})
	}
}

func TestPhilosophers(t *testing.T) {
	c := startServer(t)
	defer c.Close()

	philosophers := []string{"Socrates", "Plato", "Aristotle", "Pythagoras", "Epicurus"}

	for _, name := range philosophers {
		t.Run("Philosopher_"+name, func(t *testing.T) {
			// 1. Search
			query := fmt.Sprintf("%s greek philosopher", name)
			fmt.Printf("Searching: %s\n", query)

			res, err := c.CallTool("search_internet", map[string]string{"query": query})
			if err != nil {
				t.Fatalf("Failed to search: %v", err)
			}

			var results []map[string]interface{}
			if err := json.Unmarshal([]byte(res), &results); err != nil {
				t.Fatalf("Invalid JSON search result: %v", err)
			}

			if len(results) == 0 {
				t.Logf("No results found for %s - skipping open link", name)
				return
			}

			// 2. Pick top link (preferably wikipedia)
			var targetURL string
			for _, r := range results {
				u := r["url"].(string)
				if strings.Contains(u, "wikipedia.org") {
					targetURL = u
					break
				}
			}
			// Fallback if no wikipedia found
			if targetURL == "" {
				targetURL = results[0]["url"].(string)
			}

			fmt.Printf("Opening: %s\n", targetURL)

			// 3. Open Link
			pageContent, err := c.CallTool("open_the_link", map[string]string{"url": targetURL})
			if err != nil {
				t.Fatalf("Failed to open link %s: %v", targetURL, err)
			}

			// Validation
			var page map[string]interface{}
			if err := json.Unmarshal([]byte(pageContent), &page); err != nil {
				t.Fatalf("Invalid JSON page content: %v", err)
			}

			if page["content"] == "" {
				t.Errorf("Page content empty for %s", targetURL)
			} else {
				content := page["content"].(string)
				excerpt := content
				if len(excerpt) > 100 {
					excerpt = excerpt[:100]
				}
				t.Logf("Read content (%d bytes): %s...", len(content), excerpt)
			}
			time.Sleep(2 * time.Second)
		})
	}
}
