# Implement Browser TUI

**ID:** us005-01
**Story:** US-005
**Status:** Pending
**Parallelizable:** Yes
**Complexity:** M
**Wave:** 4

---

## Description

Implement `internal/browser/browser.go` — an interactive terminal UI that presents a `Collection`'s entries as a `huh.Select` list and returns the selected `CollectionEntry`. Entries with parse errors are displayed in the list with a `[parse error]` label. Selecting an error entry returns the entry so the caller can surface the parse error. The function blocks until the user makes a selection or cancels (Ctrl+C / Escape).

## Requirements

### Depends On
- `infra-02`: `Collection`, `CollectionEntry` types must be defined
- `us001-01`: `LoadCollection` must exist (browser is tested with a real collection)

### Inputs
- `internal/types.Collection` — the folder of requests to display
- `huh` v2 — interactive selection component

### Outputs
- `internal/browser.Select(col *types.Collection) (*types.CollectionEntry, error)` — returns selected entry or error on cancellation

## Acceptance Criteria

- [ ] Displays all `CollectionEntry` items as a list using `huh.Select`
- [ ] Each item label shows the `RelPath` (e.g., `auth/login.yaml`)
- [ ] Entries with a non-nil `ParseError` are labeled `auth/login.yaml [parse error]`
- [ ] Folder structure is preserved in display order (entries are sorted by `RelPath`)
- [ ] Returns the selected `CollectionEntry` when the user confirms
- [ ] Returns a sentinel error (e.g., `browser.ErrCancelled`) when the user cancels (Ctrl+C or Escape)
- [ ] Returns an error if the collection has zero entries

## Tests

- **Given** a `Collection` with 3 entries, **When** `Select` is called and the user picks the second entry, **Then** the returned entry has `RelPath` equal to the second entry's path
- **Given** a `Collection` where one entry has a `ParseError`, **When** the list is rendered, **Then** that entry's label includes `[parse error]`
- **Given** the user cancels with Ctrl+C, **When** `Select` returns, **Then** the error is `browser.ErrCancelled`
- **Given** a `Collection` with zero entries, **When** `Select` is called, **Then** returns an error without rendering the TUI
