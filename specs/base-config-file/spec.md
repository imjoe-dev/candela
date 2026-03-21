# Spec: Base Config File

**Status:** Draft
**Created:** 2026-03-21
**Version:** 1.0

---

## 1. Overview

Developers using candela across a project often repeat the same values in every request file — the same base URL, the same `Authorization` or `Content-Type` headers. There is currently no way to define shared defaults; every request must be fully self-contained. This spec introduces `candela.yaml`, an optional config file in the working directory that defines a base URL and default headers applied automatically to every request, eliminating the repetition and making request files shorter and easier to maintain.

## 2. Goals

- A single `candela.yaml` in the working directory defines shared defaults for all requests
- `base_url` is automatically prepended to any request URL that starts with `/`, so request files only need relative paths
- Default `headers` from the config are merged into every request without any extra syntax in the request file
- Request-level values always take precedence over config-level values — the config is a fallback, not an enforcement layer
- Config fields support `${VAR}` interpolation, consistent with how request files already work
- Both `candela run` and `candela browse` respect the config

## 3. Non-Goals

- Custom config file location or path (always `candela.yaml` in the working directory)
- Config-level `query` parameters or `timeout` overrides (out of scope for v1)
- Config inheritance or per-directory config files
- Validating that `base_url` is a reachable host
- Any changes to how `.env` files or environment variables are loaded

## 4. Roles & Actors

| Role | Description |
|------|-------------|
| Developer | A user running `candela run` or `candela browse` against a set of request files in a project directory |

## 5. Domain Model

### ConfigFile

The optional `candela.yaml` file in the working directory. All fields are optional — an empty or absent config has no effect.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| base_url | String | No | Base URL prefix prepended to request URLs that start with `/`. Supports `${VAR}` interpolation. |
| headers | Map<String, String> | No | Default HTTP headers applied to every request. Values support `${VAR}` interpolation. |

### MergedRequest

The result of combining a `ConfigFile` with a `RequestFile` before execution. This is a conceptual entity — not stored on disk.

| Field | Derived from | Merge rule |
|-------|-------------|------------|
| url | ConfigFile.base_url + RequestFile.url | Concatenated when request URL starts with `/`; otherwise request URL used as-is |
| headers | ConfigFile.headers + RequestFile.headers | Request-level header wins on key conflict |
| method, body, query, files | RequestFile only | Config has no opinion on these fields |

## 6. User Stories

### [US-001] Auto-load config from working directory

**Priority:** Must Have
**Actor:** Developer

> As a developer, I want candela to automatically load `candela.yaml` from my working directory so that I don't have to pass any extra flags to benefit from shared config.

**Acceptance Criteria:**
- [ ] If `candela.yaml` exists in the current working directory, it is loaded automatically for both `candela run` and `candela browse`
- [ ] If `candela.yaml` does not exist, behavior is unchanged — no error is produced
- [ ] A `candela.yaml` that is present but empty (or contains only comments) is treated as if it doesn't exist

---

### [US-002] Prepend base URL to relative request URLs

**Priority:** Must Have
**Actor:** Developer

> As a developer, I want to define a `base_url` in the config so that my request files only need relative paths like `/users` instead of repeating the full host.

**Acceptance Criteria:**
- [ ] When `base_url` is set and a request URL starts with `/`, the effective URL is `base_url + request URL`
- [ ] When a request URL starts with `http://` or `https://`, `base_url` is ignored and the request URL is used as-is
- [ ] When `base_url` is not set, request URLs are used as-is regardless of their format
- [ ] Trailing slashes on `base_url` and leading slashes on the request URL are handled without producing double slashes (e.g., `https://api.example.com/` + `/users` → `https://api.example.com/users`)

---

### [US-003] Apply default headers to every request

**Priority:** Must Have
**Actor:** Developer

> As a developer, I want to define default headers in the config so that shared headers like `Authorization` or `Content-Type` don't need to be repeated in every request file.

**Acceptance Criteria:**
- [ ] Headers defined in `candela.yaml` are merged into every request before execution
- [ ] If both the config and the request define the same header key, the request-level value wins
- [ ] Headers defined only in the config are added to the request; headers defined only in the request are unaffected
- [ ] Config-level headers are visible in the output the same way request-level headers are

---

### [US-004] Use environment variables in config values

**Priority:** Must Have
**Actor:** Developer

> As a developer, I want to use `${VAR}` references in the config file so that sensitive values like tokens don't need to be hardcoded.

**Acceptance Criteria:**
- [ ] `${VAR}` references in `base_url` are resolved using the loaded environment (same precedence as request files)
- [ ] `${VAR}` references in header values are resolved using the loaded environment
- [ ] Undefined variables in the config produce the same `undefined variables: VAR1, VAR2` error that request files already produce
- [ ] Variable interpolation in the config happens at the same time as interpolation in the request — after environment loading

---

### [US-005] Config parse errors are reported clearly

**Priority:** Must Have
**Actor:** Developer

> As a developer, I want to see a clear error if `candela.yaml` is malformed so that I can fix it quickly.

**Acceptance Criteria:**
- [ ] A YAML parse error in `candela.yaml` stops execution and prints a descriptive error to stderr (including file name and line number if available)
- [ ] An unrecognised top-level key in `candela.yaml` does not cause a failure — unknown keys are silently ignored (forward compatibility)
- [ ] A valid but structurally wrong value (e.g., `headers` set to a string instead of a map) produces a clear type error

---

## 7. Constraints

- The config file is always named `candela.yaml` and always located in the current working directory — no flag or environment variable to override the path
- Config loading must not change the behavior of `candela run` or `candela browse` when `candela.yaml` is absent
- `${VAR}` interpolation in the config must use the same environment and precedence rules already established for request files
- The config file format must be a strict subset of valid YAML — no custom syntax

## 8. Non-Functional Requirements

| Category | Requirement |
|----------|-------------|
| Usability | Error messages referencing the config file must identify it by name (`candela.yaml`) so developers know which file to fix |
| Reliability | A missing or unreadable `candela.yaml` must never silently corrupt a request — fail loudly or succeed as if the file is absent |

## 9. Open Questions

*All questions resolved.*

| Question | Decision |
|----------|----------|
| Config filename | `candela.yaml` in the working directory |
| Base URL behavior | Concatenate automatically when request URL starts with `/` |
| Supported config fields (v1) | `base_url` and `headers` only |
| Override precedence | Request-level values always win over config-level values |

---

*Next step: Run `/research specs/base-config-file/spec.md` or `/plan specs/base-config-file/spec.md` to generate a technical implementation plan.*
