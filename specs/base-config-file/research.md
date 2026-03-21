# Research: Base Config File

**Spec:** `specs/base-config-file/spec.md`
**Created:** 2026-03-21
**Status:** Draft

---

## Overview

The project stack is entirely fixed (Go 1.26, `gopkg.in/yaml.v3`, no new dependencies needed). There are no framework, database, or language decisions to make. The relevant decision areas are: (1) where to load and own the `ConfigFile` within the existing package structure, (2) how to handle the URL join (stdlib API choice), (3) how to handle YAML unknown fields given the spec's forward-compatibility requirement, and (4) where in the interpolation pipeline to apply `${VAR}` resolution to config values. Web framework, database, auth, caching, and job queue are all skipped — none are implied by this spec.

---

## Decision Areas

### 1. Config Loading Location

**Why this matters for this spec:** The config must be loaded and applied for both `candela run` and `candela browse`. The right location determines how much duplication exists between the two command handlers and how testable the logic is.

#### Options

##### Option A — New `internal/config` package

A dedicated `internal/config` package exposes `Load() (*Config, error)` and `MergeIntoRequest(cfg *Config, req *RequestFile) *RequestFile`. Both `cmd/run.go` and `cmd/browse.go` call `config.Load()` and then `config.MergeIntoRequest()` before interpolation.

- **Pros:**
  - Single responsibility — config logic is fully isolated and independently testable
  - Consistent with the existing package structure (`internal/loader`, `internal/interpolate`, `internal/runner`)
  - Neither command handler needs to know anything about YAML parsing or merge rules
- **Cons:**
  - One more package to create (minor)

##### Option B — Load inside each command handler

Each of `cmd/run.go` and `cmd/browse.go` directly reads and parses `candela.yaml`, then merges inline.

- **Pros:**
  - No new package
- **Cons:**
  - Duplicates config loading and merge logic across two files
  - Untestable without running the full cobra command
  - Violates the separation pattern already established by the existing `internal/` packages

##### Option C — Load in `cmd/root.go` `PersistentPreRunE`

Load config once in cobra's `PersistentPreRunE` hook and store in a package-level variable.

- **Pros:**
  - Single load point
- **Cons:**
  - Package-level mutable state is harder to test
  - `PersistentPreRunE` doesn't currently exist in this project — adding it just for config is heavy
  - Couples config loading to the cobra lifecycle rather than the data pipeline

#### Recommendation

**Use a new `internal/config` package (Option A).** It matches the established `internal/` pattern exactly, keeps both command handlers symmetric, and is straightforward to unit test in isolation.

---

### 2. URL Join Strategy

**Why this matters for this spec:** US-002 requires that `base_url + /path` never produces double slashes, and that absolute URLs bypass the join entirely. The join must be reliable without adding a dependency.

#### Options

##### Option A — `strings.TrimRight` + concatenation

```go
func joinURL(base, path string) string {
    if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
        return path
    }
    if base == "" || !strings.HasPrefix(path, "/") {
        return path
    }
    return strings.TrimRight(base, "/") + path
}
```

- **Pros:**
  - Zero imports beyond `strings` (already used everywhere)
  - Exactly models the spec's rule: strip trailing slash from base, prepend to path
  - No encoding side-effects — preserves `${VAR}` references and query strings as-is
- **Cons:**
  - Does not validate that `base` is a well-formed URL — but spec explicitly says not to validate reachability

##### Option B — `net/url.JoinPath`

Go stdlib `url.JoinPath(base, path)` (available since Go 1.19, well within Go 1.26).

- **Pros:**
  - Standard library — semantically correct URL joining
- **Cons:**
  - Percent-encodes path segments, which would corrupt `${VAR}` references like `/${RESOURCE_ID}` before interpolation runs
  - Parses and re-serializes the URL, potentially reordering query params or changing encoding

##### Option C — `net/url.Parse` + `ResolveReference`

Parse base URL and resolve path as a relative reference.

- **Pros:**
  - RFC-correct
- **Cons:**
  - Same encoding problem as Option B
  - Significantly more code for no real gain in this use case

#### Recommendation

**Use `strings.TrimRight` + concatenation (Option A).** The spec's join rule is simple and precisely defined. `url.JoinPath` and `ResolveReference` both percent-encode segments, which corrupts `${VAR}` references that haven't been interpolated yet. The manual approach is the only one that preserves raw config strings safely through the pipeline.

---

### 3. YAML Unknown Fields Handling

**Why this matters for this spec:** US-005 requires that unrecognised top-level keys in `candela.yaml` are silently ignored (forward compatibility), while structurally wrong values (e.g., `headers` as a string) produce a clear type error.

#### Options

##### Option A — Decode into a typed struct with `yaml.v3` defaults

`gopkg.in/yaml.v3` ignores unknown fields by default when decoding into a struct. A typed struct like:

```go
type Config struct {
    BaseURL string            `yaml:"base_url"`
    Headers map[string]string `yaml:"headers"`
}
```

Unknown keys are silently dropped. Structural type mismatches (e.g., `headers: "Bearer token"`) produce a decode error automatically.

- **Pros:**
  - Default behavior is exactly what the spec requires — zero extra code needed
  - Type errors are reported with line numbers via `yaml.v3`'s error formatting
  - Consistent with how `RequestFile` is already decoded in `internal/loader/yaml.go`
- **Cons:**
  - None

##### Option B — Decode into `map[string]any` then validate manually

- **Pros:**
  - Maximum flexibility
- **Cons:**
  - More code, more surface area for bugs, no advantage over Option A for this use case

#### Recommendation

**Use a typed struct with `yaml.v3` defaults (Option A).** The library's default behavior satisfies both spec requirements (unknown keys ignored, type errors reported) with zero extra logic. This exactly mirrors `RequestFile` decoding.

---

### 4. Interpolation Pipeline Placement

**Why this matters for this spec:** US-004 requires that `${VAR}` references in the config are resolved using the same environment and error behavior as request files. The pipeline order must be correct to avoid double-interpolation or missed errors.

#### Options

##### Option A — Merge raw config into raw request, then interpolate once

Load raw `Config` (no interpolation yet) → merge raw config fields into raw `RequestFile` → call `interpolate.ApplyToRequest` on the merged request as usual.

```
LoadConfig() → raw Config
LoadFile()   → raw RequestFile
MergeIntoRequest(cfg, req) → merged raw RequestFile
ApplyToRequest(merged, env) → resolved RequestFile  ← single interpolation pass
```

- **Pros:**
  - Single interpolation pass — all missing variable errors are collected together across both config and request fields
  - `ApplyToRequest` is unchanged — no new interpolation function needed
  - Config header overrides happen before interpolation, so a request header that references `${TOKEN}` wins correctly over a config header that also references `${TOKEN}`
- **Cons:**
  - None

##### Option B — Interpolate config separately, then merge interpolated values

`config.Apply(cfg, env)` → interpolated config → merge into raw request → `ApplyToRequest` on request.

- **Pros:**
  - Config errors separated from request errors
- **Cons:**
  - Two interpolation passes — if both config and request reference the same undefined variable, it appears in the error twice
  - Requires a new `ApplyToConfig` function duplicating the pattern from `ApplyToRequest`
  - Inconsistent with how the spec describes the behavior ("interpolation happens at the same time")

#### Recommendation

**Merge raw, interpolate once (Option A).** This is the minimal change: `MergeIntoRequest` is a pure data merge with no interpolation logic, and the existing `ApplyToRequest` handles everything. It also matches the spec's explicit statement that "variable interpolation in the config happens at the same time as interpolation in the request."

---

## Stack Recommendation Summary

| Decision Area | Recommendation | Details | Rationale |
|---------------|---------------|---------|-----------|
| Config package | New `internal/config` package | Go stdlib only | Matches existing `internal/` structure; independently testable |
| URL joining | `strings.TrimRight` + concat | stdlib `strings` | Preserves `${VAR}` refs; `url.JoinPath` would percent-encode them |
| YAML unknown fields | Typed struct, `yaml.v3` defaults | `gopkg.in/yaml.v3` v3.0.1 | Default behavior satisfies both spec requirements with zero extra code |
| Interpolation pipeline | Merge raw → interpolate once | Reuse `ApplyToRequest` | Single pass, no duplication, matches spec's stated behavior |

---

## Key Considerations for /plan

- [ ] **`checkBoolCoercion` for config:** The existing `LoadFile` runs `checkBoolCoercion` to warn about YAML 1.1 boolean coercion in `url` and `headers` fields. The config loader should apply the same check to its `base_url` and `headers` fields. `/plan` needs to decide whether to extract `checkBoolCoercion` into a shared utility or duplicate the relevant subset in the config loader.
- [ ] **Empty config handling:** The spec says an empty `candela.yaml` is treated as if the file doesn't exist. `/plan` needs to define what "empty" means precisely — zero bytes, only comments, or a parsed `Config` struct where all fields are zero values. The zero-value approach (check if `cfg.BaseURL == "" && len(cfg.Headers) == 0`) is simpler and avoids re-parsing.
- [ ] **`MergeIntoRequest` mutates or copies:** Since `interpolate.ApplyToRequest` already returns a new `*RequestFile` without mutating its input, `MergeIntoRequest` should follow the same convention. `/plan` should confirm this is a pure function that returns a new `*RequestFile`.

---

*Next step: Run `/plan specs/base-config-file/spec.md` to generate a technical implementation plan using this research.*
