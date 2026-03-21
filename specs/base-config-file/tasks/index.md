# Tasks: Base Config File

**Spec:** [../spec.md](../spec.md)
**Plan:** [../plan.md](../plan.md)
**Total tasks:** 3
**Generated:** 2026-03-21

---

## Execution Waves

Tasks within the same wave can be worked on in parallel. Complete all tasks in a wave before starting the next.

### Wave 1 — Config Package
_No dependencies. Start here._

| Task ID | File | Description | Complexity |
|---------|------|-------------|------------|
| us001-01 | [us001-01-implement-config-package.md](./us001-01-implement-config-package.md) | Create `internal/config` with Load, MergeIntoRequest, joinURL | M |

### Wave 2 — Command Integration
_Requires Wave 1 complete. Both tasks are independent and can run in parallel._

| Task ID | File | Description | Complexity |
|---------|------|-------------|------------|
| us001-02 | [us001-02-integrate-config-into-run.md](./us001-02-integrate-config-into-run.md) | Wire config load + merge into `cmd/run.go` | S |
| us001-03 | [us001-03-integrate-config-into-browse.md](./us001-03-integrate-config-into-browse.md) | Wire config load + merge into `cmd/browse.go` | S |

---

## Full Task List

| Task ID | Story | Description | Wave | Parallelizable | Complexity | Status |
|---------|-------|-------------|------|----------------|------------|--------|
| us001-01 | US-001–005 | Implement `internal/config` package | 1 | Yes | M | Done |
| us001-02 | US-001–005 | Integrate config into `cmd/run.go` | 2 | Yes | S | Done |
| us001-03 | US-001–005 | Integrate config into `cmd/browse.go` | 2 | Yes | S | Done |

---

## Dependency Graph

```
us001-01 ─┬─► us001-02
           └─► us001-03
```

---

## Story Coverage

| Story | Priority | Tasks | Coverage |
|-------|----------|-------|----------|
| US-001 Auto-load config | Must Have | us001-01, us001-02, us001-03 | ✓ Full |
| US-002 Base URL prepend | Must Have | us001-01, us001-02, us001-03 | ✓ Full |
| US-003 Default headers | Must Have | us001-01, us001-02, us001-03 | ✓ Full |
| US-004 `${VAR}` in config | Must Have | us001-01 (merge-before-interpolate pipeline) | ✓ Full |
| US-005 Parse error reporting | Must Have | us001-01, us001-02, us001-03 | ✓ Full |
