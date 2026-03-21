# Add Conflict Validation to YAML Loader

**ID:** us001-02
**Story:** US-003
**Status:** Pending
**Parallelizable:** Yes
**Complexity:** S
**Wave:** 2

---

## Description

Extend `LoadFile` in `internal/loader/yaml.go` to validate that a `files` field is not combined with a raw string `body`. This conflict is structural (not resolvable by environment variables) so it must be caught at parse time — before any interpolation or network activity — with a clear error message referencing the YAML file path.

## Requirements

### Depends On
- `us001-01`: `RequestFile.Files` field must exist

### Inputs
- `internal/loader/yaml.go` — `LoadFile` function
- `internal/types.RequestFile` — with the new `Files` field

### Outputs
- Updated `LoadFile` that returns an error when `files` + string `body` are combined

## Acceptance Criteria

- [ ] A YAML file with both `files` and a string `body` causes `LoadFile` to return an error containing the word `files` and the file path
- [ ] A YAML file with both `files` and a map `body` parses successfully (valid combination)
- [ ] A YAML file with `files` and no `body` parses successfully
- [ ] Existing requests without `files` are unaffected

## Tests

- **Given** a YAML file with `files: {doc: ./file.pdf}` and `body: "raw string"`, **When** `LoadFile` is called, **Then** returns an error mentioning both `files` and the file path
- **Given** a YAML file with `files: {doc: ./file.pdf}` and `body: {key: value}`, **When** `LoadFile` is called, **Then** returns a valid `RequestFile` with no error
- **Given** a YAML file with `files: {doc: ./file.pdf}` and no `body`, **When** `LoadFile` is called, **Then** returns a valid `RequestFile` with no error
- **Given** a YAML file with no `files` field and a string `body`, **When** `LoadFile` is called, **Then** returns a valid `RequestFile` (existing behavior unchanged)
