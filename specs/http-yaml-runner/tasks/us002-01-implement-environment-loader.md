# Implement Environment Loader

**ID:** us002-01
**Story:** US-002
**Status:** Pending
**Parallelizable:** Yes
**Complexity:** S
**Wave:** 2

---

## Description

Implement `internal/env/env.go` — a function that builds an `Environment` map by merging a `.env` file with `os.Environ()`. Shell environment variables take precedence over file values. If no `.env` file is found at the default location (working directory), the function proceeds silently with only shell env. If a custom path is provided via `--env` and the file does not exist, the function returns an error.

## Requirements

### Depends On
- `infra-01`: `internal/env/` package must exist
- `infra-02`: `Environment` type must be defined

### Inputs
- `internal/types.Environment` — output type
- `godotenv` — .env file parser
- `envFilePath string` — explicit path from `--env` flag, or `""` for auto-detection

### Outputs
- `internal/env.Load(envFilePath string) (types.Environment, error)` — merged environment map

## Acceptance Criteria

- [ ] When no `.env` file exists and `envFilePath` is `""`, `Load` returns the shell environment with no error
- [ ] When a `.env` file exists in the working directory and `envFilePath` is `""`, its values are included in the result
- [ ] Shell environment variables override `.env` file values for the same key
- [ ] When `envFilePath` is explicitly set and the file does not exist, `Load` returns an error naming the missing file
- [ ] Returned `Environment` map contains all variables from both sources merged correctly
- [ ] No `.env` values appear in any error messages (key names are safe to include; values are not)

## Tests

- **Given** a `.env` file with `TOKEN=abc` and shell env without `TOKEN`, **When** `Load("")` is called, **Then** the result contains `TOKEN=abc`
- **Given** a `.env` file with `TOKEN=from_file` and shell env with `TOKEN=from_shell`, **When** `Load("")` is called, **Then** the result contains `TOKEN=from_shell`
- **Given** no `.env` file in the working directory, **When** `Load("")` is called, **Then** returns shell env with no error
- **Given** `envFilePath` is set to a path that does not exist, **When** `Load(path)` is called, **Then** returns an error mentioning the file path
- **Given** `envFilePath` is a valid custom `.env` file, **When** `Load(path)` is called, **Then** values from that file are loaded correctly
