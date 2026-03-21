# Define Core Types

**ID:** infra-02
**Story:** Infrastructure
**Status:** Pending
**Parallelizable:** Yes
**Complexity:** S
**Wave:** 1

---

## Description

Create the canonical Go types for the entire feature as defined in `plan.md § Data Models`. All other packages import from this shared types file — it is the single source of truth for `RequestFile`, `HTTPMethod`, `Environment`, `Collection`, `CollectionEntry`, and `Response`. Place all types in `internal/types/types.go`.

## Requirements

### Depends On
- `infra-01`: module and `internal/` directory must exist

### Inputs
- `plan.md § Data Models` — exact field names, types, and yaml tags

### Outputs
- `internal/types/types.go` — all canonical types exported and ready to import

## Acceptance Criteria

- [ ] `HTTPMethod` is a `string` type alias with constants for all 7 methods (`GET`, `POST`, `PUT`, `PATCH`, `DELETE`, `HEAD`, `OPTIONS`)
- [ ] `validMethods` map is defined and exported so other packages can validate method values
- [ ] `RequestFile` has all fields from the plan with correct `yaml` struct tags and `omitempty` where specified
- [ ] `RequestFile.Body` is typed `any` to accept both `string` and `map[string]any`
- [ ] `Environment` is `map[string]string`
- [ ] `Collection` has `RootPath string` and `Entries []CollectionEntry`
- [ ] `CollectionEntry` has `RelPath`, `AbsPath`, `Request *RequestFile`, and `ParseError error`
- [ ] `Response` has `StatusCode int`, `Status string`, `Headers http.Header`, `Body []byte`, `IsJSON bool`
- [ ] `go vet ./...` passes with no warnings on this file
