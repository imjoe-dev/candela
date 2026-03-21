# Integrate Config into Browse Command

**ID:** us001-03
**Story:** US-001, US-002, US-003, US-004, US-005
**Status:** Done
**Parallelizable:** Yes
**Complexity:** S
**Wave:** 2

---

## Description

Modify `cmd/browse.go` to load `candela.yaml` once before the session loop (alongside `env.Load`), then call `config.MergeIntoRequest(cfg, entry.Request)` inside the loop before `interpolate.ApplyToRequest`. A config load error exits with code 1 before the loop starts. The `internal/config` import is added to the import block. Config is loaded once per session — not reloaded on each iteration — consistent with how `env.Load` is handled.

## Requirements

### Depends On
- `us001-01`: `config.Load()` and `config.MergeIntoRequest()` must exist in `internal/config`

### Inputs
- `config.Config` — from `internal/config` (produced by `us001-01`)
- `config.Load() (*Config, error)` — called once before the session loop
- `config.MergeIntoRequest(*Config, *RequestFile) *RequestFile` — called inside the loop before interpolation

### Outputs
- Modified `cmd/browse.go` with config integrated into the session loop pipeline

## Acceptance Criteria

- [ ] `config.Load()` is called once after `env.Load`, before the `for` loop starts
- [ ] A config load error prints `error: <msg>` to stderr and exits with code 1 (before the loop)
- [ ] Inside the loop, `config.MergeIntoRequest(cfg, entry.Request)` is called before `interpolate.ApplyToRequest`; its result is passed to `ApplyToRequest`
- [ ] `entry.Request` is not mutated — `MergeIntoRequest` result is stored in a separate variable (`merged`)
- [ ] When `candela.yaml` is absent, `candela browse` behavior is unchanged
- [ ] Config is loaded once per session — editing `candela.yaml` mid-session does not affect subsequent requests without restarting
- [ ] `"github.com/imjoe-dev/candela/internal/config"` is added to the import block

## Tests

- **Given** no `candela.yaml`, **When** `candela browse` is used to run a request, **Then** behavior is identical to before this change
- **Given** `candela.yaml` with `base_url: https://api.example.com` and a request with `url: /users`, **When** the request is selected and run in browse mode, **Then** the HTTP request is sent to `https://api.example.com/users`
- **Given** `candela.yaml` with a config header and the request selected twice in the same session, **When** both requests complete, **Then** config headers are applied to both without leaking state between iterations
- **Given** `candela.yaml` with a YAML parse error, **When** `candela browse` is launched, **Then** it exits with code 1 before showing the selector
