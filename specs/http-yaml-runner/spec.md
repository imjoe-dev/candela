# Spec: HTTP YAML Runner CLI

**Status:** Draft
**Created:** 2026-03-20
**Version:** 1.0

---

## 1. Overview

Developers frequently need to test and run HTTP requests during development — against REST APIs, internal services, or third-party integrations. Existing tools like Postman or Insomnia are GUI-heavy and don't fit well into code-centric workflows. This CLI allows developers to define HTTP requests as YAML files, organize them in folders, and execute them from the terminal with environment variable support.

## 2. Goals

- Allow HTTP requests to be defined declaratively in YAML files and executed via CLI
- Support folder-based organization to group related requests (e.g., by service or domain)
- Allow environment variables to be interpolated into request definitions (URL, headers, body)
- Display responses clearly in the terminal (status, headers, body)
- Enable requests to be run individually or by selecting from a folder

## 3. Non-Goals

- Request chaining or scripting between requests
- GUI or web interface
- Authentication flows requiring browser redirects (OAuth2 PKCE, SSO)
- Response assertions or test runner mode
- Persisting or recording response history

## 4. Roles & Actors

| Role | Description |
|------|-------------|
| Developer | Primary user — defines YAML request files and runs them via the CLI during development or debugging |

## 5. Domain Model

### Request File

A YAML file describing a single HTTP request.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| name | String | No | Human-readable label for the request |
| method | Enum<GET\|POST\|PUT\|PATCH\|DELETE\|HEAD\|OPTIONS> | Yes | HTTP method |
| url | String (supports `${VAR}` interpolation) | Yes | Full URL of the request |
| headers | Map<String, String> | No | HTTP headers; values support `${VAR}` interpolation |
| body | String or Map | No | Request body; supports `${VAR}` interpolation; serialized as JSON if a map |
| query | Map<String, String> | No | Query parameters appended to the URL; values support `${VAR}` interpolation |

### Environment

A set of key-value pairs used for variable interpolation. Can be loaded from a `.env` file or the shell environment.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| key | String | Yes | Variable name referenced as `${KEY}` in request files |
| value | String | Yes | Variable value substituted at runtime |

### Request Collection (Folder)

A directory containing one or more `.yaml` or `.yml` request files, optionally nested in subdirectories.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| path | FilePath | Yes | Directory path on disk |
| requests | List<RequestFile> | Yes | All request files discovered recursively |

---

## 6. User Stories

### [US-001] Run a Single Request File

**Priority:** Must Have
**Actor:** Developer

> As a developer, I want to run a specific YAML request file so that I can quickly test an endpoint.

**Acceptance Criteria:**
- [ ] CLI accepts a path to a `.yaml` or `.yml` file as an argument
- [ ] Request is executed using the method, URL, headers, and body defined in the file
- [ ] Response status code, headers, and body are printed to stdout
- [ ] Non-2xx responses are clearly distinguished (e.g., colored or labeled)

---

### [US-002] Interpolate Environment Variables

**Priority:** Must Have
**Actor:** Developer

> As a developer, I want to reference environment variables in my request files so that secrets and environment-specific values are not hardcoded.

**Acceptance Criteria:**
- [ ] Variables referenced as `${VAR_NAME}` are replaced with values from the shell environment at runtime
- [ ] A `.env` file in the working directory is automatically loaded if present
- [ ] An explicit `--env` flag allows specifying a custom `.env` file path
- [ ] If a referenced variable is not set, the CLI exits with a clear error message identifying the missing variable

---

### [US-003] Define Request Headers

**Priority:** Must Have
**Actor:** Developer

> As a developer, I want to specify HTTP headers in my request YAML so that I can set authorization tokens, content types, and other request metadata.

**Acceptance Criteria:**
- [ ] The `headers` field accepts arbitrary key-value pairs
- [ ] Header values support `${VAR}` interpolation
- [ ] `Content-Type` defaults to `application/json` when a body is present and no `Content-Type` header is set

---

### [US-004] Define Request Body

**Priority:** Must Have
**Actor:** Developer

> As a developer, I want to include a request body in my YAML so that I can make POST/PUT/PATCH requests.

**Acceptance Criteria:**
- [ ] The `body` field accepts either a raw string or a YAML map (serialized to JSON automatically)
- [ ] Body values support `${VAR}` interpolation
- [ ] Body is only sent for methods that support it (POST, PUT, PATCH, DELETE)

---

### [US-005] Browse and Run Requests from a Folder

**Priority:** Must Have
**Actor:** Developer

> As a developer, I want to point the CLI at a folder and select which request to run so that I can navigate collections without remembering file paths.

**Acceptance Criteria:**
- [ ] CLI accepts a directory path and lists all discovered `.yaml`/`.yml` files recursively
- [ ] User can select a request from the list interactively
- [ ] Folder structure is preserved in the display (e.g., `auth/login.yaml`, `users/create.yaml`)

---

### [US-006] Add Query Parameters

**Priority:** Should Have
**Actor:** Developer

> As a developer, I want to define query parameters in the YAML file so that I don't have to manually construct query strings in the URL.

**Acceptance Criteria:**
- [ ] The `query` field accepts a map of key-value pairs
- [ ] Parameters are appended to the URL at runtime
- [ ] Values support `${VAR}` interpolation

---

### [US-007] Pretty-Print JSON Responses

**Priority:** Should Have
**Actor:** Developer

> As a developer, I want JSON responses to be pretty-printed in the terminal so that they are easy to read.

**Acceptance Criteria:**
- [ ] If the response `Content-Type` is `application/json`, the body is pretty-printed with indentation
- [ ] A `--raw` flag disables pretty-printing and outputs the raw body

---

### [US-008] Suppress or Filter Response Output

**Priority:** Could Have
**Actor:** Developer

> As a developer, I want control over what is printed (headers, body, status) so that I can pipe or script the CLI output.

**Acceptance Criteria:**
- [ ] `--only-body` flag prints only the response body
- [ ] `--only-status` flag prints only the status code
- [ ] `--silent` flag suppresses all output (useful for scripting with exit codes)

---

## 7. Constraints

- Must run in a standard terminal without requiring a GUI or daemon process
- Request files must be valid YAML — the CLI should emit clear parse errors with file path and line number when YAML is malformed
- Must not store or log request bodies that may contain secrets

## 8. Non-Functional Requirements

| Category | Requirement |
|----------|-------------|
| Performance | Each request should start executing within 100ms of invocation (excluding network time) |
| Security | Environment variable values must not be printed in output or error messages |
| Usability | CLI must provide `--help` output describing all flags and the YAML schema |

## 9. Open Questions

- [ ] Should there be a way to define shared/default headers at the folder level (e.g., a `_config.yaml` file that applies to all requests in a folder)?
- [ ] Should the CLI support piping the response body to other commands (stdout-only mode)?
- [ ] Is there a need to name and version collections (e.g., a manifest file at the root)?

---

*Next step: Run `/plan specs/http-yaml-runner/spec.md` to generate a technical implementation plan.*
