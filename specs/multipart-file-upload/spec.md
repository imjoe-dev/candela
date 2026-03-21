# Spec: Multipart File Upload

**Status:** Draft
**Created:** 2026-03-21
**Version:** 1.0

---

## 1. Overview

Many APIs accept file uploads via `multipart/form-data` — document processors, image services, ML model endpoints, and others. Currently candela has no way to send files, requiring developers to fall back to curl for this use case. This feature adds a `files` field to the YAML request format that specifies one or more files to upload, triggering a `multipart/form-data` request automatically.

## 2. Goals

- Allow developers to declare file uploads in a YAML request file using a simple field-name → path mapping
- Support uploading multiple files in a single request
- Allow mixing file fields with regular form fields (text values) in the same multipart body
- Support `${VAR}` interpolation in file paths so paths can be environment-specific
- File MIME type is detected automatically from the file extension

## 3. Non-Goals

- Streaming large files (files are read fully into memory before sending)
- Uploading files from URLs (only local file paths are supported)
- `multipart/mixed` or other multipart subtypes — only `multipart/form-data`
- Progress indicators for large uploads

## 4. Roles & Actors

| Role | Description |
|------|-------------|
| Developer | Defines YAML request files that include file uploads and runs them via the candela CLI |

## 5. Domain Model

### Updated RequestFile

Extends the existing `RequestFile` entity with a new optional field.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| name | String | No | Human-readable label (existing) |
| method | Enum<GET\|POST\|...> | Yes | HTTP method (existing) |
| url | String | Yes | Request URL (existing) |
| headers | Map<String, String> | No | HTTP headers (existing) |
| body | String or Map | No | Text body or form fields (existing) |
| query | Map<String, String> | No | Query parameters (existing) |
| files | Map<String, FilePath> | No | **New** — multipart file fields; key is the form field name, value is the local file path |

### FileField

A single entry in the `files` map.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| fieldName | String | Yes | The multipart form field name (the map key) |
| filePath | FilePath | Yes | Local path to the file; supports `${VAR}` interpolation |
| mimeType | String | No (auto-detected) | MIME type sent in the part header; derived from file extension if not specified |

### Conflict Rules

| `files` present | `body` present | Result |
|-----------------|----------------|--------|
| Yes | No | `multipart/form-data` with file parts only |
| Yes | Map | `multipart/form-data` with file parts + map entries as text form fields |
| Yes | String | **Error** — a raw string body cannot be combined with files |
| No | Any | Existing behavior unchanged |

---

## 6. User Stories

### [US-001] Upload a Single File

**Priority:** Must Have
**Actor:** Developer

> As a developer, I want to specify a file to upload in my YAML request so that I can test file upload endpoints without switching to curl.

**Acceptance Criteria:**
- [ ] A `files` field in the YAML accepts a map of field name → file path
- [ ] The request is sent as `multipart/form-data` when `files` is present
- [ ] The file is attached under the specified field name
- [ ] The file's MIME type is auto-detected from its extension and included in the part header
- [ ] If the file does not exist at the given path, the CLI exits with a clear error before sending the request

---

### [US-002] Upload Multiple Files

**Priority:** Must Have
**Actor:** Developer

> As a developer, I want to upload multiple files in a single request so that I can test endpoints that accept more than one file field.

**Acceptance Criteria:**
- [ ] Multiple entries in `files` are each sent as separate parts in the same multipart body
- [ ] Each file is attached under its own field name
- [ ] All files are validated for existence before the request is sent (errors are aggregated)

---

### [US-003] Mix Files with Form Fields

**Priority:** Should Have
**Actor:** Developer

> As a developer, I want to include regular form fields alongside my file upload so that I can send metadata (e.g., a description or user ID) in the same request.

**Acceptance Criteria:**
- [ ] When both `files` and a map `body` are present, the map entries are included as text parts in the multipart body
- [ ] Text form fields are sent before file parts in the multipart body
- [ ] `${VAR}` interpolation applies to text form field values
- [ ] If `body` is a raw string (not a map) and `files` is also present, the CLI exits with a clear error explaining the conflict

---

### [US-004] Interpolate File Paths

**Priority:** Should Have
**Actor:** Developer

> As a developer, I want to use environment variables in file paths so that I can reference files in environment-specific locations without hardcoding paths.

**Acceptance Criteria:**
- [ ] File path values in `files` support `${VAR}` interpolation
- [ ] An undefined variable in a file path is caught at interpolation time (before file existence check) and reported with the variable name
- [ ] The interpolated path is used for the file existence check and file read

---

## 7. Constraints

- Must integrate with the existing `RequestFile` YAML format without breaking any existing requests
- Must work with the existing `${VAR}` interpolation system — file paths are treated like any other interpolatable string
- The `Content-Type` header must never be manually set by the user when `files` is present — the boundary is generated at runtime and must be part of the header. If the user sets `Content-Type` in `headers` alongside `files`, the CLI should emit a warning and override it.
- Files are read from the local filesystem only; no URL-based file sources

## 8. Non-Functional Requirements

| Category | Requirement |
|----------|-------------|
| Security | File paths are not printed in error output if they could contain sensitive directory structure; only the field name and filename portion are shown |
| Usability | Error messages for missing files must name the field and the resolved path so the developer can fix the issue immediately |

## 9. Open Questions

- [ ] **MIME type override:** Should the YAML format allow the developer to explicitly set the MIME type per file (e.g., `files: {doc: {path: ./file.bin, mime: application/octet-stream}}`)? The simpler flat `field: path` map is easier to use but doesn't support this. Defaulting to auto-detection handles the vast majority of cases.
- [ ] **Field name collisions:** If a key appears in both `body` (map) and `files`, which takes precedence? Should this be an error?

---

*Next step: Run `/plan specs/multipart-file-upload/spec.md` to generate a technical implementation plan.*
