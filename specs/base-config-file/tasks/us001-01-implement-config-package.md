# Implement Config Package

**ID:** us001-01
**Story:** US-001, US-002, US-003, US-004, US-005
**Status:** Done
**Parallelizable:** Yes
**Complexity:** M
**Wave:** 1

---

## Description

Create `internal/config/config.go` — a new package that owns all config-file logic. The package exposes a `Config` struct, a `Load()` function that reads `candela.yaml` from the current working directory, and a `MergeIntoRequest()` function that applies config defaults to a `RequestFile` before interpolation runs. The package also includes an unexported `joinURL` helper (base URL concatenation) and a `checkBoolCoercion` check mirroring the one in `internal/loader`. No new dependencies are introduced — only `gopkg.in/yaml.v3` and stdlib.

## Requirements

### Depends On
None — this is a Wave 1 task.

### Inputs
- `types.RequestFile` — from `internal/types/types.go` (existing)
- `gopkg.in/yaml.v3` — existing dependency

### Outputs
- `internal/config/config.go` — full package implementation
- `config.Config` struct — consumed by `us001-02` and `us001-03`
- `config.Load() (*Config, error)` — called by both command handlers
- `config.MergeIntoRequest(cfg *Config, req *types.RequestFile) *types.RequestFile` — called before interpolation

## Acceptance Criteria

- [ ] `config.Load()` returns a zero-value `*Config` with no error when `candela.yaml` does not exist
- [ ] `config.Load()` returns a zero-value `*Config` with no error when `candela.yaml` is empty or contains only comments
- [ ] `config.Load()` returns a descriptive error (with filename) when `candela.yaml` has a YAML parse error
- [ ] `config.Load()` returns a descriptive error with line number when `base_url` or a header value is an unquoted YAML 1.1 boolean
- [ ] Unknown top-level keys in `candela.yaml` are silently ignored
- [ ] A structurally wrong value (e.g., `headers: "bad"`) produces a type error via `yaml.v3` decode
- [ ] `Config.IsEmpty()` returns `true` when both `BaseURL` and `Headers` are zero values
- [ ] `MergeIntoRequest` does not mutate the input `*RequestFile` — it returns a new value
- [ ] When `base_url` is set and request URL starts with `/`, the merged URL is `strings.TrimRight(base, "/") + path`
- [ ] When request URL starts with `http://` or `https://`, `base_url` is ignored
- [ ] When `base_url` is empty or request URL does not start with `/`, request URL is used as-is
- [ ] `base_url` trailing slash + request leading slash produces no double slash
- [ ] Config headers are merged as defaults; request-level headers with the same key override config headers
- [ ] When `cfg.IsEmpty()`, `MergeIntoRequest` returns the original `req` pointer unchanged

## Tests

- **Given** no `candela.yaml` in working directory, **When** `config.Load()` is called, **Then** a zero-value `Config` is returned with `nil` error
- **Given** an empty `candela.yaml`, **When** `config.Load()` is called, **Then** a zero-value `Config` is returned with `nil` error
- **Given** a valid `candela.yaml` with `base_url` and `headers`, **When** `config.Load()` is called, **Then** the fields are populated correctly
- **Given** `candela.yaml` with invalid YAML, **When** `config.Load()` is called, **Then** an error containing the filename is returned
- **Given** `candela.yaml` with an unknown top-level key, **When** `config.Load()` is called, **Then** no error is returned and the unknown key is ignored
- **Given** `base_url: https://api.example.com` and request URL `/users`, **When** `MergeIntoRequest` is called, **Then** merged URL is `https://api.example.com/users`
- **Given** `base_url: https://api.example.com/` (trailing slash) and request URL `/users`, **When** `MergeIntoRequest` is called, **Then** merged URL is `https://api.example.com/users` (no double slash)
- **Given** `base_url` set and request URL `https://other.com/users`, **When** `MergeIntoRequest` is called, **Then** merged URL is `https://other.com/users` (base_url ignored)
- **Given** config header `Authorization: config-token` and request header `Authorization: request-token`, **When** `MergeIntoRequest` is called, **Then** merged header value is `request-token`
- **Given** config header `X-App: candela` and no matching request header, **When** `MergeIntoRequest` is called, **Then** merged headers include `X-App: candela`
- **Given** a zero-value `Config`, **When** `MergeIntoRequest` is called, **Then** the original `req` pointer is returned unchanged
