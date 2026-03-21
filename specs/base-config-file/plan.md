# Plan: Base Config File

**Spec:** [./spec.md](./spec.md)
**Research:** [./research.md](./research.md)
**Status:** Draft
**Created:** 2026-03-21
**Version:** 1.0

---

## 1. Overview

A new `internal/config` package handles loading `candela.yaml`, validating its structure, and merging its values into a `RequestFile` before interpolation runs. Both `cmd/run.go` and `cmd/browse.go` call `config.Load()` once at startup and `config.MergeIntoRequest()` before calling `interpolate.ApplyToRequest`, keeping the merge transparent to the rest of the pipeline. No new dependencies are introduced — the implementation uses only `gopkg.in/yaml.v3` (already present) and `strings` (stdlib).

## 2. Tech Stack

| Layer | Decision | Version | Rationale |
|-------|----------|---------|-----------|
| Language | Go | 1.26 | Fixed by project |
| YAML parsing | `gopkg.in/yaml.v3` | v3.0.1 | Already a dependency; default unknown-field behavior satisfies spec |
| URL joining | `strings.TrimRight` + concat | stdlib | Preserves `${VAR}` refs — `url.JoinPath` would percent-encode them |
| Interpolation | Existing `interpolate.ApplyToRequest` | — | Reused unchanged; merge happens before interpolation pass |

## 3. Data Models

### `internal/config/config.go`

```go
// Config holds the parsed contents of candela.yaml.
// All fields are optional — a zero-value Config has no effect on requests.
type Config struct {
    BaseURL string            `yaml:"base_url"`
    Headers map[string]string `yaml:"headers"`
}

// IsEmpty reports whether the config has no values to apply.
// An absent or empty candela.yaml produces a zero-value Config that is empty.
func (c *Config) IsEmpty() bool {
    return c.BaseURL == "" && len(c.Headers) == 0
}
```

> `Config` maps directly to the `ConfigFile` entity in the spec domain model.
> Field tags use `yaml:"base_url"` / `yaml:"headers"` to match the YAML key names.
> Unknown keys in `candela.yaml` are silently ignored by `yaml.v3` default decoding.

## 4. Database Schema

Not applicable — no persistent storage.

## 5. API Surface

Not applicable — CLI tool only.

## 6. Implementation

### 6.1 New file: `internal/config/config.go`

Full implementation of the package:

```go
package config

import (
    "errors"
    "fmt"
    "os"
    "strings"

    "github.com/imjoe-dev/candela/internal/types"
    "gopkg.in/yaml.v3"
)

const Filename = "candela.yaml"

// Config holds the parsed contents of candela.yaml.
type Config struct {
    BaseURL string            `yaml:"base_url"`
    Headers map[string]string `yaml:"headers"`
}

// IsEmpty reports whether the config has no values to apply.
func (c *Config) IsEmpty() bool {
    return c.BaseURL == "" && len(c.Headers) == 0
}

// Load reads candela.yaml from the current working directory.
// If the file does not exist, a zero-value Config is returned with no error.
// If the file exists but is empty or contains only comments, a zero-value
// Config is returned with no error.
// Any other read or parse error is returned to the caller.
func Load() (*Config, error) {
    data, err := os.ReadFile(Filename)
    if err != nil {
        if errors.Is(err, os.ErrNotExist) {
            return &Config{}, nil
        }
        return nil, fmt.Errorf("%s: %w", Filename, err)
    }

    var node yaml.Node
    if err := yaml.Unmarshal(data, &node); err != nil {
        return nil, fmt.Errorf("%s: %w", Filename, err)
    }

    // Empty file or only comments — treat as no config.
    if node.Kind == 0 {
        return &Config{}, nil
    }

    // Check for YAML 1.1 boolean coercion in base_url and header values.
    if err := checkBoolCoercion(&node); err != nil {
        return nil, err
    }

    var cfg Config
    if err := node.Decode(&cfg); err != nil {
        return nil, fmt.Errorf("%s: %w", Filename, err)
    }

    return &cfg, nil
}

// MergeIntoRequest returns a new RequestFile that merges cfg's values as
// defaults into req. The original req is not mutated.
//
// Merge rules (per spec):
//   - URL: if cfg.BaseURL is set and req.URL starts with "/", the effective
//     URL is cfg.BaseURL (trailing slash stripped) + req.URL.
//     Absolute URLs (http:// or https://) are used as-is.
//   - Headers: cfg.Headers are merged as fallbacks; req.Headers win on conflict.
func MergeIntoRequest(cfg *Config, req *types.RequestFile) *types.RequestFile {
    if cfg.IsEmpty() {
        return req
    }

    merged := *req // shallow copy — safe because we only reassign top-level fields

    // URL merge.
    merged.URL = joinURL(cfg.BaseURL, req.URL)

    // Header merge: config headers are the base, request headers override.
    if len(cfg.Headers) > 0 {
        merged.Headers = make(map[string]string, len(cfg.Headers)+len(req.Headers))
        for k, v := range cfg.Headers {
            merged.Headers[k] = v
        }
        for k, v := range req.Headers {
            merged.Headers[k] = v // request wins
        }
    }

    return &merged
}

// joinURL prepends base to path when path starts with "/".
// Absolute paths (http:// or https://) are returned unchanged.
// If base is empty or path does not start with "/", path is returned unchanged.
func joinURL(base, path string) string {
    if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
        return path
    }
    if base == "" || !strings.HasPrefix(path, "/") {
        return path
    }
    return strings.TrimRight(base, "/") + path
}

// checkBoolCoercion inspects the raw yaml.Node for YAML 1.1 boolean coercion
// in base_url and header values. Mirrors the equivalent check in internal/loader.
func checkBoolCoercion(root *yaml.Node) error {
    if root.Kind != yaml.DocumentNode || len(root.Content) == 0 {
        return nil
    }
    mapping := root.Content[0]
    if mapping.Kind != yaml.MappingNode {
        return nil
    }

    for i := 0; i+1 < len(mapping.Content); i += 2 {
        keyNode := mapping.Content[i]
        valNode := mapping.Content[i+1]

        switch strings.ToLower(keyNode.Value) {
        case "base_url":
            if isBoolNode(valNode) {
                return fmt.Errorf("%s:%d: field %q looks like a boolean (YAML 1.1 coercion); quote the value to treat it as a string",
                    Filename, valNode.Line, keyNode.Value)
            }
        case "headers":
            if valNode.Kind != yaml.MappingNode {
                continue
            }
            for j := 0; j+1 < len(valNode.Content); j += 2 {
                hKey := valNode.Content[j]
                hVal := valNode.Content[j+1]
                if isBoolNode(hVal) {
                    return fmt.Errorf("%s:%d: header %q value looks like a boolean (YAML 1.1 coercion); quote the value to treat it as a string",
                        Filename, hVal.Line, hKey.Value)
                }
            }
        }
    }
    return nil
}

func isBoolNode(n *yaml.Node) bool {
    return n.Kind == yaml.ScalarNode && n.Tag == "!!bool"
}
```

### 6.2 Modified: `cmd/run.go`

Add config load + merge between `LoadFile` and `interpolate.ApplyToRequest`.

New pipeline steps (between existing step 2 and step 3):

```go
// 2b. Load base config (candela.yaml in working directory).
cfg, err := config.Load()
if err != nil {
    fmt.Fprintf(os.Stderr, "error: %s\n", err)
    os.Exit(1)
}

// 2c. Merge config defaults into request (config is fallback; request wins).
req = config.MergeIntoRequest(cfg, req)
```

Import `"github.com/imjoe-dev/candela/internal/config"` added to the import block.

### 6.3 Modified: `cmd/browse.go`

Config is loaded once before the session loop (alongside `env.Load`), then `MergeIntoRequest` is called inside the loop before interpolation.

New steps added before the loop:

```go
// 3. Load base config once.
cfg, err := config.Load()
if err != nil {
    fmt.Fprintf(os.Stderr, "error: %s\n", err)
    os.Exit(1)
}
```

Inside the loop, between `browser.Select` and `interpolate.ApplyToRequest`:

```go
merged := config.MergeIntoRequest(cfg, entry.Request)

resolved, err := interpolate.ApplyToRequest(merged, environment)
```

Import `"github.com/imjoe-dev/candela/internal/config"` added to the import block.

### 6.4 Full updated pipeline (both commands)

```
os.ReadFile("candela.yaml")     ← config.Load()
    ↓
yaml.Unmarshal → Config{}

os.ReadFile(requestPath)        ← loader.LoadFile() / collection entry
    ↓
yaml.Unmarshal → RequestFile{}

config.MergeIntoRequest(cfg, req)
    ↓
merged RequestFile{}  (raw — ${VAR} not yet resolved)

interpolate.ApplyToRequest(merged, env)
    ↓
resolved RequestFile{}  (all ${VAR} expanded)

runner.Run(resolved, ...)
    ↓
output.Print(resp, ...)
```

### 6.5 Error behavior summary

| Condition | Behavior |
|-----------|----------|
| `candela.yaml` absent | Zero-value `Config` returned; no error; execution continues unchanged |
| `candela.yaml` empty / comments only | Same as absent |
| `candela.yaml` YAML parse error | Error printed to stderr; process exits with code 1 |
| `candela.yaml` type error (e.g., `headers: "bad"`) | `yaml.v3` decode error; same as parse error |
| YAML 1.1 boolean coercion in `base_url` or header value | Descriptive error with file name and line number |
| Unknown top-level key | Silently ignored by `yaml.v3` default decoding |
| Undefined `${VAR}` in config field | Collected by `ApplyToRequest` and reported as `undefined variables: VAR1` |

## 7. Security Plan

Not applicable — no new user-facing input surface or network-facing changes.

Path safety note: `candela.yaml` is always resolved relative to the current working directory via `os.ReadFile(Filename)` with a plain filename constant. No user-supplied path is involved, so no path traversal risk.

## 8. Technical Decisions

### `MergeIntoRequest` is a pure function
**Decision:** `MergeIntoRequest` takes `*Config` and `*RequestFile` and returns a new `*RequestFile` — the inputs are not mutated.
**Alternatives considered:** Mutate `req` in place.
**Rationale:** Matches the established convention of `interpolate.ApplyToRequest`, which also returns a new struct. Avoids subtle bugs in `browse` mode where the same `entry.Request` pointer is reused across loop iterations.
**Tradeoffs accepted:** One shallow struct copy per request execution — negligible cost.

### Merge raw values, interpolate once
**Decision:** Config values are merged into the raw request before `ApplyToRequest` runs. No separate interpolation pass for config fields.
**Alternatives considered:** Interpolate config fields separately with a dedicated `ApplyToConfig` function.
**Rationale:** Single interpolation pass collects all undefined variable errors together. Matches the spec's stated requirement that "variable interpolation in the config happens at the same time as interpolation in the request." No new code path needed.
**Tradeoffs accepted:** Config and request variable errors are reported together — there is no way to distinguish which file an undefined variable came from.

### `checkBoolCoercion` duplicated, not extracted
**Decision:** The YAML 1.1 boolean coercion check is re-implemented inline in `internal/config/config.go` for the two config fields it applies to (`base_url`, `headers`).
**Alternatives considered:** Export `checkBoolCoercion` from `internal/loader` or move it to a shared utility package.
**Rationale:** The config check covers only 2 fields vs. 4+ in the request loader. Extracting it would require either exporting an internal loader utility or creating a new shared package for a ~15-line function. Duplication is the simpler choice here.
**Tradeoffs accepted:** If the check logic changes, it must be updated in two places.

### Config loaded once per command invocation
**Decision:** In `browse` mode, `config.Load()` is called once before the session loop, not once per request selection.
**Alternatives considered:** Reload config on each iteration to pick up changes.
**Rationale:** Consistent with how `env.Load` is handled in browse mode. A developer who edits `candela.yaml` mid-session can restart the browser. Reloading per-iteration would add I/O on every request with no benefit in the common case.
**Tradeoffs accepted:** Changes to `candela.yaml` during an active browse session are not reflected until restart.

## 9. Open Questions & Risks

- [ ] **`${VAR}` source ambiguity in errors:** When a variable is undefined in a config-sourced header value, the error message says `undefined variables: TOKEN` with no indication it came from `candela.yaml` vs. the request file. This is acceptable for v1 but may be confusing if both files reference the same variable. No action needed now.

---

*Spec: [./spec.md](./spec.md) | Research: [./research.md](./research.md)*
