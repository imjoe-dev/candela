# Spec: Multiple Requests in Browser Mode

**Status:** Draft
**Created:** 2026-03-21
**Version:** 1.0

---

## 1. Overview

When a user runs `candela browse` and selects a request, the CLI executes it, prints the response, and immediately exits. This forces users to restart the browser every time they want to run another request, breaking the workflow for developers who need to fire several requests in a row (e.g., create a resource, then fetch it, then delete it). This feature keeps the browser alive after each request completes so users can run as many requests as they want in a single session.

## 2. Goals

- After a request runs, the user is returned to the interactive request selector
- Users can run multiple requests in sequence without restarting the CLI
- The session ends only when the user explicitly quits (Escape or Ctrl+C)
- The response output is preserved in the terminal between selections so users can scroll back

## 3. Non-Goals

- Persisting or replaying request history across sessions
- Running multiple requests in parallel or in a defined sequence/chain
- Any changes to the request format, YAML structure, or environment loading

## 4. Roles & Actors

| Role | Description |
|------|-------------|
| Developer | A user running `candela browse` to interactively test HTTP endpoints during local development |

## 5. Domain Model

No new entities are introduced. The existing `Collection` and `CollectionEntry` types are sufficient.

The behavioral change is purely in the control flow of the `browse` command: the select → run → print cycle becomes a loop instead of a one-shot flow.

## 6. User Stories

### [US-001] Return to the selector after a request completes

**Priority:** Must Have
**Actor:** Developer

> As a developer, I want to be returned to the request selector after a request finishes so that I can run another request without restarting the CLI.

**Acceptance Criteria:**
- [ ] After the response is printed, the interactive selector is re-displayed
- [ ] The same collection (directory) is used for each iteration — no reload of the selector after each run
- [ ] The previously selected request is not pre-selected by default on return (selector starts fresh each iteration)

---

### [US-002] Exit the browser session explicitly

**Priority:** Must Have
**Actor:** Developer

> As a developer, I want to quit the browser session when I'm done so that the CLI exits cleanly.

**Acceptance Criteria:**
- [ ] Pressing Escape or Ctrl+C on the selector screen exits the CLI with code `0`
- [ ] The exit path is consistent with the existing `ErrCancelled` behavior
- [ ] No changes are needed to the quit interaction — it already works; it just needs to remain the only way to exit the loop

---

### [US-003] Errors during a request do not kill the session

**Priority:** Should Have
**Actor:** Developer

> As a developer, I want to be returned to the selector even when a request fails so that I can choose a different request or try again.

**Acceptance Criteria:**
- [ ] If a selected entry has a parse error, the error is printed to stderr and the selector is re-displayed
- [ ] If variable interpolation fails (undefined variables), the error is printed to stderr and the selector is re-displayed
- [ ] If the HTTP request itself fails (network error, timeout), the error is printed to stderr and the selector is re-displayed
- [ ] In all error cases, exit code `1` is NOT used — the process continues

---

## 7. Constraints

- The collection is loaded once at startup; the directory is not re-scanned between iterations
- All existing flags (`--raw`, `--only-body`, `--only-status`, `--silent`, `--env`) continue to work and apply to every request run within the session
- The change is isolated to `cmd/browse.go` — no changes to `internal/browser`, `internal/runner`, or other packages are expected

## 8. Non-Functional Requirements

| Category | Requirement |
|----------|-------------|
| Usability | Response output must be visible in the terminal before the selector re-appears, so the user can read it before interacting again |
| Reliability | The loop must not accumulate state between iterations that could cause memory growth in long-running sessions |

## 9. Open Questions

*All questions resolved.*

| Question | Decision |
|----------|----------|
| Re-scan directory on each loop iteration? | No — collection is loaded once at startup |
| Print a visual separator between response and re-appearing selector? | Yes — a separator is printed after each response before the selector re-appears |

---

*Next step: Run `/plan specs/new-request-in-browser/spec.md` to generate a technical implementation plan.*
