# Add Files Field to RequestFile Type

**ID:** us001-01
**Story:** US-001, US-002
**Status:** Pending
**Parallelizable:** Yes
**Complexity:** S
**Wave:** 1

---

## Description

Add a `Files map[string]string` field to the `RequestFile` struct in `internal/types/types.go`. This is the only type change needed for the entire feature — all other packages derive their behavior from this field's presence. The field maps multipart form field names to local file paths, and participates in `${VAR}` interpolation like all other string map fields.

## Requirements

### Depends On
- None

### Inputs
- `internal/types/types.go` — existing `RequestFile` struct
- `plan.md § Data Model Changes` — exact field definition

### Outputs
- Updated `RequestFile` with `Files map[string]string \`yaml:"files,omitempty"\`` field

## Acceptance Criteria

- [ ] `RequestFile.Files` is `map[string]string` with yaml tag `files,omitempty`
- [ ] `go build ./...` passes with no errors after the change
- [ ] Existing requests without a `files` field parse and behave identically (zero value of a map is `nil`, treated as "no files")
