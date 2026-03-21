# Implement `candela browse` Command

**ID:** us005-02
**Story:** US-005
**Status:** Pending
**Parallelizable:** No
**Complexity:** M
**Wave:** 5

---

## Description

Implement the `candela browse <dir>` cobra subcommand in `cmd/browse.go`. This command loads a collection from a directory, presents the interactive `huh.Select` browser, and runs the selected request using the same pipeline as `candela run`. Output flags are identical to `run`. If the user selects an entry with a parse error, print the error and exit with code 1. If the user cancels the TUI, exit cleanly with code 0.

## Requirements

### Depends On
- `infra-01`: cobra root and `cmd/browse.go` stub must exist
- `us001-01`: `loader.LoadCollection`
- `us002-01`: `env.Load`
- `us002-02`: `interpolate.ApplyToRequest`
- `us001-02`: `runner.Run`
- `us001-03`: `output.Print`
- `us005-01`: `browser.Select`

### Inputs
- Positional arg: `<dir>` — path to a directory containing `.yaml` / `.yml` files
- Global flag: `--env string` — custom `.env` file path
- Local flags: `--raw`, `--only-body`, `--only-status`, `--silent` (same as `run`)

### Outputs
- Working `candela browse` subcommand
- Exit code `0` on completed request or user cancellation
- Exit code `1` on tool errors (directory not found, selected entry has parse error, network error)

## Acceptance Criteria

- [ ] `candela browse <dir>` walks the directory and presents the interactive file list
- [ ] `candela browse --help` lists all flags with descriptions
- [ ] If `<dir>` does not exist, prints `error: directory not found: <path>` and exits with code 1
- [ ] If the directory contains no `.yaml` / `.yml` files, prints a helpful message and exits with code 1
- [ ] Folder structure is reflected in the displayed list (e.g., `auth/login.yaml`, `users/create.yaml`)
- [ ] Files with parse errors are shown in the list with a `[parse error]` label
- [ ] Selecting a parse-error entry prints the parse error and exits with code 1
- [ ] After selection, the chosen request is executed exactly as `candela run` would
- [ ] If the user cancels (Ctrl+C / Escape), exits cleanly with code 0 and prints nothing
- [ ] All output flags work identically to `candela run`

## Tests

- **Given** a directory with 3 valid request files, **When** `candela browse <dir>` is called and the user selects one, **Then** the request runs and the response is printed
- **Given** a directory that does not exist, **When** `candela browse <missing>` is called, **Then** exits with code 1 and a clear error message
- **Given** a directory with no YAML files, **When** `candela browse <dir>` is called, **Then** exits with code 1 and a message indicating no requests were found
- **Given** a directory with one valid and one malformed YAML file, **When** the list is rendered, **Then** both entries appear; the malformed one is labeled `[parse error]`
- **Given** the user selects the `[parse error]` entry, **When** the selection is confirmed, **Then** prints the parse error and exits with code 1
- **Given** the user presses Ctrl+C at the selection prompt, **When** `browse` returns, **Then** exits with code 0 and no output
