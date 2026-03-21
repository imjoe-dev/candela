# Research: Multiple Requests in Browser Mode

**Spec:** `specs/new-request-in-browser/spec.md`
**Created:** 2026-03-21
**Status:** Draft

---

## Overview

This spec is a pure control-flow change to an existing, fully-specified Go CLI project. There are no new dependencies, databases, frameworks, or infrastructure decisions to make. The only relevant decision areas are: (1) loop control flow pattern in Go, (2) visual separator implementation using the existing `lipgloss` stack, and (3) error handling strategy within the loop. Language, runtime, CLI framework, and TUI library are all fixed by the existing codebase.

---

## Decision Areas

### 1. Loop Control Flow Pattern

**Why this matters for this spec:** The core change is converting a one-shot execute-and-exit into a persistent session loop. The pattern chosen affects readability, early-exit clarity, and whether state can accidentally leak between iterations.

#### Options

##### Option A — `for` loop with `break` on `ErrCancelled`

```go
for {
    entry, err := browser.Select(col)
    if errors.Is(err, browser.ErrCancelled) {
        break
    }
    // ... run request
}
```

- **Pros:**
  - Idiomatic Go — explicit `break` on the sentinel error is clear and immediately readable
  - No iteration state carries over; each loop body is independent
  - Consistent with how `ErrCancelled` is already handled in the current code
- **Cons:**
  - None for this use case
- **Findings:** Standard Go pattern for interactive CLI loops. No gotchas.

##### Option B — Tail recursion

- **Pros:** None meaningful here
- **Cons:** Grows the stack on every request; not idiomatic Go; no early-exit clarity advantage
- **Findings:** Rejected immediately — Go does not optimize tail calls.

#### Recommendation

**Use a `for` loop with `break` on `ErrCancelled`.** It is idiomatic, stack-safe, and maps directly to the existing error sentinel already in use. The loop body is already written — only the wrapping structure changes.

---

### 2. Visual Separator Between Response and Selector

**Why this matters for this spec:** The spec requires a visible boundary between the printed HTTP response and the re-appearing TUI selector so the user can tell where one request ends and the next begins.

#### Options

##### Option A — `lipgloss` styled rule

Use the existing `lipgloss` dependency (already imported in the project) to render a horizontal separator with a muted color.

```go
rule := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render(strings.Repeat("─", 40))
fmt.Println(rule)
```

- **Pros:**
  - Consistent with the existing visual style of the TUI
  - Respects terminal width if paired with `lipgloss.Width`
  - `lipgloss` is already a dependency — zero new imports
- **Cons:**
  - Requires one extra `strings` import (already in stdlib)

##### Option B — Plain `fmt.Println` with dashes

```go
fmt.Println("\n" + strings.Repeat("-", 40))
```

- **Pros:** Trivially simple
- **Cons:** Visually inconsistent with the styled TUI; ignores `NO_COLOR` environment handling already managed by lipgloss

#### Recommendation

**Use a `lipgloss` styled horizontal rule.** It integrates with the existing style system and respects terminal capabilities. The implementation is one line and adds no new dependency.

---

### 3. Error Handling Strategy Within the Loop

**Why this matters for this spec:** US-003 requires that errors (parse errors, interpolation failures, network errors) do not terminate the session — they should print to stderr and continue to the next iteration.

#### Options

##### Option A — `continue` after printing error to stderr

```go
if entry.ParseError != nil {
    fmt.Fprintf(os.Stderr, "error: %s\n", entry.ParseError)
    continue
}
```

- **Pros:**
  - Exactly mirrors the current error formatting convention (`error: <msg>` to stderr)
  - Session stays alive; user sees the error and is returned to the selector
  - No new error type or wrapper needed
- **Cons:**
  - None

##### Option B — Accumulate errors and display summary

- **Pros:** None for a CLI tool; adds unnecessary complexity
- **Cons:** Delays feedback; not what users expect from a terminal tool

#### Recommendation

**Use `continue` with `fmt.Fprintf(os.Stderr, ...)` matching the existing error format.** This is the minimal, consistent approach and aligns with the current convention in `cmd/browse.go` and `cmd/run.go`.

---

## Stack Recommendation Summary

| Decision Area | Recommendation | Details | Rationale |
|---------------|---------------|---------|-----------|
| Loop pattern | `for` loop + `break` on `ErrCancelled` | stdlib Go | Idiomatic, stack-safe, maps to existing sentinel |
| Visual separator | `lipgloss` styled horizontal rule | lipgloss v1.1.0 (existing) | Consistent with TUI style, zero new dependencies |
| Error handling | `continue` + `fmt.Fprintf(os.Stderr)` | stdlib Go | Matches existing error format convention |

---

## Key Considerations for /plan

- [ ] **TUI state safety (confirmed):** `browser.Select()` constructs a new `huh.Form` and `tea.Program` on every call — no shared state between loop iterations. Safe to call in a loop without any teardown or reset logic.
- [ ] **Separator placement:** The separator should be printed *after* `output.Print()` and *before* `browser.Select()` re-runs — not before the response. This ensures the response is fully visible before the TUI takes over the terminal.
- [ ] **Exit code on cancel:** The existing `os.Exit(0)` on `ErrCancelled` should move inside the loop break — the outer `RunE` return should remain `nil` to let cobra handle exit cleanly.

---

*Next step: Run `/plan specs/new-request-in-browser/spec.md` to generate a technical implementation plan using this research.*
