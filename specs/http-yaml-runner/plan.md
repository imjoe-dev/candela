# Plan: HTTP YAML Runner CLI

**Spec:** [./spec.md](./spec.md)
**Research:** [./research.md](./research.md)
**Status:** Draft
**Created:** 2026-03-20
**Version:** 1.0

---

## 1. Overview

Candela is a Go CLI tool that reads HTTP requests from YAML files, interpolates environment variables, executes the requests via Go's `net/http` stdlib, and prints responses to the terminal. The tool supports two modes: running a single request file directly (`candela run <file>`) and browsing a folder of requests interactively (`candela browse <dir>`). Distribution targets macOS (arm64 + amd64) via goreleaser and GitHub Releases for v1.

---

## 2. Tech Stack

| Layer | Decision | Version | Rationale |
|-------|----------|---------|-----------|
| Language | Go | 1.26 | Sub-20ms startup (100ms NFR), single static binary, proven CLI ecosystem |
| CLI Framework | cobra | v1.8+ | De facto Go CLI standard; multi-subcommand + auto `--help` (explicit NFR) |
| Interactive TUI | huh | v2.0.3 | High-level `Select` component covers folder browser (US-005) with minimal code |
| TUI Engine | bubbletea | v2.0.2 | huh is built on bubbletea; available for any custom rendering needs |
| TUI Styling | lipgloss | latest | Color and layout for response output; auto-detects terminal capabilities |
| YAML Parsing | gopkg.in/yaml.v3 | v3.0.1 | `yaml.Node` API enables accurate line-number error reporting (explicit constraint) |
| HTTP Client | net/http (stdlib) | — | No dependency needed; handles all required scenarios |
| dotenv Loading | godotenv | v1.5.1 | Only established Go dotenv library; stable and feature-complete |
| Variable Interpolation | os.Expand (stdlib) | — | Built-in `${VAR}` syntax support with custom mapping function |
| Distribution | goreleaser | latest | macOS arm64 + amd64 builds + GitHub Releases |

---

## 3. Data Models

Canonical Go types — all packages derive from these.

```go
// ─── HTTP Method ─────────────────────────────────────────────────────────────

type HTTPMethod string

const (
    MethodGET     HTTPMethod = "GET"
    MethodPOST    HTTPMethod = "POST"
    MethodPUT     HTTPMethod = "PUT"
    MethodPATCH   HTTPMethod = "PATCH"
    MethodDELETE  HTTPMethod = "DELETE"
    MethodHEAD    HTTPMethod = "HEAD"
    MethodOPTIONS HTTPMethod = "OPTIONS"
)

// validMethods is the set of allowed values for validation
var validMethods = map[HTTPMethod]bool{
    MethodGET: true, MethodPOST: true, MethodPUT: true,
    MethodPATCH: true, MethodDELETE: true, MethodHEAD: true, MethodOPTIONS: true,
}

// ─── Request File ─────────────────────────────────────────────────────────────

// RequestFile is the parsed representation of a single .yaml request file.
// All string fields may contain ${VAR} references — interpolation happens
// after parsing, not during.
type RequestFile struct {
    Name    string            `yaml:"name"`              // optional; falls back to filename
    Method  HTTPMethod        `yaml:"method"`            // required
    URL     string            `yaml:"url"`               // required; supports ${VAR}
    Headers map[string]string `yaml:"headers,omitempty"` // optional; values support ${VAR}
    Body    any               `yaml:"body,omitempty"`    // optional; string or map → JSON
    Query   map[string]string `yaml:"query,omitempty"`   // optional; values support ${VAR}
}

// ─── Environment ──────────────────────────────────────────────────────────────

// Environment holds resolved key-value pairs used for ${VAR} interpolation.
// Built by merging a .env file (lower precedence) with os.Environ() (higher).
type Environment map[string]string

// ─── Collection ───────────────────────────────────────────────────────────────

// Collection is a discovered folder of request files.
type Collection struct {
    RootPath string            // absolute path to the folder
    Entries  []CollectionEntry // sorted by RelPath
}

// CollectionEntry pairs a relative display path with its parsed request.
// RelPath preserves folder structure for display (e.g., "auth/login.yaml").
type CollectionEntry struct {
    RelPath     string       // relative to Collection.RootPath
    AbsPath     string       // absolute path on disk
    Request     *RequestFile // nil if parse failed; Error is set instead
    ParseError  error        // non-nil only if YAML parsing failed
}

// ─── Response ─────────────────────────────────────────────────────────────────

// Response holds the result of executing an HTTP request.
type Response struct {
    StatusCode int
    Status     string
    Headers    http.Header
    Body       []byte
    IsJSON     bool // true if Content-Type contains "application/json"
}
```

---

## 4. Project Structure

```
candela/
├── main.go                     # entry point; calls cmd.Execute()
├── cmd/
│   ├── root.go                 # cobra root command; --env global flag
│   ├── run.go                  # `candela run <file>` subcommand
│   └── browse.go               # `candela browse <dir>` subcommand
├── internal/
│   ├── loader/
│   │   ├── yaml.go             # parse RequestFile from a .yaml file
│   │   └── collection.go       # walk a directory, return Collection
│   ├── env/
│   │   └── env.go              # load .env + os.Environ into Environment
│   ├── interpolate/
│   │   └── interpolate.go      # ${VAR} substitution via os.Expand
│   ├── runner/
│   │   └── runner.go           # build & execute net/http request → Response
│   ├── output/
│   │   └── output.go           # format and print Response; respect output flags
│   └── browser/
│       └── browser.go          # huh Select UI for collection browsing
├── .goreleaser.yaml            # macOS arm64 + amd64 release config
├── go.mod
├── go.sum
└── specs/
    └── http-yaml-runner/
```

---

## 5. CLI Surface

### Commands

#### `candela run <file>` — US-001, US-002, US-003, US-004, US-006, US-007, US-008

Run a single YAML request file.

```
candela run <file.yaml> [flags]

Flags:
  --env string       Path to a .env file (default: .env in working directory)
  --raw              Print response body as-is without JSON pretty-printing
  --only-body        Print only the response body
  --only-status      Print only the response status code
  --silent           Suppress all output (exit code still reflects HTTP status)
```

**Behavior:**
1. Load environment (`.env` file + `os.Environ()`; shell env takes precedence)
2. Parse and validate the YAML file
3. Interpolate `${VAR}` in all string fields; error and exit if any variable is unset
4. Append `query` params to URL
5. Serialize `body` to JSON if it is a map; set `Content-Type: application/json` if not overridden
6. Execute HTTP request
7. Print response per output flags (see § Output Behavior)

#### `candela browse <dir>` — US-005

Interactively browse a folder of request files and run the selected one.

```
candela browse <directory> [flags]

Flags:
  --env string       Path to a .env file (same as run)
  --raw, --only-body, --only-status, --silent   (same as run)
```

**Behavior:**
1. Walk `<dir>` recursively; collect all `.yaml` / `.yml` files
2. Display a `huh.Select` list showing relative paths (e.g., `auth/login.yaml`)
3. On selection, run the chosen request exactly as `candela run` would
4. Files that fail YAML parsing are shown in the list with a `[parse error]` label; selecting one prints the error and exits non-zero

---

## 6. Key Implementation Details

### 6.1 Environment Loading (`internal/env`)

```
load order (later wins):
  1. .env file at working directory (auto-loaded if present)
  2. .env file at --env path (if flag is set; overrides step 1)
  3. os.Environ() (shell always wins)
```

- Use `godotenv.Read()` (returns `map[string]string`, does not mutate `os.Environ`) to load file values
- Merge: start with file map, then overlay `os.Environ()` entries
- Result is the `Environment` passed to interpolation

### 6.2 Variable Interpolation (`internal/interpolate`)

Use `os.Expand(s, mapping)` where `mapping` is:

```go
func Interpolate(s string, env Environment) (string, error) {
    var missing []string
    result := os.Expand(s, func(key string) string {
        val, ok := env[key]
        if !ok {
            missing = append(missing, key)
            return ""
        }
        return val
    })
    if len(missing) > 0 {
        return "", fmt.Errorf("undefined variables: %s", strings.Join(missing, ", "))
    }
    return result, nil
}
```

Interpolation is applied to: `url`, all `headers` values, all `query` values, and `body` (string fields only; map keys are not interpolated).

**Security:** The `env` map is never printed. Error messages name missing variable *keys* only — never values.

### 6.3 YAML Parsing & Error Reporting (`internal/loader`)

Parse using `yaml.Node` to preserve position information:

```go
var node yaml.Node
if err := yaml.Unmarshal(data, &node); err != nil {
    // yaml.TypeError exposes Line and Column per field error
    return nil, fmt.Errorf("%s:%d: %w", filePath, node.Line, err)
}
```

Validation after parsing:
- `method` is required and must be one of the valid enum values
- `url` is required and non-empty
- `body` without a supported method (GET, HEAD, OPTIONS) → warning printed to stderr, body ignored

### 6.4 HTTP Execution (`internal/runner`)

```go
func Run(req *RequestFile, env Environment, timeout time.Duration) (*Response, error)
```

- Build `*http.Request` from the interpolated `RequestFile`
- Set a default `timeout` of 30 seconds (overridable via flag in a future version)
- Set `User-Agent: candela/VERSION`
- Follow redirects (default `http.Client` behavior)
- Read full response body into `[]byte`
- Detect JSON: `strings.Contains(contentType, "application/json")`

### 6.5 Output Behavior (`internal/output`)

| Flag | Status Line | Headers | Body |
|------|------------|---------|------|
| (none) | ✓ | ✓ | ✓ pretty-printed if JSON |
| `--raw` | ✓ | ✓ | ✓ raw bytes |
| `--only-body` | — | — | ✓ (pretty or raw) |
| `--only-status` | ✓ | — | — |
| `--silent` | — | — | — |

**Color rules:**
- Use `lipgloss` for status line coloring: 2xx → green, 3xx → yellow, 4xx/5xx → red
- Disable colors automatically when stdout is not a TTY (`lipgloss.HasDarkBackground()` / `isatty` detection)
- Respect `NO_COLOR` environment variable (lipgloss handles this natively)
- `--only-body` and `--only-status` imply non-interactive output — no color applied to body

**Exit codes:**
- `0` — request completed (any HTTP status)
- `1` — execution error (YAML parse failure, missing variable, network error, invalid args)

> Note: HTTP 4xx/5xx are not treated as process errors. The caller can check `--only-status` output if needed.

---

## 7. Security Plan

This is a local developer CLI — no auth, no network server, no persistent storage. Security concerns are narrow:

### Variable & Secret Safety
- `env` values are never printed to stdout or stderr under any circumstances
- Missing variable error messages include only the key name: `undefined variables: API_KEY`
- `.env` files should be `.gitignore`d — the tool does not enforce this but `--help` output should note it

### Input Validation
- YAML is parsed with `yaml.v3`'s safe unmarshalling — no arbitrary code execution risk
- URL is not validated for scheme (allows `http://` and `https://`); network errors surface naturally
- Header names and values are passed to `net/http` which enforces RFC 7230 compliance

### Security Checklist
- [ ] `env` map values never appear in any printed output or error messages
- [ ] YAML parsing uses safe unmarshal (no `!!python/object` or equivalent)
- [ ] No credentials written to disk at any point
- [ ] `User-Agent` header does not include machine-identifying information beyond version

---

## 8. Technical Decisions

### Body Serialization Strategy

**Decision:** When `body` is a YAML map, serialize it to JSON and set `Content-Type: application/json` unless overridden. When `body` is a string, send it as-is.

**Alternatives considered:** Always requiring raw string body; supporting form-encoded body.

**Rationale:** The overwhelming majority of modern APIs consume JSON. Auto-serializing a YAML map to JSON removes the need for users to write escaped JSON strings inside YAML — a poor developer experience. String body escapes the hatch for non-JSON payloads (XML, form data, etc.).

**Tradeoffs accepted:** No native `multipart/form-data` support in v1. Users needing form-encoded bodies use a raw string body and set `Content-Type` manually.

---

### Variable Interpolation via `os.Expand`

**Decision:** Use Go's stdlib `os.Expand(s, mappingFn)` for `${VAR}` substitution instead of a regex-based replacer.

**Alternatives considered:** `regexp.ReplaceAllStringFunc` with a custom pattern; `text/template`.

**Rationale:** `os.Expand` natively handles both `${VAR}` and `$VAR` syntax, handles edge cases correctly (adjacent `$`, empty var names), and requires zero additional dependencies. A custom mapping function provides the missing-variable error collection needed by the spec.

**Tradeoffs accepted:** `$VAR` (without braces) is also interpolated, which is not documented in the spec. This is a superset — not a conflict — and matches shell behavior users already expect.

---

### Exit Code Design

**Decision:** Exit `0` for any completed HTTP request (including 4xx/5xx), exit `1` only for tool-level errors (parse failure, network error, missing variable).

**Alternatives considered:** Exit non-zero for 4xx/5xx HTTP responses (curl-like `--fail` behavior).

**Rationale:** The spec's primary use case is inspecting responses during development. Exiting non-zero on a 404 would break pipelines that legitimately expect and handle error responses. A future `--fail` flag can add curl-compatible behavior.

**Tradeoffs accepted:** Scripts that want to detect HTTP errors must parse `--only-status` output themselves.

---

### macOS-Only Distribution for v1

**Decision:** goreleaser targets `darwin/arm64` and `darwin/amd64` only. No Linux or Windows builds in v1.

**Alternatives considered:** macOS + Linux; full cross-platform.

**Rationale:** Scoping to macOS eliminates the need to test bubbletea/huh interactive TUI behavior across Linux terminal emulators and Windows console environments before v1. goreleaser config is trivially extended later.

**Tradeoffs accepted:** Linux users must build from source (`go install`) for v1. This is a well-understood workaround in the Go ecosystem.

---

### No Folder-Level Config in v1

**Decision:** Each request file is fully self-contained. No `_config.yaml` inheritance.

**Alternatives considered:** A `_config.yaml` at the collection root defining base URL and shared headers.

**Rationale:** Self-contained files are simpler to reason about and share — any single `.yaml` file works in isolation. Folder-level config adds a resolution order that users must understand and debug. The spec listed this as an open question, not a requirement.

**Tradeoffs accepted:** Users managing large collections with shared headers (e.g., `Authorization: Bearer ${TOKEN}`) must repeat the header in every file. This is the right tradeoff for v1 given the spec's "simple requests" framing.

---

## 9. Open Questions & Risks

- [ ] **Request timeout:** Currently hardcoded to 30 seconds. A `--timeout` flag was not in the spec but is a common need — add in v1 or defer?
- [ ] **Non-TTY TUI:** `candela browse` launched without a TTY (e.g., inside a script or IDE terminal) will fail — huh requires an interactive terminal. Should the command detect this and fall back to listing files + prompting a number? Low risk for v1 given the target use case.
- [ ] **Large response bodies:** Bodies are fully buffered into `[]byte` before printing. Very large responses (e.g., 100MB+) will cause OOM on constrained machines. Acceptable for a developer tool, but worth noting.
- [ ] **YAML 1.1 boolean coercion:** `gopkg.in/yaml.v3` parses unquoted `yes`/`no`/`true`/`false` as booleans. If a user writes `Authorization: yes` in a header value without quoting, it will be parsed as `bool(true)` and fail type assertion. Document this in `--help` output and consider a validation warning.

---

*Spec: [./spec.md](./spec.md) | Research: [./research.md](./research.md)*
