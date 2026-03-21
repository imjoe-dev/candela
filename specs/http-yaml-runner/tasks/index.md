# Tasks: HTTP YAML Runner CLI

**Spec:** [../spec.md](../spec.md)
**Plan:** [../plan.md](../plan.md)
**Total tasks:** 10
**Generated:** 2026-03-20

---

## Execution Waves

### Wave 1 — Foundation
_No dependencies. All tasks can start immediately and in parallel._

| Task ID | File | Description | Complexity |
|---------|------|-------------|------------|
| infra-01 | [infra-01-setup-project-structure.md](./infra-01-setup-project-structure.md) | Initialize Go module, scaffold directories, cobra skeleton | S |
| infra-02 | [infra-02-define-core-types.md](./infra-02-define-core-types.md) | Define all canonical types (RequestFile, Environment, Response, Collection) | S |
| infra-03 | [infra-03-configure-goreleaser.md](./infra-03-configure-goreleaser.md) | goreleaser config + GitHub Actions release workflow | S |

### Wave 2 — Internal Packages
_Requires Wave 1 complete. All three tasks are independent and can run in parallel._

| Task ID | File | Description | Complexity |
|---------|------|-------------|------------|
| us001-01 | [us001-01-implement-yaml-loader.md](./us001-01-implement-yaml-loader.md) | Parse RequestFile from YAML; walk directory into Collection | M |
| us002-01 | [us002-01-implement-environment-loader.md](./us002-01-implement-environment-loader.md) | Load .env file + shell env into Environment map | S |
| us002-02 | [us002-02-implement-variable-interpolation.md](./us002-02-implement-variable-interpolation.md) | ${VAR} interpolation via os.Expand with missing-var error collection | S |

### Wave 3 — Execution Layer
_Requires Wave 2 complete. Both tasks are independent._

| Task ID | File | Description | Complexity |
|---------|------|-------------|------------|
| us001-02 | [us001-02-implement-http-runner.md](./us001-02-implement-http-runner.md) | Build and execute net/http request from RequestFile → Response | M |

### Wave 4 — Output and UI
_Requires Wave 3 complete. Both tasks are independent._

| Task ID | File | Description | Complexity |
|---------|------|-------------|------------|
| us001-03 | [us001-03-implement-output-formatter.md](./us001-03-implement-output-formatter.md) | Format and print Response; JSON pretty-print, colors, output flags | M |
| us005-01 | [us005-01-implement-browser-tui.md](./us005-01-implement-browser-tui.md) | huh Select TUI for interactive collection browsing | M |

### Wave 5 — CLI Commands
_Requires Wave 4 complete. Both tasks are independent._

| Task ID | File | Description | Complexity |
|---------|------|-------------|------------|
| us001-04 | [us001-04-implement-run-command.md](./us001-04-implement-run-command.md) | Wire `candela run <file>` cobra subcommand end-to-end | M |
| us005-02 | [us005-02-implement-browse-command.md](./us005-02-implement-browse-command.md) | Wire `candela browse <dir>` cobra subcommand end-to-end | M |

---

## Full Task List

| Task ID | Story | Description | Wave | Parallelizable | Complexity | Status |
|---------|-------|-------------|------|----------------|------------|--------|
| infra-01 | Infrastructure | Setup project structure + cobra skeleton | 1 | Yes | S | Pending |
| infra-02 | Infrastructure | Define core types | 1 | Yes | S | Pending |
| infra-03 | Infrastructure | Configure goreleaser | 1 | Yes | S | Pending |
| us001-01 | US-001, US-003, US-004, US-006 | Implement YAML loader | 2 | Yes | M | Pending |
| us002-01 | US-002 | Implement environment loader | 2 | Yes | S | Pending |
| us002-02 | US-002 | Implement variable interpolation | 2 | Yes | S | Pending |
| us001-02 | US-001, US-003, US-004, US-006 | Implement HTTP runner | 3 | Yes | M | Pending |
| us001-03 | US-001, US-007, US-008 | Implement output formatter | 4 | Yes | M | Pending |
| us005-01 | US-005 | Implement browser TUI | 4 | Yes | M | Pending |
| us001-04 | US-001 – US-004, US-006 – US-008 | Implement `candela run` command | 5 | No | M | Pending |
| us005-02 | US-005 | Implement `candela browse` command | 5 | No | M | Pending |

---

## Dependency Graph

```
infra-01 ──┐
infra-02 ──┼──► us001-01 ──┐
           │                ├──► us001-02 ──► us001-03 ──► us001-04
           │   us002-01 ──┐ │                us005-01 ──► us005-02
           └──► us002-02 ──┘
infra-03 (independent, no downstream deps in v1)
```

---

## Story Coverage

| Story | Priority | Tasks | Coverage |
|-------|----------|-------|----------|
| US-001 Run single file | Must Have | us001-01, us001-02, us001-03, us001-04 | ✓ Full |
| US-002 Env var interpolation | Must Have | us002-01, us002-02, us001-04 | ✓ Full |
| US-003 Request headers | Must Have | us001-01 (parse), us001-02 (execute) | ✓ Full |
| US-004 Request body | Must Have | us001-01 (parse), us001-02 (serialize + execute) | ✓ Full |
| US-005 Browse folder | Must Have | us001-01 (collection), us005-01 (TUI), us005-02 (command) | ✓ Full |
| US-006 Query parameters | Should Have | us001-01 (parse), us001-02 (append to URL) | ✓ Full |
| US-007 Pretty-print JSON | Should Have | us001-03 (output formatter) | ✓ Full |
| US-008 Filter output flags | Could Have | us001-03 (output formatter), us001-04, us005-02 | ✓ Full |
