# Plan: Multiple Requests in Browser Mode

**Spec:** [./spec.md](./spec.md)
**Research:** [./research.md](./research.md)
**Status:** Draft
**Created:** 2026-03-21
**Version:** 1.0

---

## 1. Overview

This plan covers a minimal control-flow change to `cmd/browse.go`. The one-shot select → run → print sequence is wrapped in a `for` loop so the session stays alive after each request. The loop exits only on `ErrCancelled` (Escape / Ctrl+C). Errors during any step are printed to stderr and the loop continues. A `lipgloss`-styled horizontal rule is printed after each response before the selector re-appears.

No new packages, types, or packages are introduced. The change touches a single file.

## 2. Tech Stack

| Layer | Decision | Version | Rationale |
|-------|----------|---------|-----------|
| Language | Go | 1.26 | Existing — fixed by project |
| CLI Framework | cobra | v1.10.2 | Existing — fixed by project |
| TUI | charmbracelet/huh + bubbletea | v1.0.0 / v1.3.6 | Existing — `browser.Select()` is safe to call in a loop |
| Styling | charmbracelet/lipgloss | v1.1.0 | Existing — used for the separator rule |

## 3. Data Models

No new data models. Existing types are unchanged:

```go
// internal/types/types.go — unchanged

type Collection struct {
    RootPath string
    Entries  []CollectionEntry
}

type CollectionEntry struct {
    RelPath    string
    AbsPath    string
    Request    *RequestFile
    ParseError error
}
```

## 4. Database Schema

Not applicable — no persistent storage.

## 5. API Surface

Not applicable — CLI tool only.

## 6. Implementation

### 6.1 File changed

**`cmd/browse.go`** — only this file changes.

### 6.2 New control flow

Replace the current linear flow (steps 3–8) with a `for` loop. The collection is loaded once before the loop (step 1–2 are unchanged).

```
for {
    ┌─ browser.Select(col) ─────────────────────────────────┐
    │  ErrCancelled → break (exit loop, return nil)          │
    │  other error  → print to stderr, continue              │
    └───────────────────────────────────────────────────────┘
    ┌─ entry.ParseError != nil ─────────────────────────────┐
    │  print to stderr, continue                             │
    └───────────────────────────────────────────────────────┘
    ┌─ interpolate.ApplyToRequest ──────────────────────────┐
    │  error → print to stderr, continue                     │
    └───────────────────────────────────────────────────────┘
    ┌─ runner.Run ──────────────────────────────────────────┐
    │  error → print to stderr, continue                     │
    └───────────────────────────────────────────────────────┘
    output.Print(os.Stdout, resp, browseOpts)
    printSeparator()   ← new: lipgloss horizontal rule
}
return nil
```

### 6.3 Separator implementation

Add a package-level helper (unexported, in `cmd/browse.go`):

```go
func printSeparator() {
    rule := lipgloss.NewStyle().
        Foreground(lipgloss.Color("240")).
        Render(strings.Repeat("─", 40))
    fmt.Println(rule)
}
```

The separator is printed **after** `output.Print` and **before** the next `browser.Select` call, so the response is fully visible before the TUI takes over the terminal.

### 6.4 Environment loading

`env.Load` is called **once before the loop**, not on every iteration. Environment is fixed for the duration of the session (consistent with the spec constraint: no changes to environment loading).

### 6.5 Exit code behavior

- **User cancels (Escape / Ctrl+C):** loop breaks → `RunE` returns `nil` → cobra exits with code `0`. The existing `os.Exit(0)` inside the `ErrCancelled` branch is removed; the natural return handles it.
- **All other errors:** `continue` — process does not exit.

### 6.6 Complete rewritten `RunE` body

```go
RunE: func(cmd *cobra.Command, args []string) error {
    // 1. Load collection once.
    col, err := loader.LoadCollection(args[0])
    if err != nil {
        fmt.Fprintf(os.Stderr, "error: %s\n", err)
        os.Exit(1)
    }

    if len(col.Entries) == 0 {
        fmt.Fprintf(os.Stderr, "error: no .yaml or .yml request files found in %s\n", args[0])
        os.Exit(1)
    }

    // 2. Load environment once.
    environment, err := env.Load(envFile)
    if err != nil {
        fmt.Fprintf(os.Stderr, "error: %s\n", err)
        os.Exit(1)
    }

    // 3. Run session loop.
    for {
        entry, err := browser.Select(col)
        if err != nil {
            if errors.Is(err, browser.ErrCancelled) {
                break
            }
            fmt.Fprintf(os.Stderr, "error: %s\n", err)
            continue
        }

        if entry.ParseError != nil {
            fmt.Fprintf(os.Stderr, "error: %s\n", entry.ParseError)
            continue
        }

        resolved, err := interpolate.ApplyToRequest(entry.Request, environment)
        if err != nil {
            fmt.Fprintf(os.Stderr, "error: %s\n", err)
            continue
        }

        version := cmd.Root().Version
        resp, err := runner.Run(resolved, version, 30*time.Second)
        if err != nil {
            fmt.Fprintf(os.Stderr, "error: %s\n", err)
            continue
        }

        output.Print(os.Stdout, resp, browseOpts)
        printSeparator()
    }

    return nil
},
```

### 6.7 Required import additions

`cmd/browse.go` needs two additions to its import block:

```go
"strings"

"github.com/charmbracelet/lipgloss"
```

Both are already present in the module — no `go get` needed.

## 7. Security Plan

Not applicable — no new user-facing input surface, no auth, no network-facing changes.

Input sanitization note: environment variable loading and request execution are unchanged. The loop does not introduce any new injection surface.

## 8. Concurrency & Load

Not applicable — single-threaded CLI session. Requests are executed sequentially within the loop.

The loop accumulates no state between iterations. `env.Load` result is a plain `map[string]string` passed by value to `interpolate.ApplyToRequest` — no shared mutable state across iterations.

## 9. Technical Decisions

### Move `env.Load` outside the loop
**Decision:** Load the environment once before the loop starts, not on each iteration.
**Alternatives considered:** Reload on every iteration (would pick up changes to `.env` mid-session).
**Rationale:** Consistent with the spec constraint ("no changes to environment loading") and avoids I/O on every request. A developer who needs fresh env values can restart the session.
**Tradeoffs accepted:** Changes to `.env` during a session are not reflected until restart.

### `continue` on all non-cancel errors
**Decision:** All errors within the loop body print to stderr and continue to the next iteration rather than calling `os.Exit(1)`.
**Alternatives considered:** Exit on hard errors (parse failure, network error); offer a retry prompt.
**Rationale:** Spec US-003 explicitly requires that errors do not kill the session. `continue` is the minimal implementation. A retry prompt would require additional TUI state.
**Tradeoffs accepted:** A persistent error (e.g., a broken request file) will silently keep looping if the user keeps selecting it — but the error message is always visible.

### Separator printed unconditionally
**Decision:** The `printSeparator()` call is unconditional — it always runs after a successful response print.
**Alternatives considered:** Skip separator when `--silent` is active; skip if `--only-status`.
**Rationale:** The separator helps the user identify where the TUI begins regardless of output mode. Even in `--only-status` mode, the single-line status and the selector benefit from visual separation.
**Tradeoffs accepted:** In `--silent` mode (no response output), a separator still appears — a minor visual oddity for an edge case.

## 10. Open Questions & Risks

- [ ] **Separator in `--silent` mode:** A separator appears even when no response output is printed (`--silent` flag). If this feels wrong, the fix is one conditional: `if !browseOpts.Silent { printSeparator() }`. Defer to implementation review.

---

*Spec: [./spec.md](./spec.md) | Research: [./research.md](./research.md)*
