# Tasks: Multipart File Upload

**Spec:** [../spec.md](../spec.md)
**Plan:** [../plan.md](../plan.md)
**Total tasks:** 4
**Generated:** 2026-03-21

---

## Execution Waves

### Wave 1 — Type Foundation
_No dependencies. Start here._

| Task ID | File | Description | Complexity |
|---------|------|-------------|------------|
| us001-01 | [us001-01-add-files-field-to-type.md](./us001-01-add-files-field-to-type.md) | Add `Files` field to `RequestFile` struct | S |

### Wave 2 — Validation and Interpolation
_Requires Wave 1 complete. Both tasks are independent and can run in parallel._

| Task ID | File | Description | Complexity |
|---------|------|-------------|------------|
| us001-02 | [us001-02-add-loader-conflict-validation.md](./us001-02-add-loader-conflict-validation.md) | Validate `files` + string `body` conflict in YAML loader | S |
| us004-01 | [us004-01-interpolate-file-paths.md](./us004-01-interpolate-file-paths.md) | Interpolate `${VAR}` in file paths in `ApplyToRequest` | S |

### Wave 3 — Runner
_Requires Wave 2 complete._

| Task ID | File | Description | Complexity |
|---------|------|-------------|------------|
| us001-03 | [us001-03-implement-multipart-runner.md](./us001-03-implement-multipart-runner.md) | Build `buildMultipart` and update `Run` to handle file uploads | M |

---

## Full Task List

| Task ID | Story | Description | Wave | Parallelizable | Complexity | Status |
|---------|-------|-------------|------|----------------|------------|--------|
| us001-01 | US-001, US-002 | Add `Files` field to `RequestFile` | 1 | Yes | S | Pending |
| us001-02 | US-003 | Loader conflict validation | 2 | Yes | S | Pending |
| us004-01 | US-004 | Interpolate file paths | 2 | Yes | S | Pending |
| us001-03 | US-001, US-002, US-003 | Multipart runner implementation | 3 | No | M | Pending |

---

## Dependency Graph

```
us001-01 ──┬──► us001-02 ──┐
           │                ├──► us001-03
           └──► us004-01 ──┘
```

---

## Story Coverage

| Story | Priority | Tasks | Coverage |
|-------|----------|-------|----------|
| US-001 Upload single file | Must Have | us001-01, us001-03 | ✓ Full |
| US-002 Upload multiple files | Must Have | us001-01, us001-03 | ✓ Full |
| US-003 Mix files + form fields | Should Have | us001-02, us001-03 | ✓ Full |
| US-004 Interpolate file paths | Should Have | us004-01, us001-03 | ✓ Full |
