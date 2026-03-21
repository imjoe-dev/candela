# Implement Variable Interpolation

**ID:** us002-02
**Story:** US-002
**Status:** Pending
**Parallelizable:** Yes
**Complexity:** S
**Wave:** 2

---

## Description

Implement `internal/interpolate/interpolate.go` — functions that replace `${VAR}` references in strings using `os.Expand` with a custom mapping function. A top-level `ApplyToRequest` function walks all interpolatable fields of a `RequestFile` and returns a fully resolved copy. Missing variables are collected and returned as a single aggregated error rather than failing on the first miss.

## Requirements

### Depends On
- `infra-01`: `internal/interpolate/` package must exist
- `infra-02`: `RequestFile`, `Environment` types must be defined

### Inputs
- `internal/types.RequestFile` — source with raw `${VAR}` references
- `internal/types.Environment` — resolved key-value map from `us002-01`

### Outputs
- `internal/interpolate.Interpolate(s string, env types.Environment) (string, error)` — interpolate a single string
- `internal/interpolate.ApplyToRequest(req *types.RequestFile, env types.Environment) (*types.RequestFile, error)` — interpolate all fields of a RequestFile, return resolved copy

## Acceptance Criteria

- [ ] `Interpolate` replaces all `${VAR}` references in a string with values from `env`
- [ ] `Interpolate` also handles `$VAR` (no braces) syntax via `os.Expand` behavior
- [ ] `Interpolate` collects all undefined variables in one pass and returns a single error listing all missing names (e.g., `undefined variables: API_KEY, BASE_URL`)
- [ ] `Interpolate` never includes variable *values* in error messages — only key names
- [ ] `ApplyToRequest` interpolates: `URL`, all `Headers` values, all `Query` values
- [ ] `ApplyToRequest` interpolates `Body` when it is a `string`; map keys are not interpolated
- [ ] `ApplyToRequest` returns all missing variables across all fields in one aggregated error
- [ ] `ApplyToRequest` returns a new `RequestFile` (does not mutate the input)
- [ ] A string with no `${VAR}` references passes through unchanged with no error

## Tests

- **Given** `s = "Bearer ${TOKEN}"` and `env = {TOKEN: "secret"}`, **When** `Interpolate` is called, **Then** returns `"Bearer secret"` with no error
- **Given** `s = "${BASE_URL}/users"` and `BASE_URL` is not in `env`, **When** `Interpolate` is called, **Then** returns an error containing `"BASE_URL"` but not any value
- **Given** `s = "${A} and ${B}"` and neither `A` nor `B` is in `env`, **When** `Interpolate` is called, **Then** the error lists both `A` and `B` in one message
- **Given** a `RequestFile` with `${TOKEN}` in a header value and `${BASE_URL}` in the URL, and both missing from env, **When** `ApplyToRequest` is called, **Then** the error lists both missing variables
- **Given** a `RequestFile` with a map body, **When** `ApplyToRequest` is called, **Then** map keys are preserved as-is (not interpolated)
- **Given** a string with no variable references, **When** `Interpolate` is called, **Then** returns the original string unchanged
