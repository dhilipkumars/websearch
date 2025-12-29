package e2e

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOpenImageTool(t *testing.T) {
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
		case <-time.After(10 * time.Second):
			t.Fatalf("Timeout waiting for response")
		}
		return nil
	}

	// 1. Initialize
	id1 := 1
	sendRequest(jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      &id1,
		Method:  "initialize",
		Params: map[string]interface{}{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]interface{}{},
			"clientInfo":      map[string]string{"name": "test-client", "version": "1.0"},
		},
	})
	readResponse()
	sendRequest(jsonRPCRequest{JSONRPC: "2.0", Method: "notifications/initialized"})

	// 2. Validate Image (No Download)
	imageURL := "https://www.google.com/images/branding/googlelogo/1x/googlelogo_color_272x92dp.png"
	id2 := 2
	sendRequest(jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      &id2,
		Method:  "tools/call",
		Params: map[string]interface{}{
			"name": "open_image",
			"arguments": map[string]interface{}{
				"url":      imageURL,
				"download": false,
			},
		},
	})

	resp := readResponse()
	if resp.Error != nil {
		t.Fatalf("Validate image failed: %v", resp.Error)
	}

	type contentResp struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	var res contentResp
	if err := json.Unmarshal(resp.Result, &res); err != nil {
		t.Fatalf("Failed to parse result: %v", err)
	}
	if len(res.Content) == 0 {
		t.Fatalf("No content")
	}

	type imageMeta struct {
		URL         string `json:"url"`
		LocalPath   string `json:"local_path"`
		ContentType string `json:"content_type"`
		Size        int64  `json:"size"`
	}
	var meta imageMeta
	if err := json.Unmarshal([]byte(res.Content[0].Text), &meta); err != nil {
		t.Fatalf("Failed to parse meta JSON: %v", err)
	}

	if meta.ContentType != "image/png" {
		t.Errorf("Expected image/png, got %s", meta.ContentType)
	}
	if meta.LocalPath != "" {
		t.Errorf("Expected empty LocalPath, got %s", meta.LocalPath)
	}

	// 3. Download Image
	id3 := 3
	sendRequest(jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      &id3,
		Method:  "tools/call",
		Params: map[string]interface{}{
			"name": "open_image",
			"arguments": map[string]interface{}{
				"url":      imageURL,
				"download": true,
			},
		},
	})

	resp3 := readResponse()
	if resp3.Error != nil {
		t.Fatalf("Download image failed: %v", resp3.Error)
	}

	if err := json.Unmarshal(resp3.Result, &res); err != nil {
		t.Fatalf("Failed to parse result: %v", err)
	}
	if err := json.Unmarshal([]byte(res.Content[0].Text), &meta); err != nil {
		t.Fatalf("Failed to parse meta JSON: %v", err)
	}

	if meta.LocalPath == "" {
		t.Errorf("Expected LocalPath")
	} else {
		if _, err := os.Stat(meta.LocalPath); os.IsNotExist(err) {
			t.Errorf("File not found at %s", meta.LocalPath)
		} else {
			// Cleanup
			os.Remove(meta.LocalPath)
		}
	}
}
