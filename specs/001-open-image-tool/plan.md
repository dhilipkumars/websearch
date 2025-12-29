# Implementation Plan: Add 'open_image' Tool

**Branch**: `001-open-image-tool` | **Date**: 2025-12-29 | **Spec**: [specs/001-open-image-tool/spec.md](../specs/001-open-image-tool/spec.md)
**Input**: Feature specification from `/specs/001-open-image-tool/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/commands/plan.md` for the execution workflow.

## Summary

The `open_image` tool will allow users and agents to download images from URLs to a local temporary directory or simply validate them. It will support optional downloading, enforce a 10MB size limit, validate supported image MIME types (JPEG, PNG, GIF, WEBP, SVG), and return metadata including file size and local path. The tool will maintain a rolling cache of the last 100 images, automatically deleting older files. It will be implemented as a new MCP tool with a corresponding CLI wrapper `websearch_open_image`.

## Technical Context

**Language/Version**: Go 1.23+ (Project uses 1.23.4)
**Primary Dependencies**: `github.com/mark3labs/mcp-go` (MCP Server), Standard Library (`net/http`, `os`, `path/filepath`)
**Storage**: Local filesystem (temporary directory)
**Testing**: Go standard `testing` package (unit tests), `e2e` and `suite` integration tests.
**Target Platform**: Darwin (macOS), Linux, Windows (Cross-platform Go)
**Project Type**: CLI / MCP Server
**Performance Goals**: < 5s response for < 5MB images
**Constraints**: 10MB max file size, 100-file cache retention
**Scale/Scope**: Local tool, single user concurrency per process

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### Core Principles

- **Library-First**: [PASS] `open_image` logic will be implemented in a reusable package (likely `fetch` or a new `image` package) separate from the CLI/MCP handler.
- **CLI Interface**: [PASS] A `websearch_open_image` CLI wrapper will be created.
- **Test-First**: [PASS] Plan includes TDD workflow.
- **Integration Testing**: [PASS] E2E tests will be added to `tests/e2e`.
- **Observability**: [PASS] Output is structured JSON (stdout) and errors (stderr).

## Project Structure

### Documentation (this feature)

```text
specs/001-open-image-tool/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
└── tasks.md             # Phase 2 output
```

### Source Code (repository root)

```text
cmd/
└── websearch_open_image/
    └── main.go          # CLI entry point

fetch/                   # Existing package, likely to be extended
└── image_fetch.go       # New file for image-specific logic (or similar)

main.go                  # Main MCP server entry point (to register tool)

tests/
├── e2e/
│   └── open_image_test.go # New E2E test
```

**Structure Decision**: Extend existing `fetch` package for image handling logic to promote reuse, or create `image` package if logic diverges significantly. Given existing `fetch` handles generic web content, adding image specialization there or alongside seems appropriate. We will add a new CLI command `websearch_open_image` following the pattern of `websearch_open_link`.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| (None) | | |