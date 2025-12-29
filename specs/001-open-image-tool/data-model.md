# Data Model: Open Image Tool

**Feature**: `001-open-image-tool`

## Entities

### ImageResource

Represents the state of an image processed by the tool.

| Field | Type | Description |
|-------|------|-------------|
| `url` | `string` | The original source URL of the image. |
| `local_path` | `string` | Absolute filesystem path to the saved image (Empty if not downloaded). |
| `content_type` | `string` | MIME type of the image (e.g., `image/jpeg`). |
| `size` | `int64` | Size of the image in bytes. |

## CLI / Tool Interface

### Input (Arguments)

| Argument | Type | Required | Default | Description |
|----------|------|----------|---------|-------------|
| `url` | `string` | Yes | - | The URL of the image to process. |
| `download` | `boolean` | No | `false` | If `true`, saves the image to disk. |

### Output (JSON)

```json
{
  "url": "https://example.com/image.jpg",
  "local_path": "/tmp/websearch_images/550e8400-e29b-41d4-a716-446655440000.jpg",
  "content_type": "image/jpeg",
  "size": 102400
}
```

## Internal interfaces (Go)

```go
// Package fetch or image

type ImageFetcher interface {
    // FetchImage validates and optionally downloads an image.
    // If download is true, it saves to disk and enforces LRU.
    FetchImage(ctx context.Context, url string, download bool) (*ImageResource, error)
}

type ImageResource struct {
    URL         string `json:"url"`
    LocalPath   string `json:"local_path,omitempty"`
    ContentType string `json:"content_type"`
    Size        int64  `json:"size"`
}
```
