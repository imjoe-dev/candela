# Add Response Separator

**ID:** us001-02
**Story:** US-001
**Status:** Done
**Parallelizable:** No
**Complexity:** S
**Wave:** 2

---

## Description

Add an unexported `printSeparator()` helper to `cmd/browse.go` that renders a muted horizontal rule using `lipgloss`. Call it inside the session loop immediately after `output.Print`, before the next `browser.Select` invocation. This gives the user a clear visual boundary between a completed response and the re-appearing selector.

## Requirements

### Depends On
- `us001-01`: session loop must exist in `cmd/browse.go` — `printSeparator()` is called within that loop

### Inputs
- `lipgloss` v1.1.0 — already a project dependency, needs to be imported in `cmd/browse.go`
- `strings` stdlib package — needs to be added to the import block

### Outputs
- `printSeparator()` unexported function in `cmd/browse.go`
- Updated import block in `cmd/browse.go` with `strings` and `lipgloss`

## Acceptance Criteria

- [ ] A horizontal rule is printed to stdout after each response and before the selector re-appears
- [ ] The rule is rendered using `lipgloss.NewStyle().Foreground(lipgloss.Color("240"))` (muted gray)
- [ ] The rule is 40 `─` characters wide
- [ ] `printSeparator()` is called after `output.Print` on every successful request run
- [ ] `strings` and `github.com/charmbracelet/lipgloss` are added to the import block

## Tests

- **Given** a request that completes successfully, **When** the response is printed, **Then** a `─` separator line appears between the response output and the re-appearing selector
- **Given** `--silent` mode, **When** a request completes, **Then** the separator still appears (no special-casing needed for v1)
- **Given** a request that errors, **When** the error is printed to stderr and the loop continues, **Then** no separator is printed (separator only follows successful `output.Print` calls)
