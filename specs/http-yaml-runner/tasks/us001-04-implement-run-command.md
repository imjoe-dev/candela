# Implement `candela run` Command

**ID:** us001-04
**Story:** US-001, US-002, US-003, US-004, US-006, US-007, US-008
**Status:** Pending
**Parallelizable:** No
**Complexity:** M
**Wave:** 5

---

## Description

Implement the `candela run <file>` cobra subcommand in `cmd/run.go`. This command wires together all internal packages in the correct order: load environment → parse YAML → interpolate variables → execute HTTP request → print response. Register all output flags (`--raw`, `--only-body`, `--only-status`, `--silent`). Handle errors at each step with clear, actionable messages and exit code `1`.

## Requirements

### Depends On
- `infra-01`: cobra root and `cmd/run.go` stub must exist
- `us001-01`: `loader.LoadFile`
- `us002-01`: `env.Load`
- `us002-02`: `interpolate.ApplyToRequest`
- `us001-02`: `runner.Run`
- `us001-03`: `output.Print`

### Inputs
- Positional arg: `<file>` — path to a `.yaml` / `.yml` request file
- Global flag: `--env string` — custom `.env` file path (from root command)
- Local flags: `--raw`, `--only-body`, `--only-status`, `--silent`

### Outputs
- Working `candela run` subcommand
- Exit code `0` on any completed HTTP request
- Exit code `1` on tool errors (file not found, parse error, missing variable, network error)

## Acceptance Criteria

- [ ] `candela run <file>` executes the request and prints the response per output flags
- [ ] `candela run --help` lists all flags with descriptions
- [ ] If `<file>` does not exist, prints `error: file not found: <path>` and exits with code 1
- [ ] If YAML parsing fails, prints the error with file path and line number, exits with code 1
- [ ] If a variable is undefined, prints all missing variable names in one error message, exits with code 1; no variable values are printed
- [ ] If the HTTP request fails (network error, timeout), prints a descriptive error and exits with code 1
- [ ] A successful HTTP response (any status code including 4xx/5xx) exits with code 0
- [ ] `--raw`, `--only-body`, `--only-status`, `--silent` flags are wired to `output.Options` correctly
- [ ] The `--env` flag from the root command is passed to `env.Load`

## Tests

- **Given** a valid request file and a running test server, **When** `candela run <file>` is executed, **Then** exits with code 0 and prints the response
- **Given** a path to a non-existent file, **When** `candela run <missing>` is executed, **Then** exits with code 1 and prints a "file not found" message
- **Given** a request file referencing `${MISSING_VAR}`, **When** `candela run <file>` is executed with no env, **Then** exits with code 1 and names the missing variable (not its value)
- **Given** a valid request file and `--only-status`, **When** `candela run <file> --only-status` is executed, **Then** prints only the status code and exits 0
- **Given** a server returning 404, **When** `candela run <file>` is executed, **Then** exits with code 0 (HTTP errors are not tool errors)
