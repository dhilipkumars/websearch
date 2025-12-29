package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/dhilipkumars/websearch/fetch"
	"github.com/dhilipkumars/websearch/search"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	// Parse flags manually to avoid default flag behavior interfering if we want custom help
	if len(os.Args) > 1 {
		if os.Args[1] == "-h" || os.Args[1] == "--help" {
			fmt.Println("Web Search MCP Server")
			fmt.Println("Usage: websearch [options]")
			fmt.Println("\nThis server implements the Model Context Protocol (MCP) over Stdin/Stdout.")
			fmt.Println("It provides tools for searching the web and fetching URLs.")
			fmt.Println("\nTools:")
			fmt.Println("  1. search_internet(query): Search Google, Bing, Yahoo, DuckDuckGo.")
			fmt.Println("  2. open_the_link(url): Fetch web page content.")
			fmt.Println("  3. open_image(url, download): Validate and optionally download images.")
			fmt.Println("\nJSON-RPC Usage Examples:")
			fmt.Println("\n  Search:")
			fmt.Println(`  {
    "jsonrpc": "2.0",
    "id": 1,
    "method": "tools/call",
    "params": {
      "name": "search_internet",
      "arguments": {
        "query": "top 5 largest countries"
      }
    }
  }`)
			fmt.Println("\n  Open Link:")
			fmt.Println(`  {
    "jsonrpc": "2.0",
    "id": 2,
    "method": "tools/call",
    "params": {
      "name": "open_the_link",
      "arguments": {
        "url": "https://example.com"
      }
    }
  }`)
			fmt.Println("\n  Open Image:")
			fmt.Println(`  {
    "jsonrpc": "2.0",
    "id": 3,
    "method": "tools/call",
    "params": {
      "name": "open_image",
      "arguments": {
        "url": "https://example.com/image.jpg",
        "download": true
      }
    }
  }`)
			flag.PrintDefaults()
			return
		}
	}
	// Debug logging
	f, err := os.OpenFile("/tmp/mcp_websearch.log", os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err == nil {
		defer f.Close()
		log.SetOutput(f)
		log.Printf("Starting Web Search MCP Server...")
	}

	s := server.NewMCPServer(
		"Web Search MCP",
		"1.0.0",
	)

	searchTool := mcp.NewTool("search_internet",
		mcp.WithDescription("Search the internet for a query."),
		mcp.WithString("query", mcp.Required(), mcp.Description("The search query")),
	)

	openLinkTool := mcp.NewTool("open_the_link",
		mcp.WithDescription("Fetches the full content of a specific URL."),
		mcp.WithString("url", mcp.Required(), mcp.Description("The URL to open")),
	)

	openImageTool := mcp.NewTool("open_image",
		mcp.WithDescription("Validates and optionally downloads an image from a URL. Supported formats: JPEG, PNG, GIF, WEBP, SVG. Max size: 10MB."),
		mcp.WithString("url", mcp.Required(), mcp.Description("The URL of the image to process.")),
		mcp.WithBoolean("download", mcp.Description("If true, downloads the image to a local temporary file. Defaults to false.")),
	)

	s.AddTool(searchTool, searchHandler)
	s.AddTool(openLinkTool, openLinkHandler)
	s.AddTool(openImageTool, openImageHandler)

	// Start the STDIO server
	if err := server.ServeStdio(s); err != nil {
		log.Printf("Server error: %v", err)
	}
}

func searchHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, ok := request.Params.Arguments.(map[string]interface{})
	if !ok {
		return mcp.NewToolResultError("arguments are not a map"), nil
	}

	query, ok := args["query"].(string)
	if !ok {
		return mcp.NewToolResultError("query argument is required and must be a string"), nil
	}

	/*
		ddg := &search.DuckDuckGoSearcher{}
		results, err := ddg.Search(query)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Search failed: %v", err)), nil
		}
	*/

	// Use SearchAll for multi-provider support
	aggregated := search.SearchAll(query)

	// Return JSON
	jsonData, err := json.MarshalIndent(aggregated, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("JSON marshaling failed: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonData)), nil
}

func openLinkHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, ok := request.Params.Arguments.(map[string]interface{})
	if !ok {
		return mcp.NewToolResultError("arguments are not a map"), nil
	}

	urlStr, ok := args["url"].(string)
	if !ok {
		return mcp.NewToolResultError("url argument is required and must be a string"), nil
	}

	fetcher := fetch.NewFetcher()
	content, err := fetcher.Fetch(urlStr)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Fetch failed: %v", err)), nil
	}

	jsonData, err := json.MarshalIndent(content, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("JSON marshaling failed: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonData)), nil
}

func openImageHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, ok := request.Params.Arguments.(map[string]interface{})
	if !ok {
		return mcp.NewToolResultError("arguments are not a map"), nil
	}

	urlStr, ok := args["url"].(string)
	if !ok {
		return mcp.NewToolResultError("url argument is required and must be a string"), nil
	}

	download, _ := args["download"].(bool) // Defaults to false if missing or wrong type

	fetcher := fetch.NewFetcher()
	resource, err := fetcher.FetchImage(ctx, urlStr, download)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Fetch failed: %v", err)), nil
	}

	jsonData, err := json.MarshalIndent(resource, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("JSON marshaling failed: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonData)), nil
}