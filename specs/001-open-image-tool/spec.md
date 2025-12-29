# Feature Specification: Add 'open_image' Tool

**Feature Branch**: `001-open-image-tool`
**Created**: 2025-12-29
**Status**: Draft
**Input**: User description: "add a tool 'open_image' just like open_link but specifically used for opening images of popular image formats found in the internet"

## Clarifications

### Session 2025-12-29
- Q: Maximum File Size Limit → A: 10MB
- Q: Should downloading be optional? → A: Yes, via optional parameter; return original URL if not specified.
- Q: Metadata validation when download=false? → A: Yes, perform validation and return metadata.
- Q: File cleanup policy? → A: Retain last 100 images; delete oldest exceeding limit.

## User Scenarios & Testing

### User Story 1 - Fetch and Save Image (Priority: P1)

As a user or automated agent, I want to provide an image URL to the tool so that the image is downloaded to a local temporary file and I receive the file path for further processing.

**Why this priority**: This is the core functionality requested. Without this, the tool serves no purpose.

**Independent Test**: Can be tested by running the command with a known valid image URL (e.g., a Google logo) and verifying the output contains a valid local file path to the downloaded image.

**Acceptance Scenarios**:

1. **Given** a valid URL to a JPEG image, **When** I run `websearch_open_image <url>`, **Then** the tool downloads the image, saves it to a temp file, and prints a JSON response containing the `local_path`.
2. **Given** a URL to a non-image resource (e.g., HTML page), **When** I run `websearch_open_image <url>`, **Then** the tool returns an error indicating the content type is not supported.
3. **Given** an invalid URL, **When** I run `websearch_open_image <url>`, **Then** the tool returns a fetch error.

### Edge Cases

- **Unsupported Format**: If the URL points to a file that is not a supported image type (e.g., PDF, EXE), the tool should reject it.
- **Large Files**: The system should handle reasonably large images or have a timeout/limit (implicit in `http.Client` config).
- **No Content-Type**: If the server doesn't provide a Content-Type, the tool might try to sniff it or fail. (Assumption: Rely on Content-Type header first).

## Requirements

### Functional Requirements

- **FR-001**: The system MUST implement a new MCP tool named `open_image`.
- **FR-002**: The tool MUST accept a `url` (string, required) and a `download` (boolean, optional, defaults to false) argument.
- **FR-003**: The tool MUST perform a network request to validate that the `Content-Type` of the fetched resource is a supported image format (JPEG, PNG, GIF, WEBP, SVG), regardless of whether `download` is true or false.
- **FR-004**: If `download` is true, the tool MUST download the image content and save it to a temporary file on the local file system.
- **FR-005**: The tool MUST return a JSON response containing:
    - `url`: The original URL.
    - `local_path`: The absolute path to the saved temporary file (only if `download` is true).
    - `content_type`: The detected MIME type.
    - `size`: The size of the file in bytes.
- **FR-006**: A CLI wrapper `websearch_open_image` MUST be provided to invoke this tool.
- **FR-007**: The tool MUST reject images exceeding a maximum file size of 10MB.
- **FR-008**: The system MUST retain only the last 100 downloaded images in the temporary directory, automatically deleting the oldest files when this limit is exceeded.

### Key Entities

- **ImageResource**: Represents the downloaded image, containing metadata (URL, Type, Size) and reference to local storage (Path).

## Success Criteria

### Measurable Outcomes

- **SC-001**: Successfully downloads and saves images for 95% of valid, accessible URLs provided.
- **SC-002**: Returns a valid JSON response with the file path in under 5 seconds for typical web images (< 5MB).
- **SC-003**: Correctly identifies and rejects non-image content types.

## Assumptions

- The tool is intended for local use where the file system is writable.
- "Popular image formats" are defined as: `image/jpeg`, `image/png`, `image/gif`, `image/webp`, `image/svg+xml`.
- The `websearch` server binary is available or built as part of the project.