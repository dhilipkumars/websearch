# Master Project Prompt: Web Search MCP Server

This document serves as the **Single Source of Truth** for the `websearch` project. It contains all necessary context, architectural decisions, and implementation details required to recreate or extend this project using an LLM.

---

## 1. Project Overview

**Project Name**: Web Search MCP Server
**Language**: Go (v1.25.5+)
**Description**: A Model Context Protocol (MCP) server that provides web search and content fetching capabilities to LLMs. It operates over Stdin/Stdout and integrates with MCP clients (like LM Studio or Claude Desktop).

### Core Features
1.  **Search Internet**: Aggregates search results from multiple providers (DuckDuckGo, Google, Bing, Yahoo).
2.  **Open Link**: Fetches and parses the content of a specific URL, returning clean text and metadata.
3.  **Privacy**: DuckDuckGo is used as a primary no-API-key provider.
4.  **Deduplication**: Filters duplicate URLs from aggregated search results.

---

## 2. Technology Stack

-   **Language**: Go `1.25.5`
-   **Core Library**: `github.com/mark3labs/mcp-go` (MCP SDK for Go)
-   **HTML Parsing**: `github.com/PuerkitoBio/goquery` (jQuery-like DOM manipulation)
-   **Build System**: `make`

---

## 3. Project Structure

The project follows a standard Go CLI layout:

```text
.
├── bin/                    # Compiled binaries (gitignore)
├── cmd/                    # Standalone CLI tools
│   ├── websearch_query/    # Tool to test search manually
│   └── websearch_open_link/# Tool to test fetching manually
├── fetch/                  # Content fetching logic
│   └── fetch.go
├── search/                 # Search engine logic
│   ├── search.go           # Interfaces & Models
│   ├── provider_*.go       # Implementations (ddg, google, etc.)
│   ├── aggregator.go       # Result aggregation & deduplication
│   └── coordinator.go      # Manages the search process
├── tests/                  # Integration/E2E tests
├── main.go                 # Entry point (MCP Server)
├── Makefile                # Build commands
├── go.mod                  # Dependencies
└── README.md               # User documentation
```

---

## 4. Implementation Details

### 4.1. Entry Point (`main.go`)
-   **Protocol**: Implements MCP over Stdin/Stdout.
-   **Logging**: writes debug logs to `/tmp/mcp_websearch.log` (since stdout is used for protocol).
-   **Tools Registered**:
    1.  `search_internet`: Takes `query` (string).
    2.  `open_the_link`: Takes `url` (string).
-   **Handlers**:
    -   `searchHandler`: Calls `search.SearchAll`.
    -   `openLinkHandler`: Uses `fetch.Fetcher`.

### 4.2. Search Package (`search/`)
**Interface**:
```go
type Searcher interface {
    Search(query string) ([]SearchResult, error)
}
```

**Result Model**:
```go
type SearchResult struct {
    Title   string `json:"title"`
    URL     string `json:"url"`
    Snippet string `json:"snippet"`
    Source  string `json:"source"`
}
```

**DuckDuckGo Provider (`provider_duckduckgo.go`)**:
-   Scrapes `https://html.duckduckgo.com/html/?q=...`
-   Simulates a browser User-Agent.
-   Parses `.result` using `goquery`.
-   Cleans redirection links (e.g., removes `/l/?uddg=...`).

**Aggregator**:
-   Combines results from multiple `Searcher` implementations.
-   Features a key deduplication step to avoid showing the same URL twice.

### 4.3. Fetch Package (`fetch/`)
**Function**: `Fetch(urlStr string) (*WebPageContent, error)`
**Logic**:
1.  GET request with browser User-Agent.
2.  Parses HTML with `goquery`.
3.  Extracts `<title>`.
4.  Extracts `<body>` text, cleaning excess whitespace.
5.  Extracts `<meta>` tags (name/property -> content).
**Model**:
```go
type WebPageContent struct {
    URL     string            `json:"url"`
    Title   string            `json:"title"`
    Content string            `json:"content"`
    Meta    map[string]string `json:"meta"`
}
```

---

## 5. Build & Run Instructions

### Makefile Targets
-   `make build`: Compiles `bin/websearch` (Server) and CLI tools.
-   `make test`: Runs unit tests.
-   `make test-e2e`: Runs end-to-end tests.
-   `make clean`: Removes `bin/`.

### Manual Build
```bash
go build -o bin/websearch .
```

### Configuration (Client-side)
Clients (like LM Studio) need to be configured to run the binary:
```json
"websearch": {
  "command": "/absolute/path/to/bin/websearch",
  "args": []
}
```

---

## 6. Development Workflow Rules

1.  **New Providers**: To add a new search provider:
    -   Create `search/provider_<name>.go`.
    -   Implement `Searcher` interface.
    -   Add instance to `aggregator.go` or `coordinator.go`.
2.  **Protocol Changes**: If modifying tool arguments, update:
    -   `main.go` (Tool definition).
    -   `main.go` (Handler parsing).
3.  **Logs**: ALWAYS write logs to file, NEVER to stdout (breaks JSON-RPC).

---

## 7. JSON-RPC Examples for Testing

**Search Tool Call**:
```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "search_internet",
    "arguments": { "query": "golang mcp server" }
  }
}
```

**Open Link Tool Call**:
```json
{
  "jsonrpc": "2.0",
  "id": 2,
  "method": "tools/call",
  "params": {
    "name": "open_the_link",
    "arguments": { "url": "https://go.dev" }
  }
}
```
