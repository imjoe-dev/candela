# Plan: Multipart File Upload

**Spec:** [./spec.md](./spec.md)
**Status:** Draft
**Created:** 2026-03-21
**Version:** 1.0

---

## 1. Overview

This feature extends candela's `RequestFile` type with a `files` field and updates the runner and interpolation layer to handle `multipart/form-data` requests. The implementation uses Go's stdlib `mime/multipart` package exclusively — no new dependencies. Changes are isolated to `internal/types`, `internal/interpolate`, and `internal/runner`; the YAML loader, output formatter, and CLI commands require no modifications.

---

## 2. Tech Stack

Same as the existing project. No new dependencies.

| Layer | Decision | Notes |
|-------|----------|-------|
| Multipart building | `mime/multipart` (stdlib) | `multipart.NewWriter` handles boundary generation and part writing |
| MIME detection | `mime` + `path/filepath` (stdlib) | `mime.TypeByExtension(filepath.Ext(path))` — fallback to `application/octet-stream` |
| File reading | `os.Open` + `io.Copy` (stdlib) | Files read into buffer before sending (per spec non-goal: no streaming) |

---

## 3. Data Model Changes

### `internal/types/types.go` — add `Files` field to `RequestFile`

```go
type RequestFile struct {
    Name    string            `yaml:"name"`
    Method  HTTPMethod        `yaml:"method"`
    URL     string            `yaml:"url"`
    Headers map[string]string `yaml:"headers,omitempty"`
    Body    any               `yaml:"body,omitempty"`
    Query   map[string]string `yaml:"query,omitempty"`
    Files   map[string]string `yaml:"files,omitempty"` // field name → file path; triggers multipart/form-data
}
```

No other type changes required. `Files` values are file paths — plain strings that participate in `${VAR}` interpolation identically to other string map values.

---

## 4. Interpolation Changes

### `internal/interpolate/interpolate.go` — extend `ApplyToRequest`

Add a block after the existing `Query` interpolation to interpolate `Files` map values:

```go
if req.Files != nil {
    resolved.Files = make(map[string]string, len(req.Files))
    for k, v := range req.Files {
        resolved.Files[k] = interpolate(v)
    }
}
```

File path values are interpolated exactly like query param and header values — missing variables are collected into `allMissing` and returned as a single error. Field names (map keys) are not interpolated.

---

## 5. Validation Changes

### `internal/loader/yaml.go` — add conflict validation in `LoadFile`

After parsing and existing validation, add:

```go
// files + string body is an unsupported combination
if len(req.Files) > 0 {
    if _, isString := req.Body.(string); isString {
        return nil, fmt.Errorf("%s: 'files' and a string 'body' cannot be used together; use a map 'body' for additional form fields", path)
    }
}
```

File existence is **not** checked at parse time — paths may contain unresolved `${VAR}` references at that stage. Existence is validated in the runner after interpolation.

---

## 6. Runner Changes

### `internal/runner/runner.go` — add `buildMultipart` and update `Run`

#### Updated body-building logic in `Run`

Replace the existing body-building block:

```go
// Before (existing):
if req.Body != nil && !noBodyMethods[req.Method] {
    bodyReader, contentType, err = buildBody(req.Body)
    ...
}

// After:
if len(req.Files) > 0 && !noBodyMethods[req.Method] {
    bodyReader, contentType, err = buildMultipart(req.Files, req.Body)
    if err != nil {
        return nil, fmt.Errorf("cannot build multipart body: %w", err)
    }
} else if req.Body != nil && !noBodyMethods[req.Method] {
    bodyReader, contentType, err = buildBody(req.Body)
    if err != nil {
        return nil, fmt.Errorf("cannot serialize body: %w", err)
    }
}
```

After building the body but before creating the `http.Request`, add a Content-Type override warning:

```go
// Warn if user manually set Content-Type alongside files
if len(req.Files) > 0 && req.Headers["Content-Type"] != "" {
    fmt.Fprintf(os.Stderr, "warning: 'Content-Type' header is ignored when 'files' is present; boundary is set automatically\n")
}
```

The header loop already sets headers after this point, so the `multipart` Content-Type set via `httpReq.Header.Set("Content-Type", contentType)` will be overridden by the user's header if the user set it. To prevent this, the header loop must **skip** `Content-Type` when `files` is present:

```go
for k, v := range req.Headers {
    if len(req.Files) > 0 && strings.EqualFold(k, "Content-Type") {
        continue // boundary must come from the multipart writer
    }
    httpReq.Header.Set(k, v)
}
```

#### New `buildMultipart` function

```go
// buildMultipart constructs a multipart/form-data body.
// files: field name → resolved file path (all ${VAR} already interpolated)
// formFields: optional map body entries written as text parts before file parts;
//             nil or non-map body is ignored (conflict with string body caught at parse time)
func buildMultipart(files map[string]string, formFields any) (io.Reader, string, error) {
    var buf bytes.Buffer
    mw := multipart.NewWriter(&buf)

    // 1. Write text form fields first (from body map, if present)
    if fm, ok := formFields.(map[string]any); ok {
        // Sort keys for deterministic part order
        keys := make([]string, 0, len(fm))
        for k := range fm {
            keys = append(keys, k)
        }
        sort.Strings(keys)
        for _, k := range keys {
            v := fmt.Sprintf("%v", fm[k])
            if err := mw.WriteField(k, v); err != nil {
                return nil, "", fmt.Errorf("cannot write form field %q: %w", k, err)
            }
        }
    }

    // 2. Write file parts (sorted by field name for determinism)
    fileKeys := make([]string, 0, len(files))
    for k := range files {
        fileKeys = append(fileKeys, k)
    }
    sort.Strings(fileKeys)

    var missingFiles []string
    for _, fieldName := range fileKeys {
        filePath := files[fieldName]

        f, err := os.Open(filePath)
        if err != nil {
            missingFiles = append(missingFiles, fmt.Sprintf("%s (%s)", fieldName, filepath.Base(filePath)))
            continue
        }
        defer f.Close()

        // Detect MIME type from extension; fall back to octet-stream
        mimeType := mime.TypeByExtension(filepath.Ext(filePath))
        if mimeType == "" {
            mimeType = "application/octet-stream"
        }

        h := make(textproto.MIMEHeader)
        h.Set("Content-Disposition", fmt.Sprintf(`form-data; name=%q; filename=%q`, fieldName, filepath.Base(filePath)))
        h.Set("Content-Type", mimeType)

        part, err := mw.CreatePart(h)
        if err != nil {
            return nil, "", fmt.Errorf("cannot create part for field %q: %w", fieldName, err)
        }
        if _, err := io.Copy(part, f); err != nil {
            return nil, "", fmt.Errorf("cannot write file %q: %w", fieldName, err)
        }
    }

    if len(missingFiles) > 0 {
        return nil, "", fmt.Errorf("file(s) not found: %s", strings.Join(missingFiles, ", "))
    }

    if err := mw.Close(); err != nil {
        return nil, "", fmt.Errorf("cannot finalize multipart body: %w", err)
    }

    return &buf, mw.FormDataContentType(), nil
}
```

New imports required in `runner.go`:
```go
"mime"
"mime/multipart"
"net/textproto"
"os"
"path/filepath"
"sort"
```

---

## 7. YAML Usage Examples

### Single file upload
```yaml
name: Upload document
method: POST
url: ${BASE_URL}/documents
headers:
  Authorization: Bearer ${TOKEN}
files:
  file: ./report.pdf
```

### Multiple files
```yaml
name: Upload assets
method: POST
url: ${BASE_URL}/assets
files:
  thumbnail: ./thumb.png
  original: ./photo.jpg
```

### Files + form fields
```yaml
name: Upload with metadata
method: POST
url: ${BASE_URL}/uploads
files:
  attachment: ${UPLOAD_PATH}/document.pdf
body:
  description: Q1 report
  category: finance
```

---

## 8. Technical Decisions

### File existence check is deferred to the runner (not the loader)

**Decision:** Files are only checked for existence inside `buildMultipart`, after interpolation resolves `${VAR}` references in paths.

**Rationale:** At YAML parse time, paths may still contain `${VAR}` references. Checking existence at parse time would either fail spuriously or require running interpolation twice. The runner is already the stage where all inputs are fully resolved.

**Tradeoff accepted:** A missing file is only discovered when the request is about to be sent, not earlier. This is consistent with how URL validity is currently handled.

---

### String body + files = error at parse time, not runtime

**Decision:** The conflict between a string `body` and `files` is caught in `LoadFile` immediately after YAML parsing, not in the runner.

**Rationale:** This conflict is structural — it cannot be resolved by environment variables. Failing early at parse time gives the developer a clear, immediate error with file path and context, rather than a confusing runtime failure.

---

### Content-Type header is silently overridden (with warning) when `files` is present

**Decision:** If the user sets `Content-Type` in `headers` alongside `files`, the header is dropped and the multipart writer's boundary-carrying Content-Type is used instead. A warning is printed to stderr.

**Rationale:** A `multipart/form-data` boundary is generated at runtime and embedded in the Content-Type header. If the user's header were used, the boundary would be missing and the server would reject the request. A warning is preferable to a silent override or a hard error.

---

### All files read into memory (no streaming)

**Decision:** Files are copied into a `bytes.Buffer` via `io.Copy` before the request is sent.

**Rationale:** Explicitly specified as a non-goal in the spec. Simplifies error handling and keeps the implementation straightforward. Developers using candela are uploading test files, not 500MB production datasets.

---

## 9. Files Changed

| File | Change |
|------|--------|
| `internal/types/types.go` | Add `Files map[string]string` field to `RequestFile` |
| `internal/interpolate/interpolate.go` | Add `Files` map interpolation in `ApplyToRequest` |
| `internal/loader/yaml.go` | Add conflict validation (`files` + string `body`) |
| `internal/runner/runner.go` | Add `buildMultipart`, update body-building logic, add Content-Type warning/override |

No changes to: `internal/loader/collection.go`, `internal/env`, `internal/output`, `internal/browser`, `cmd/`.

---

## 10. Open Questions & Risks

- [ ] **MIME type override:** Resolved as out of scope — auto-detection via `mime.TypeByExtension` covers all common cases. Unknown extensions fall back to `application/octet-stream`.
- [ ] **Field name collision** (`body` map key same as `files` key): Treat as an error at validation time in `LoadFile` — print both the conflicting key and both sources so the developer can fix it.
- [ ] **Risk — map iteration order:** Go map iteration is random. Both form fields and file parts are sorted by key before writing to ensure deterministic multipart bodies across runs. This is important for reproducibility.

---

*Spec: [./spec.md](./spec.md)*
