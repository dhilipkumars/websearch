# Web Search MCP Server

A Model Context Protocol (MCP) server written in Go that provides robust web search capabilities. It scrapes DuckDuckGo results, consolidates them, and provides a deduplicated summary to LLMs.

## Features

-   **DuckDuckGo Search**: Privacy-focused web search without API keys.
-   **Deduplication**: Automatically removes duplicate URLs from search results.
-   **Markdown Output**: Returns results in a clean, LLM-friendly Markdown format.
-   **Debug Logging**: Logs startup and errors to `/tmp/mcp_websearch.log`.

## Prerequisites

-   [Go 1.21+](https://go.dev/dl/) installed.

## Installation

1.  Clone the repository:
    ```bash
    git clone https://github.com/dhilipkumars/websearch.git
    cd websearch
    ```

2.  Build the binary:
    ```bash
    mkdir -p bin
    go build -o bin/websearch
    ```
    This will create a `websearch` executable in `bin/`.
    **Get the absolute path**:
    ```bash
    echo $(pwd)/bin/websearch
    ```
    (e.g., `/Users/dhilipkumars/dwork/github.com/dhilipkumars/websearch/bin/websearch`)

## Configuration

### LM Studio

1.  Open **LM Studio**.
2.  Click on the **"Program"** tab (the `>_` icon) in the right-hand sidebar.
3.  Click the **"Edit mcp.json"** button.
4.  Add the `websearch` server to the `mcpServers` object:

    ```json
    {
      "mcpServers": {
        "websearch": {
          "command": "/Users/dhilipkumars/dwork/github.com/dhilipkumars/websearch/bin/websearch",
          "args": []
        }
      }
    }
    ```
    **IMPORTANT**: Ensure the `command` path is correct and points to your built binary.

5.  Save the file.
6.  Restart LM Studio or reload the plugins if possible.

## Troubleshooting

If the plugin is "erroring" or not showing up:

1.  **Check the Logs**:
    The server logs to `/tmp/mcp_websearch.log`. Check if this file exists and has content.
    ```bash
    cat /tmp/mcp_websearch.log
    ```
    If the file does *not* exist, LM Studio is finding the binary or failing to execute it (permissions/path).

2.  **Verify Binary**:
    Run the binary manually to ensure it doesn't crash:
    ```bash
    ./bin/websearch
    ```
    It should sit and wait for input (it won't print anything to stdout immediately). Press `Ctrl+C` to exit.

3.  **Permissions**:
    Ensure the binary is executable:
    ```bash
    chmod +x bin/websearch
    ```

## Development

Run tests:
```bash
go test ./search/...
```
