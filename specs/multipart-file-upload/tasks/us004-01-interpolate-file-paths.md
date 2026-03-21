# Interpolate File Paths in ApplyToRequest

**ID:** us004-01
**Story:** US-004
**Status:** Pending
**Parallelizable:** Yes
**Complexity:** S
**Wave:** 2

---

## Description

Extend `ApplyToRequest` in `internal/interpolate/interpolate.go` to interpolate the values (file paths) of the `Files` map. Map keys (field names) are not interpolated. Missing variables in file paths are collected into the existing `allMissing` aggregator so they are reported together with any other missing variables in a single error.

## Requirements

### Depends On
- `us001-01`: `RequestFile.Files` field must exist

### Inputs
- `internal/interpolate/interpolate.go` — `ApplyToRequest` function
- `internal/types.RequestFile` — with the new `Files` field

### Outputs
- Updated `ApplyToRequest` that copies and interpolates `Files` map values into the resolved `RequestFile`

## Acceptance Criteria

- [ ] File path values in `Files` have `${VAR}` references replaced with resolved values
- [ ] File field names (map keys) are copied as-is without interpolation
- [ ] An undefined variable in a file path is included in the aggregated missing-variable error alongside any other undefined variables from URL, headers, query, or body
- [ ] A `RequestFile` with no `Files` field produces a resolved `RequestFile` with a nil `Files` field (existing behavior)
- [ ] `ApplyToRequest` does not mutate the input `RequestFile`

## Tests

- **Given** `Files = {"doc": "${UPLOAD_DIR}/report.pdf"}` and `env = {UPLOAD_DIR: "/tmp"}`, **When** `ApplyToRequest` is called, **Then** the resolved `Files` map contains `{"doc": "/tmp/report.pdf"}`
- **Given** `Files = {"doc": "${MISSING_VAR}/file.pdf"}` and `MISSING_VAR` is not in env, **When** `ApplyToRequest` is called, **Then** the error includes `MISSING_VAR` in the missing variables list
- **Given** `Files` is nil, **When** `ApplyToRequest` is called, **Then** resolved `RequestFile.Files` is nil and no error is produced
- **Given** `Files = {"report": "./static.pdf"}` (no variables), **When** `ApplyToRequest` is called, **Then** the path is copied unchanged
