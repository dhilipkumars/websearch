package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/dhilipkumars/websearch/client"
)

func main() {
	downloadPtr := flag.Bool("download", false, "Download the image to local cache")
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		fmt.Println("Usage: websearch_open_image [--download] <url>")
		os.Exit(1)
	}
	url := args[0]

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

	toolArgs := map[string]interface{}{
		"url":      url,
		"download": *downloadPtr,
	}

	result, err := c.CallToolWithArgs("open_image", toolArgs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error calling tool: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(result)
}
