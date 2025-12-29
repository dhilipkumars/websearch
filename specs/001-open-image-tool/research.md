# Research: Add 'open_image' Tool

**Feature Branch**: `001-open-image-tool`
**Date**: 2025-12-29

## Decision Log

### 1. MIME Type Validation Strategy
**Context**: We need to validate that the fetched URL is a supported image (JPEG, PNG, GIF, WEBP, SVG).
**Decision**: Hybrid approach - check `Content-Type` header first for rejection, then verify with magic bytes (sniffing) on download.
**Rationale**: 
- `Content-Type` header is fast (can be checked via HEAD request or before body download) but can be spoofed.
- `http.DetectContentType` (magic bytes) is authoritative but requires reading the first 512 bytes of the body.
- **Workflow**:
    1. Check response `Content-Type` header. If explicitly not an image (e.g., `text/html`), reject immediately.
    2. If `Content-Type` is valid or generic (`application/octet-stream`), read initial bytes.
    3. Use `http.DetectContentType` (or specific library functions) to verify signature.
**Alternatives Considered**:
- *Header only*: insecure, allows renaming `.exe` to `.jpg`.
- *Extension only*: unreliable, URLs might not have extensions.

### 2. Filesystem LRU Cache Implementation
**Context**: Requirement to retain only the last 100 downloaded images.
**Decision**: "Check-and-Sweep" on Write.
**Rationale**: 
- We don't need a perfect real-time LRU.
- **Mechanism**:
    1. Before saving a new file, list all files in the target temp directory.
    2. Sort by `ModTime` (modification time).
    3. If count >= 100, delete the oldest (count - 99) files.
    4. Save the new file.
- This avoids maintaining a separate state file (complexity, corruption risk).
- Performance impact is negligible for 100 files.
**Alternatives Considered**:
- *Separate DB (SQLite/JSON)*: Overkill for 100 temp files.
- *Background Cron*: Adds deployment complexity.

### 3. Temporary Directory Location
**Context**: Where to store downloaded images.
**Decision**: `os.UserCacheDir()` + `/websearch/images/` or `os.TempDir()` + `/websearch_images/`.
**Rationale**: 
- `os.TempDir()` is often cleared by the OS on reboot (good for temporary nature).
- However, we want a "rolling cache" of 100 images, which implies some persistence across runs until the limit is hit.
- **Choice**: `os.TempDir()` is safer for a "tool" behavior where long-term persistence isn't guaranteed or required. The "100 file limit" acts as a cap, not a guarantee of duration.
- **Naming**: Use `websearch_images` subdirectory to isolate our files.

### 4. File Naming
**Context**: Need to save files locally.
**Decision**: `uuid.New().String() + .ext`
**Rationale**: 
- Prevents collisions.
- Secure (predictable filenames can be a vector).
- Extension derived from detected MIME type.

## Open Questions Resolved
- **MIME Sniffing**: Confirmed standard lib `net/http` suffices for detection.
- **LRU Logic**: File system metadata (`ModTime`) is sufficient.
