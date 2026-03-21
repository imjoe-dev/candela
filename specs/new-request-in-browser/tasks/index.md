# Tasks: Multiple Requests in Browser Mode

**Spec:** [../spec.md](../spec.md)
**Plan:** [../plan.md](../plan.md)
**Total tasks:** 2
**Generated:** 2026-03-21

---

## Execution Waves

Tasks within the same wave can be worked on in parallel. Complete all tasks in a wave before starting the next.

### Wave 1 — Session Loop
_No dependencies. Start here._

| Task ID | File | Description | Complexity |
|---------|------|-------------|------------|
| us001-01 | [us001-01-implement-browse-session-loop.md](./us001-01-implement-browse-session-loop.md) | Wrap browse flow in a for loop; errors continue, cancel breaks | S |

### Wave 2 — Visual Polish
_Requires Wave 1 complete._

| Task ID | File | Description | Complexity |
|---------|------|-------------|------------|
| us001-02 | [us001-02-add-response-separator.md](./us001-02-add-response-separator.md) | Add lipgloss horizontal rule between response and selector | S |

---

## Full Task List

| Task ID | Story | Description | Wave | Parallelizable | Complexity | Status |
|---------|-------|-------------|------|----------------|------------|--------|
| us001-01 | US-001, US-002, US-003 | Implement browse session loop | 1 | Yes | S | Done |
| us001-02 | US-001 | Add response separator | 2 | No | S | Done |

---

## Dependency Graph

```
us001-01 ──► us001-02
```

---

## Story Coverage

| Story | Priority | Tasks | Coverage |
|-------|----------|-------|----------|
| US-001 Return to selector after request | Must Have | us001-01, us001-02 | ✓ Full |
| US-002 Exit session explicitly | Must Have | us001-01 | ✓ Full |
| US-003 Errors don't kill the session | Should Have | us001-01 | ✓ Full |
