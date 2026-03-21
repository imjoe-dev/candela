# Setup Project Structure and Cobra Skeleton

**ID:** infra-01
**Story:** Infrastructure
**Status:** Pending
**Parallelizable:** Yes
**Complexity:** S
**Wave:** 1

---

## Description

Initialize the Go module, install all third-party dependencies, and scaffold the full directory structure defined in `plan.md § Project Structure`. Create `main.go` and the cobra root command (`cmd/root.go`) with the global `--env` flag and version information. Create empty stub files for `cmd/run.go` and `cmd/browse.go` so the package compiles from the start.

## Requirements

### Depends On
- None

### Inputs
- `plan.md § Project Structure` — canonical directory layout
- `plan.md § Tech Stack` — dependency list with versions

### Outputs
- Compilable Go module at repo root (`go.mod`, `go.sum`)
- `main.go` — calls `cmd.Execute()`
- `cmd/root.go` — cobra root with `--env` string flag (default: `.env`)
- `cmd/run.go` — stub `run` subcommand (no logic yet)
- `cmd/browse.go` — stub `browse` subcommand (no logic yet)
- `internal/` directory tree with empty `doc.go` or stub files in each package

## Acceptance Criteria

- [ ] `go build ./...` succeeds with no errors from a clean clone
- [ ] `go run . --help` prints the root help text listing `run` and `browse` subcommands
- [ ] `go run . run --help` and `go run . browse --help` print subcommand help without errors
- [ ] `go.mod` declares the module name `github.com/imjoe-dev/candela` and Go 1.26
- [ ] All dependencies from the plan (cobra, bubbletea, huh, lipgloss, yaml.v3, godotenv) are present in `go.mod`
- [ ] `internal/` subdirectories (`loader`, `env`, `interpolate`, `runner`, `output`, `browser`) exist and are importable
