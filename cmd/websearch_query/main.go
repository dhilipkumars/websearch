package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/dhilipkumars/websearch/client"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: websearch_query <query>")
		os.Exit(1)
	}
	query := os.Args[1]

	// Find the websearch binary
	// Assuming it is next to this binary or in PATH, or we look in typical build location
	// For simplicity, let's look for "websearch" in the same directory, or fallback to PATH

	serverPath := "websearch" // Default to PATH

	// Check local bin directory relative to executable
	ex, err := os.Executable()
	if err == nil {
		dir := filepath.Dir(ex)
		localPath := filepath.Join(dir, "websearch")
		if _, err := os.Stat(localPath); err == nil {
			serverPath = localPath
		}
	}

	// Try to look up path
	if _, err := exec.LookPath(serverPath); err != nil {
		// As a fallback for dev environment, try ../../bin/websearch
		if _, err := os.Stat("../../bin/websearch"); err == nil {
			serverPath = "../../bin/websearch"
		} else if _, err := os.Stat("bin/websearch"); err == nil {
			serverPath = "bin/websearch"
		}
	}

	c, err := client.NewClient(serverPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting to server: %v\n", err)
		os.Exit(1)
	}
	defer c.Close()

	result, err := c.CallTool("search_internet", map[string]string{"query": query})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error calling tool: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(result)
}
