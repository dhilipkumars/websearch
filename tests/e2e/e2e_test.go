package e2e

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// JSON-RPC messages
type jsonRPCRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      *int        `json:"id,omitempty"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

type jsonRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int             `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"` // Delay parsing
	Error   *jsonRPCError   `json:"error,omitempty"`
}

type jsonRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Ensure the binary is built before running tests
func TestMain(m *testing.M) {
	// Build the binary
	cmd := exec.Command("go", "build", "-o", "../../bin/websearch_e2e", "../../main.go")
	if output, err := cmd.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to build binary: %v\nOutput: %s\n", err, output)
		os.Exit(1)
	}

	// Run tests
	code := m.Run()

	// Cleanup
	os.Remove("../../bin/websearch_e2e")
	os.Exit(code)
}

func TestMCPServerE2E(t *testing.T) {
	binaryPath, _ := filepath.Abs("../../bin/websearch_e2e")
	cmd := exec.Command(binaryPath)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("Failed to get stdin pipe: %v", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("Failed to get stdout pipe: %v", err)
	}

	if err := cmd.Start(); err != nil {
		t.Fatalf("Failed to start server: %v", err)
	}
	defer cmd.Process.Kill()

	scanner := bufio.NewScanner(stdout)
	const maxCapacity = 1024 * 1024 // 1MB
	buf := make([]byte, maxCapacity)
	scanner.Buffer(buf, maxCapacity)

	// Helper to send request
	sendRequest := func(req interface{}) {
		data, _ := json.Marshal(req)
		_, err := fmt.Fprintf(stdin, "%s\n", data)
		if err != nil {
			t.Fatalf("Failed to write to stdin: %v", err)
		}
	}

	// Helper to read next JSON response
	readResponse := func() *jsonRPCResponse {
		// Use a timeout
		done := make(chan *jsonRPCResponse)
		errChan := make(chan error)

		go func() {
			for scanner.Scan() {
				line := scanner.Text()
				t.Logf("Received: %s", line) // DEBUG LOG
				if strings.TrimSpace(line) == "" {
					continue
				}
				var resp jsonRPCResponse
				if err := json.Unmarshal([]byte(line), &resp); err != nil {
					// Might be a log line, ignore or log
					t.Logf("Ignored non-JSON line: %s", line)
					continue
				}
				done <- &resp
				return
			}
			if err := scanner.Err(); err != nil {
				errChan <- err
			} else {
				errChan <- fmt.Errorf("EOF")
			}
		}()

		select {
		case resp := <-done:
			return resp
		case err := <-errChan:
			t.Fatalf("Failed to read response: %v", err)
		case <-time.After(5 * time.Second):
			t.Fatalf("Timeout waiting for response")
		}
		return nil
	}

	// 1. Initialize
	id1 := 1
	initReq := jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      &id1,
		Method:  "initialize",
		Params: map[string]interface{}{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]interface{}{},
			"clientInfo":      map[string]string{"name": "test-client", "version": "1.0"},
		},
	}
	sendRequest(initReq)

	initResp := readResponse()
	if initResp.ID != 1 {
		t.Errorf("Expected ID 1, got %d", initResp.ID)
	}
	if initResp.Error != nil {
		t.Errorf("Init error: %v", initResp.Error)
	}

	// 2. Initialized Notification
	sendRequest(jsonRPCRequest{
		JSONRPC: "2.0",
		Method:  "notifications/initialized",
	})

	// 3. List Tools
	id2 := 2
	listReq := jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      &id2,
		Method:  "tools/list",
	}
	sendRequest(listReq)

	listResp := readResponse()
	if listResp.ID != 2 {
		t.Errorf("Expected ID 2, got %d", listResp.ID)
	}
	// Verify tool presence
	if !bytes.Contains(listResp.Result, []byte("search_internet")) {
		t.Errorf("Expected 'search_internet' tool in list response")
	}
	if !bytes.Contains(listResp.Result, []byte("Search the internet for a query.")) {
		t.Errorf("Expected updated description for search_internet")
	}

	// 4. Call Tool (Real Network Call)
	id3 := 3
	callReq := jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      &id3,
		Method:  "tools/call",
		Params: map[string]interface{}{
			"name": "search_internet",
			"arguments": map[string]string{
				"query": "golang mcp server",
			},
		},
	}
	sendRequest(callReq)

	callResp := readResponse()
	if callResp.ID != 3 {
		t.Errorf("Expected ID 3, got %d", callResp.ID)
	}
	if callResp.Error != nil {
		t.Fatalf("Call tool error: %v", callResp.Error)
	}

	// Basic content validation
	// Response structure: { content: [{ type: "text", text: "..." }] }
	type callResult struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	var res callResult
	if err := json.Unmarshal(callResp.Result, &res); err != nil {
		t.Fatalf("Failed to parse call result: %v", err)
	}

	if len(res.Content) == 0 {
		t.Errorf("Expected content in response")
	} else {
		text := res.Content[0].Text
		// Validate it is JSON
		if !json.Valid([]byte(text)) {
			t.Errorf("Expected result text to be valid JSON, got: %s", text)
		}
		// Expect some content related to the query, check generic "http" existence
		if !strings.Contains(text, "http") {
			t.Errorf("Expected result to contain links")
		}

		// Check for presence of at least one source (or just valid JSON structure)
		// We expect "source" field in the JSON
		if !strings.Contains(text, "\"source\"") {
			t.Errorf("Expected 'source' fields in result")
		}
	}

	// 5. Open Link Tool (Network Call)
	id4 := 4
	openReq := jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      &id4,
		Method:  "tools/call",
		Params: map[string]interface{}{
			"name": "open_the_link",
			"arguments": map[string]string{
				"url": "https://duckduckgo.com",
			},
		},
	}
	sendRequest(openReq)

	openResp := readResponse()
	if openResp == nil {
		t.Fatalf("Failed to get response for open_the_link")
	}
	if openResp.ID != 4 {
		t.Errorf("Expected ID 4, got %d", openResp.ID)
	}
	if openResp.Error != nil {
		t.Fatalf("Open link error: %v", openResp.Error)
	}

	var openRes callResult
	if err := json.Unmarshal(openResp.Result, &openRes); err != nil {
		t.Fatalf("Failed to parse open link result: %v", err)
	}
	if len(openRes.Content) > 0 {
		text := openRes.Content[0].Text
		if !json.Valid([]byte(text)) {
			t.Errorf("Expected open link result to be valid JSON")
		}
		// Expect some DDG specific content
		if !strings.Contains(text, "DuckDuckGo") {
			t.Errorf("Expected content to contain 'DuckDuckGo'")
		}
	} else {
		t.Errorf("Expected content for open_the_link")
	}
}

func TestScenario_LargestCountries(t *testing.T) {
	binaryPath, _ := filepath.Abs("../../bin/websearch_e2e")
	cmd := exec.Command(binaryPath)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("Failed to get stdin pipe: %v", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("Failed to get stdout pipe: %v", err)
	}

	if err := cmd.Start(); err != nil {
		t.Fatalf("Failed to start server: %v", err)
	}
	defer cmd.Process.Kill()

	scanner := bufio.NewScanner(stdout)
	const maxCapacity = 1024 * 1024 // 1MB
	buf := make([]byte, maxCapacity)
	scanner.Buffer(buf, maxCapacity)

	sendRequest := func(req interface{}) {
		data, _ := json.Marshal(req)
		t.Logf("Sending: %s", data)
		_, err := fmt.Fprintf(stdin, "%s\n", data)
		if err != nil {
			t.Fatalf("Failed to write to stdin: %v", err)
		}
	}

	readResponse := func() *jsonRPCResponse {
		done := make(chan *jsonRPCResponse)
		errChan := make(chan error)
		go func() {
			for scanner.Scan() {
				line := scanner.Text()
				t.Logf("Received: %s", line)
				if strings.TrimSpace(line) == "" {
					continue
				}
				var resp jsonRPCResponse
				if err := json.Unmarshal([]byte(line), &resp); err != nil {
					t.Logf("Ignored non-JSON line: %s", line)
					continue
				}
				done <- &resp
				return
			}
			if err := scanner.Err(); err != nil {
				errChan <- err
			} else {
				errChan <- fmt.Errorf("EOF")
			}
		}()
		select {
		case resp := <-done:
			return resp
		case err := <-errChan:
			t.Fatalf("Failed to read response: %v", err)
		case <-time.After(30 * time.Second):
			t.Fatalf("Timeout waiting for response")
		}
		return nil
	}

	// 1. Initialize
	id1 := 1
	initReq := jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      &id1,
		Method:  "initialize",
		Params: map[string]interface{}{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]interface{}{},
			"clientInfo":      map[string]string{"name": "test-client", "version": "1.0"},
		},
	}
	sendRequest(initReq)
	readResponse()

	sendRequest(jsonRPCRequest{JSONRPC: "2.0", Method: "notifications/initialized"})

	// 2. Search for countries
	t.Log("Searching for 'top 5 largest countries on the planet'...")
	id2 := 2
	searchReq := jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      &id2,
		Method:  "tools/call",
		Params: map[string]interface{}{
			"name": "search_internet",
			"arguments": map[string]string{
				"query": "top 5 largest countries on the planet",
			},
		},
	}
	sendRequest(searchReq)

	searchResp := readResponse()
	if searchResp.Error != nil {
		t.Fatalf("Search failed: %v", searchResp.Error)
	}

	// Parse Search Results
	type searchResultItem struct {
		Title string `json:"title"`
		URL   string `json:"url"`
	}
	type contentResp struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}

	var res contentResp
	if err := json.Unmarshal(searchResp.Result, &res); err != nil {
		t.Fatalf("Failed to parse search response: %v", err)
	}
	if len(res.Content) == 0 {
		t.Fatalf("No content in search response")
	}

	var searchResults []searchResultItem
	if err := json.Unmarshal([]byte(res.Content[0].Text), &searchResults); err != nil {
		t.Fatalf("Failed to parse search results JSON: %v. Raw text: %s", err, res.Content[0].Text)
	}

	if len(searchResults) < 2 {
		t.Fatalf("Expected at least 2 results, got %d", len(searchResults))
	}

	targetURL := searchResults[1].URL
	t.Logf("Second link is: %s", targetURL)

	// 3. Open the second link
	id3 := 3
	openReq := jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      &id3,
		Method:  "tools/call",
		Params: map[string]interface{}{
			"name": "open_the_link",
			"arguments": map[string]string{
				"url": targetURL,
			},
		},
	}
	sendRequest(openReq)

	openResp := readResponse()
	if openResp.Error != nil {
		t.Fatalf("Open link failed: %v", openResp.Error)
	}

	var openRes contentResp
	if err := json.Unmarshal(openResp.Result, &openRes); err != nil {
		t.Fatalf("Failed to parse open link response: %v", err)
	}
	if len(openRes.Content) == 0 {
		t.Fatalf("No content in open link response")
	}

	type pageContent struct {
		Content string `json:"content"`
	}
	var page pageContent
	if err := json.Unmarshal([]byte(openRes.Content[0].Text), &page); err != nil {
		t.Fatalf("Failed to parse page content JSON: %v", err)
	}

	words := strings.Fields(page.Content)
	count := 100
	if len(words) < count {
		count = len(words)
	}

	first100 := strings.Join(words[:count], " ")
	t.Logf("\n--- First %d Words from %s ---\n%s\n-----------------------------------", count, targetURL, first100)
}
