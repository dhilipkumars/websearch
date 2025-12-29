# Quickstart: Open Image Tool

**Feature**: `001-open-image-tool`

## Overview

The `open_image` tool allows you to validate and download images from the web. It is available as a standalone CLI command `websearch_open_image` and as a tool within the Web Search MCP server.

## Installation

Build the new binary:

```bash
go build -o bin/websearch_open_image cmd/websearch_open_image/main.go
```

## Usage (CLI)

### 1. Validate an image (Default)
Check if a URL points to a valid image and get its metadata without saving it.

```bash
./bin/websearch_open_image "https://www.google.com/images/branding/googlelogo/1x/googlelogo_color_272x92dp.png"
```

**Output:**
```json
{
  "url": "https://www.google.com/images/branding/googlelogo/1x/googlelogo_color_272x92dp.png",
  "local_path": "",
  "content_type": "image/png",
  "size": 5969
}
```

### 2. Download an image
Download the image to the local cache (retains last 100 images).

**Note**: The CLI wrapper currently passes arguments as a map to the internal tool. Since the CLI wrapper in `cmd/websearch_open_link` expects a single URL argument, we may need to update the CLI wrapper entry point to support flags if we want to expose `download=true` easily from the shell, OR assume the MCP client handles the JSON-RPC arguments.

*For the CLI wrapper v1, it might simply call the tool with `download=true` by default or expose a flag.* 
**(Design Note: The Spec `FR-006` implies a simple wrapper. We will implement flags in the CLI wrapper to pass `download` boolean.)**

```bash
./bin/websearch_open_image --download "https://example.com/image.jpg"
```

## Usage (MCP)

Call the tool via JSON-RPC:

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "open_image",
    "arguments": {
      "url": "https://example.com/image.jpg",
      "download": true
    }
  }
}
```
