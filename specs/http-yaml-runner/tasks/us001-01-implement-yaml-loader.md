# Implement YAML Loader

**ID:** us001-01
**Story:** US-001, US-003, US-004, US-006
**Status:** Pending
**Parallelizable:** Yes
**Complexity:** M
**Wave:** 2

---

## Description

Implement `internal/loader/yaml.go` — a function that reads a `.yaml` or `.yml` file from disk, parses it into a `RequestFile`, and validates required fields. Uses `gopkg.in/yaml.v3`'s `yaml.Node` API to preserve line numbers for accurate error messages. Also implement `internal/loader/collection.go` to recursively walk a directory and return a `Collection` of all discovered request files.

## Requirements

### Depends On
- `infra-01`: `internal/loader/` package must exist
- `infra-02`: `RequestFile`, `Collection`, `CollectionEntry` types must be defined

### Inputs
- `internal/types.RequestFile` — target parse type
- `internal/types.Collection`, `internal/types.CollectionEntry` — folder walker output
- `gopkg.in/yaml.v3` — YAML parsing library

### Outputs
- `internal/loader.LoadFile(path string) (*types.RequestFile, error)` — parse one file
- `internal/loader.LoadCollection(dir string) (*types.Collection, error)` — walk a directory

## Acceptance Criteria

- [ ] `LoadFile` parses all fields defined in `RequestFile` from a valid YAML file
- [ ] `LoadFile` returns an error with the file path and line number when YAML is malformed (e.g., `requests/login.yaml:7: could not parse field`)
- [ ] `LoadFile` returns an error if `method` is missing or not one of the 7 valid values
- [ ] `LoadFile` returns an error if `url` is missing or empty
- [ ] `LoadFile` emits a warning to stderr (does not error) if `body` is present on a `GET`, `HEAD`, or `OPTIONS` request
- [ ] `LoadFile` handles `body` as either a raw `string` or a `map[string]any`
- [ ] Unquoted boolean values in string fields (e.g., `Authorization: yes`) produce a type error with a clear message pointing to the field and line number
- [ ] `LoadCollection` recursively discovers all `.yaml` and `.yml` files under a directory
- [ ] `LoadCollection` sorts entries by `RelPath` for deterministic display order
- [ ] `LoadCollection` sets `ParseError` on entries that fail to parse (does not abort the whole walk)
- [ ] `LoadCollection` returns an error if the directory does not exist

## Tests

- **Given** a valid YAML file with all fields, **When** `LoadFile` is called, **Then** all fields are populated correctly on the returned `RequestFile`
- **Given** a YAML file missing the `method` field, **When** `LoadFile` is called, **Then** an error is returned containing the word "method" and the file path
- **Given** a YAML file missing the `url` field, **When** `LoadFile` is called, **Then** an error is returned containing "url" and the file path
- **Given** a YAML file with `method: FOOBAR`, **When** `LoadFile` is called, **Then** an error lists the invalid value and the valid options
- **Given** a malformed YAML file (bad indentation), **When** `LoadFile` is called, **Then** the error includes the line number where parsing failed
- **Given** a directory with 3 yaml files in 2 subdirectories, **When** `LoadCollection` is called, **Then** the returned `Collection` has 3 entries sorted by `RelPath`
- **Given** one of the files in the directory is malformed YAML, **When** `LoadCollection` is called, **Then** the bad entry has a non-nil `ParseError` and the other 2 entries are valid
