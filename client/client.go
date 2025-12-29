package client

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
)

// MCPClient handles communication with the MCP server
type MCPClient struct {
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	stdout  io.ReadCloser
	scanner *bufio.Scanner
	id      int
}

type jsonRPCRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      *int        `json:"id,omitempty"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

type jsonRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *int            `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   interface{}     `json:"error,omitempty"`
}

type CallToolResult struct {
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	IsError bool `json:"isError,omitempty"`
}

// NewClient starts the server process and initializes the client
func NewClient(serverPath string) (*MCPClient, error) {
	cmd := exec.Command(serverPath)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to get stdin pipe: %v", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to get stdout pipe: %v", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start server: %v", err)
	}

	scanner := bufio.NewScanner(stdout)
	const maxCapacity = 1024 * 1024 // 1MB buffer
	buf := make([]byte, maxCapacity)
	scanner.Buffer(buf, maxCapacity)

	client := &MCPClient{
		cmd:     cmd,
		stdin:   stdin,
		stdout:  stdout,
		scanner: scanner,
		id:      1,
	}

	if err := client.initialize(); err != nil {
		client.Close()
		return nil, err
	}

	return client, nil
}

func (c *MCPClient) Close() error {
	if c.cmd.Process != nil {
		return c.cmd.Process.Kill()
	}
	return nil
}

func (c *MCPClient) sendRequest(req interface{}) error {
	data, err := json.Marshal(req)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(c.stdin, "%s\n", data)
	return err
}

func (c *MCPClient) readResponse() (*jsonRPCResponse, error) {
	for c.scanner.Scan() {
		line := c.scanner.Text()
		if line == "" {
			continue
		}
		var resp jsonRPCResponse
		if err := json.Unmarshal([]byte(line), &resp); err != nil {
			// Skip non-JSON lines (logs)
			continue
		}
		// We only care about responses to our requests (ID matches)
		// but simple implementation just returns the next valid JSON for now
		return &resp, nil
	}
	if err := c.scanner.Err(); err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("EOF")
}

func (c *MCPClient) initialize() error {
	id := c.id
	c.id++

	initReq := jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      &id,
		Method:  "initialize",
		Params: map[string]interface{}{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]interface{}{},
			"clientInfo":      map[string]string{"name": "cli-client", "version": "1.0"},
		},
	}

	if err := c.sendRequest(initReq); err != nil {
		return err
	}

	resp, err := c.waitForResponse(id)
	if err != nil {
		return err
	}
	if resp.Error != nil {
		return fmt.Errorf("init error: %v", resp.Error)
	}

	// Send initialized notification
	return c.sendRequest(jsonRPCRequest{JSONRPC: "2.0", Method: "notifications/initialized"})
}

func (c *MCPClient) waitForResponse(id int) (*jsonRPCResponse, error) {
	// Simple polling loop since we are single threaded client
	// timeout := time.After(30 * time.Second)

	// Create channels for async reading would be better, but for CLI tool direct reading loop is simpler
	// However, since readResponse blocks on scan, we rely on the fact that server responds quickly
	// Proper implementation requires a separate reading goroutine.

	// Let's implement a simple direct read for now as we don't expect interleaving
	resp, err := c.readResponse()
	if err != nil {
		return nil, err
	}
	if resp.ID != nil && *resp.ID == id {
		return resp, nil
	}

	// If ID mismatch (e.g. log line interpreted as json or notification), try again?
	// For this simple CLI, we assume protocol order.
	return resp, nil
}

// CallTool invokes a tool on the server
func (c *MCPClient) CallTool(name string, args map[string]string) (string, error) {
	id := c.id
	c.id++

	req := jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      &id,
		Method:  "tools/call",
		Params: map[string]interface{}{
			"name":      name,
			"arguments": args,
		},
	}

	if err := c.sendRequest(req); err != nil {
		return "", err
	}

	resp, err := c.waitForResponse(id)
	if err != nil {
		return "", err
	}

	if resp.Error != nil {
		return "", fmt.Errorf("tool error: %v", resp.Error)
	}

	var res CallToolResult
	if err := json.Unmarshal(resp.Result, &res); err != nil {
		return "", fmt.Errorf("parse error: %v", err)
	}

	if len(res.Content) > 0 {
		return res.Content[0].Text, nil
	}
	return "", nil
}

// CallToolWithArgs invokes a tool with typed arguments
func (c *MCPClient) CallToolWithArgs(name string, args map[string]interface{}) (string, error) {
	id := c.id
	c.id++

	req := jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      &id,
		Method:  "tools/call",
		Params: map[string]interface{}{
			"name":      name,
			"arguments": args,
		},
	}

	if err := c.sendRequest(req); err != nil {
		return "", err
	}

	resp, err := c.waitForResponse(id)
	if err != nil {
		return "", err
	}

	if resp.Error != nil {
		return "", fmt.Errorf("tool error: %v", resp.Error)
	}

	var res CallToolResult
	if err := json.Unmarshal(resp.Result, &res); err != nil {
		return "", fmt.Errorf("parse error: %v", err)
	}

	if len(res.Content) > 0 {
		return res.Content[0].Text, nil
	}
	return "", nil
}
