# Implement Browse Session Loop

**ID:** us001-01
**Story:** US-001, US-002, US-003
**Status:** Done
**Parallelizable:** Yes
**Complexity:** S
**Wave:** 1

---

## Description

Rewrite the `RunE` body in `cmd/browse.go` to wrap the select → run → print sequence in a `for` loop. The loop exits cleanly when `browser.Select` returns `ErrCancelled` (Escape / Ctrl+C). All other errors — parse errors, interpolation failures, network errors — are printed to stderr and the loop continues to the next iteration. `env.Load` is moved outside the loop so the environment is loaded once at startup.

## Requirements

### Depends On
None — this is a Wave 1 task.

### Inputs
- `browser.ErrCancelled` — sentinel from `internal/browser`
- `loader.LoadCollection` — unchanged, called before loop
- `env.Load` — unchanged, moved before loop
- `interpolate.ApplyToRequest` — unchanged, called inside loop
- `runner.Run` — unchanged, called inside loop
- `output.Print` — unchanged, called inside loop
- `browseOpts output.Options` — unchanged, applied per-iteration

### Outputs
- Modified `cmd/browse.go` with session loop — consumed by task `us001-02`

## Acceptance Criteria

- [ ] After `output.Print` completes, `browser.Select(col)` is called again on the next iteration
- [ ] The same `col` (Collection) is reused every iteration — no reload of the directory
- [ ] Pressing Escape or Ctrl+C in the selector breaks the loop and returns exit code `0`
- [ ] A parse error on a selected entry prints `error: <msg>` to stderr and continues the loop
- [ ] An interpolation error prints `error: <msg>` to stderr and continues the loop
- [ ] A network/runner error prints `error: <msg>` to stderr and continues the loop
- [ ] `env.Load` is called once before the loop, not per-iteration
- [ ] All existing flags (`--raw`, `--only-body`, `--only-status`, `--silent`, `--env`) continue to work

## Tests

- **Given** a valid request file, **When** the user selects it and it completes successfully, **Then** `browser.Select` is called again and the selector re-appears
- **Given** a request file with a parse error, **When** the user selects it, **Then** the error is printed to stderr and the selector re-appears without exiting
- **Given** a request with an undefined variable, **When** the user selects it, **Then** the interpolation error is printed to stderr and the selector re-appears
- **Given** a network error during execution, **When** `runner.Run` returns an error, **Then** the error is printed to stderr and the selector re-appears
- **Given** the selector is open, **When** the user presses Escape or Ctrl+C, **Then** the process exits with code `0`
