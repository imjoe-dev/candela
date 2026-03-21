# Implement Multipart Body Building in Runner

**ID:** us001-03
**Story:** US-001, US-002, US-003
**Status:** Pending
**Parallelizable:** No
**Complexity:** M
**Wave:** 3

---

## Description

Extend `internal/runner/runner.go` with a `buildMultipart` function and update the body-building logic in `Run` to call it when `req.Files` is non-empty. The multipart body writes text form fields from `req.Body` (if a map) first, then file parts in sorted field-name order. MIME types are auto-detected via `mime.TypeByExtension`, falling back to `application/octet-stream`. File existence is validated before any part is written — all missing files are aggregated into a single error. If the user set `Content-Type` in headers alongside `files`, it is dropped with a warning to stderr.

## Requirements

### Depends On
- `us001-01`: `RequestFile.Files` field must exist
- `us004-01`: `Files` values must be fully interpolated before reaching the runner

### Inputs
- `internal/runner/runner.go` — existing `Run`, `buildBody`, `buildURL` functions
- `internal/types.RequestFile` — with `Files` field populated and interpolated
- stdlib: `mime`, `mime/multipart`, `net/textproto`, `os`, `path/filepath`, `sort`

### Outputs
- `buildMultipart(files map[string]string, formFields any) (io.Reader, string, error)` — new unexported function
- Updated `Run` that routes to `buildMultipart` when `req.Files` is non-empty

## Acceptance Criteria

- [ ] When `req.Files` is non-empty and method supports a body, `Run` sends a `multipart/form-data` request
- [ ] Each file is attached under its form field name with the correct filename in the `Content-Disposition` header
- [ ] MIME type is auto-detected from the file extension; unknown extensions use `application/octet-stream`
- [ ] When `req.Body` is a map, its entries are written as text form fields **before** file parts, in sorted key order
- [ ] File parts are written in sorted field-name order (deterministic)
- [ ] All missing files are reported in a single error before any HTTP request is made; error names the field and filename (not the full path)
- [ ] If the user's `headers` contains `Content-Type` when `files` is present, a warning is printed to stderr and the user's value is ignored — the multipart writer's Content-Type (with boundary) is used
- [ ] Existing requests without `files` are completely unaffected — `buildBody` is still used for them
- [ ] `go build ./...` passes with no errors

## Tests

- **Given** `Files = {"file": "./testdata/sample.pdf"}` and a running test server, **When** `Run` is called, **Then** the server receives a `multipart/form-data` request with one part named `file` and `Content-Type: application/pdf`
- **Given** `Files = {"a": "./testdata/a.txt", "b": "./testdata/b.txt"}`, **When** `Run` is called, **Then** the server receives two parts in alphabetical field-name order
- **Given** `Files = {"upload": "./testdata/doc.pdf"}` and `Body = map{"description": "report"}`, **When** `Run` is called, **Then** the server receives a text part `description=report` before the file part `upload`
- **Given** `Files = {"doc": "./nonexistent.pdf"}`, **When** `Run` is called, **Then** returns an error naming `doc` and `nonexistent.pdf` without making any HTTP request
- **Given** `Files = {"a": "./missing1.pdf", "b": "./missing2.pdf"}`, **When** `Run` is called, **Then** both missing files are reported in a single error
- **Given** `Files` is non-empty and `Headers = {"Content-Type": "text/plain"}`, **When** `Run` is called, **Then** a warning is printed to stderr and the request uses the multipart Content-Type with boundary
- **Given** a request with no `Files` field, **When** `Run` is called, **Then** behavior is identical to the current implementation (no regression)
