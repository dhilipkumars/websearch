# Tasks: Add 'open_image' Tool

**Feature Branch**: `001-open-image-tool`
**Spec**: [specs/001-open-image-tool/spec.md](../specs/001-open-image-tool/spec.md)

## Phase 1: Setup
*Goal: Initialize project structure for the new tool.*

- [x] T001 Create directory structure for CLI command in `cmd/websearch_open_image/`
- [x] T002 Create empty `fetch/image.go` to hold new image fetching logic

## Phase 2: Foundational
*Goal: Implement core image fetching, validation, and storage logic.*

- [x] T003 [P] Define `ImageResource` struct and `ImageFetcher` interface in `fetch/image.go`
- [x] T004 Implement MIME type validation helper (Header + Sniff) in `fetch/image.go`
- [x] T005 Implement `cleanupCache` function to enforce 100-file limit in `fetch/image.go`
- [x] T006 Implement `FetchImage` function with 10MB limit and optional download logic in `fetch/image.go`
- [x] T007 Add unit tests for MIME validation and cleanup logic in `fetch/image_test.go`

## Phase 3: User Story 1 - Fetch and Save Image
*Goal: Expose functionality via CLI and MCP server.*

- [x] T008 [US1] Implement CLI entry point in `cmd/websearch_open_image/main.go`
- [x] T009 [US1] Implement `openImageHandler` in `main.go` to wrap `fetch.FetchImage`
- [x] T010 [US1] Register `open_image` tool definition in `main.go`
- [x] T011 [US1] Update `main.go` help text to include the new tool

## Final Phase: Polish & Cross-Cutting
*Goal: Verify end-to-end functionality and ensure quality.*

- [x] T012 Create E2E test for CLI execution in `tests/e2e/open_image_test.go`
- [x] T013 Verify 10MB limit and error handling with large file test case

## Dependencies

- **Story Dependency**: US1 depends on Foundational tasks (T003-T007).
- **Task Dependency**: T009 depends on T006. T012 depends on T008.

## Implementation Strategy

1.  **Core Logic First**: Build robust image fetching and validation in the `fetch` package (T003-T007). This ensures the business logic is testable in isolation.
2.  **CLI Wrapper**: Build the CLI tool (T008) to manually verify the logic.
3.  **MCP Integration**: Expose the verified logic via the MCP server (T009-T010).
4.  **Verification**: Add E2E tests to seal the feature.
