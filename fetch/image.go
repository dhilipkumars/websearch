package fetch

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/google/uuid"
)

// ImageResource Represents the state of an image processed by the tool.
type ImageResource struct {
	URL         string `json:"url"`
	LocalPath   string `json:"local_path,omitempty"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
}

// ImageFetcher defines the interface for fetching and validating images.
type ImageFetcher interface {
	// FetchImage validates and optionally downloads an image.
	// If download is true, it saves to disk and enforces LRU.
	FetchImage(ctx context.Context, url string, download bool) (*ImageResource, error)
}

var supportedMimeTypes = map[string]bool{
	"image/jpeg":    true,
	"image/png":     true,
	"image/gif":     true,
	"image/webp":    true,
	"image/svg+xml": true,
}

func isSupportedImage(contentType string) bool {
	// Simple check, strip parameters like "; charset=utf-8"
	mime := strings.Split(contentType, ";")[0]
	return supportedMimeTypes[strings.TrimSpace(mime)]
}

func validateImageContent(data []byte) (string, bool) {
	contentType := http.DetectContentType(data)
	return contentType, isSupportedImage(contentType)
}

func getCacheDir() string {
	return filepath.Join(os.TempDir(), "websearch_images")
}

func cleanupCache(dir string, limit int) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	var files []os.FileInfo
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if !info.IsDir() {
			files = append(files, info)
		}
	}

	if len(files) < limit {
		return nil
	}

	// Sort by ModTime (oldest first)
	sort.Slice(files, func(i, j int) bool {
		return files[i].ModTime().Before(files[j].ModTime())
	})

	toDeleteCount := len(files) - (limit - 1)
	if toDeleteCount <= 0 {
		return nil
	}

	for i := 0; i < toDeleteCount; i++ {
		path := filepath.Join(dir, files[i].Name())
		_ = os.Remove(path) // Ignore errors on delete, best effort
	}

	return nil
}

// FetchImage validates and optionally downloads an image.
func (f *Fetcher) FetchImage(ctx context.Context, urlStr string, download bool) (*ImageResource, error) {
	if urlStr == "" {
		return nil, errors.New("url cannot be empty")
	}

	req, err := http.NewRequestWithContext(ctx, "GET", urlStr, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.114 Safari/537.36")

	resp, err := f.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("failed to fetch image: %s", resp.Status)
	}

	// 1. Check Content-Type Header (Fast fail)
	contentTypeHeader := resp.Header.Get("Content-Type")
	// If it's explicitly something else (like text/html), we might want to fail early.
	// But some servers send wrong headers. However, spec said:
	// "Check response Content-Type header. If explicitly not an image (e.g., text/html), reject immediately."
	// We'll be lenient if it's application/octet-stream or empty, but reject known non-images.
	if contentTypeHeader != "" {
		mime := strings.Split(contentTypeHeader, ";")[0]
		mime = strings.TrimSpace(mime)
		// If it's text/* or application/json, etc., reject.
		// Safe approach: if it starts with image/ we are good to proceed.
		// If it is binary, we proceed.
		// If it is text/html, we reject.
		if strings.HasPrefix(mime, "text/") || strings.HasPrefix(mime, "application/json") || strings.HasPrefix(mime, "application/javascript") {
			return nil, fmt.Errorf("invalid content-type header: %s", mime)
		}
	}

	// 2. Read Body with Limit (10MB)
	const MaxSize = 10 * 1024 * 1024
	// Read one extra byte to detect overflow
	body, err := io.ReadAll(io.LimitReader(resp.Body, MaxSize+1))
	if err != nil {
		return nil, err
	}

	if len(body) > MaxSize {
		return nil, fmt.Errorf("image exceeds maximum size of 10MB")
	}

	// 3. Validate Content (Sniff)
	detectedType, supported := validateImageContent(body)
	if !supported {
		// Fallback: if header said it was an image, but detection failed?
		// Spec: "MUST validate that the Content-Type ... is a supported image format"
		// We trust detection more than headers for security.
		return nil, fmt.Errorf("unsupported image format detected: %s", detectedType)
	}

	resource := &ImageResource{
		URL:         urlStr,
		ContentType: detectedType,
		Size:        int64(len(body)),
	}

	// 4. Download (Save) if requested
	if download {
		cacheDir := getCacheDir()
		if err := os.MkdirAll(cacheDir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create cache dir: %v", err)
		}

		// Enforce LRU
		if err := cleanupCache(cacheDir, 100); err != nil {
			// Log error but proceed? Or fail?
			// Proceeding is safer for user experience.
			// fmt.Printf("Warning: cache cleanup failed: %v\n", err)
		}

		// Generate Filename
		// Map mime to extension
		ext := ".bin"
		switch detectedType {
		case "image/jpeg":
			ext = ".jpg"
		case "image/png":
			ext = ".png"
		case "image/gif":
			ext = ".gif"
		case "image/webp":
			ext = ".webp"
		case "image/svg+xml":
			ext = ".svg"
		}

		filename := uuid.New().String() + ext
		localPath := filepath.Join(cacheDir, filename)

		if err := os.WriteFile(localPath, body, 0644); err != nil {
			return nil, fmt.Errorf("failed to save image: %v", err)
		}

		// Update resource
		// We might want to re-check file info or just trust what we wrote.
		// But to be consistent with ModTime for LRU, writing it now sets the ModTime.
		// We also might want to touch it if it already existed (unlikely with UUID).
		resource.LocalPath = localPath
	} else {
		// Spec says: metadata validation when download=false? Yes.
		// We already did that.
	}

	return resource, nil
}