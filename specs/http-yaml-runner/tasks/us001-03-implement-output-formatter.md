# Implement Output Formatter

**ID:** us001-03
**Story:** US-001, US-007, US-008
**Status:** Pending
**Parallelizable:** Yes
**Complexity:** M
**Wave:** 4

---

## Description

Implement `internal/output/output.go` — a function that prints a `Response` to stdout according to the active output flags. Handles JSON pretty-printing, lipgloss color for status codes, NO_COLOR / non-TTY detection, and all output filter flags (`--raw`, `--only-body`, `--only-status`, `--silent`). This package has no side effects beyond writing to `io.Writer` — all output destinations are injected, making it fully testable.

## Requirements

### Depends On
- `infra-02`: `Response` type must be defined
- `us001-02`: `Run` must exist so integration-level behavior can be verified

### Inputs
- `internal/types.Response` — the HTTP response to print
- `lipgloss` — terminal styling
- Output flags: `Raw bool`, `OnlyBody bool`, `OnlyStatus bool`, `Silent bool`
- `io.Writer` — injected output destination (defaults to `os.Stdout`)

### Outputs
- `internal/output.Options` struct — holds all output flag values
- `internal/output.Print(w io.Writer, resp *types.Response, opts Options)` — writes formatted response

## Acceptance Criteria

- [ ] Default output (no flags) prints: status line, blank line, response headers, blank line, response body
- [ ] Status line format: `HTTP/1.1 200 OK` — colored green for 2xx, yellow for 3xx, red for 4xx/5xx using lipgloss
- [ ] When `Response.IsJSON` is true and `--raw` is not set, body is pretty-printed with 2-space indentation
- [ ] `--raw` flag disables JSON pretty-printing and outputs the body as received
- [ ] `--only-body` prints only the response body (no status line, no headers); pretty-printing still applies unless `--raw` is also set
- [ ] `--only-status` prints only the status code integer (e.g., `200`)
- [ ] `--silent` produces no output at all
- [ ] Colors are disabled when stdout is not a TTY (pipe/redirect detection)
- [ ] Colors are disabled when the `NO_COLOR` environment variable is set (any non-empty value)
- [ ] `Print` writes to the injected `io.Writer`, not directly to `os.Stdout`

## Tests

- **Given** a 200 JSON response and default options, **When** `Print` is called, **Then** output contains status line, headers section, and pretty-printed JSON body
- **Given** a 404 response and default options, **When** `Print` is called, **Then** the status line is present (color is applied if TTY; content is still correct in tests without TTY)
- **Given** a JSON response and `--raw`, **When** `Print` is called, **Then** body is the raw bytes, not indented
- **Given** any response and `--only-body`, **When** `Print` is called, **Then** output contains only the body with no status or header lines
- **Given** any response and `--only-status`, **When** `Print` is called, **Then** output is exactly `"200\n"` (or the relevant code)
- **Given** any response and `--silent`, **When** `Print` is called, **Then** nothing is written to the writer
- **Given** `NO_COLOR=1` in the environment, **When** `Print` is called, **Then** output contains no ANSI escape codes
