# Integrate Config into Run Command

**ID:** us001-02
**Story:** US-001, US-002, US-003, US-004, US-005
**Status:** Done
**Parallelizable:** Yes
**Complexity:** S
**Wave:** 2

---

## Description

Modify `cmd/run.go` to load `candela.yaml` and merge its defaults into the request before interpolation runs. Two new steps are inserted into the existing pipeline: `config.Load()` after `env.Load`, and `config.MergeIntoRequest(cfg, req)` before `interpolate.ApplyToRequest`. A config load error exits with code 1 and a descriptive message to stderr. The `internal/config` import is added to the import block.

## Requirements

### Depends On
- `us001-01`: `config.Load()` and `config.MergeIntoRequest()` must exist in `internal/config`

### Inputs
- `config.Config` — from `internal/config` (produced by `us001-01`)
- `config.Load() (*Config, error)` — called once per command invocation
- `config.MergeIntoRequest(*Config, *RequestFile) *RequestFile` — called before interpolation

### Outputs
- Modified `cmd/run.go` with config integrated into the execution pipeline

## Acceptance Criteria

- [ ] `config.Load()` is called after `env.Load` and before `interpolate.ApplyToRequest`
- [ ] A config load error prints `error: <msg>` to stderr and exits with code 1
- [ ] `config.MergeIntoRequest(cfg, req)` is called with the result of `LoadFile` and `config.Load`; the return value is passed to `interpolate.ApplyToRequest`
- [ ] When `candela.yaml` is absent, `candela run` behavior is unchanged
- [ ] When `candela.yaml` defines `base_url`, the merged URL is used in the HTTP request
- [ ] When `candela.yaml` defines `headers`, they are present in the HTTP request (request headers override config headers on conflict)
- [ ] `"github.com/imjoe-dev/candela/internal/config"` is added to the import block

## Tests

- **Given** no `candela.yaml`, **When** `candela run request.yaml` is executed, **Then** behavior is identical to before this change
- **Given** `candela.yaml` with `base_url: https://api.example.com` and request with `url: /ping`, **When** `candela run` runs, **Then** the HTTP request is sent to `https://api.example.com/ping`
- **Given** `candela.yaml` with a YAML parse error, **When** `candela run` is executed, **Then** it exits with code 1 and prints the error to stderr
