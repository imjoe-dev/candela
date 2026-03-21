# Research: HTTP YAML Runner CLI

**Spec:** `specs/http-yaml-runner/spec.md`
**Created:** 2026-03-20
**Status:** Draft

---

## Overview

This document covers four decision areas relevant to the spec: language/runtime, CLI framework, interactive TUI, and YAML/env tooling. No database, web framework, auth, caching, or job queue research was performed — the spec explicitly rules these out. The HTTP client decision is covered as part of the language section since Go's stdlib is sufficient. Distribution packaging is addressed as a key consideration for the `/plan` step.

---

## Decision Areas

### 1. Language / Runtime

**Why this matters for this spec:** The spec requires sub-100ms startup and distribution as a runnable CLI — two constraints that directly disqualify certain languages regardless of other merits. The language choice also determines the YAML, TUI, and HTTP library ecosystems available.

#### Options

##### Go 1.26

- **Current stable version:** 1.26.1 (released 2026-03-05)
- **Pros:**
  - Starts in 5–20ms in realistic CLI scenarios — the 100ms NFR is trivially met
  - Compiles to a single static binary with no runtime dependency on the user's machine
  - `net/http` stdlib handles all HTTP scenarios (custom headers, TLS, redirects, timeouts, body streaming) with zero added dependencies
  - `goreleaser` automates cross-platform builds and Homebrew tap generation — the exact distribution model used by `gh`, `helm`, `kubectl`
  - bubbletea v2 + huh (released March 9–10, 2026) is the strongest TUI ecosystem available in any language
- **Cons:**
  - Bubbletea's Elm-architecture (Model-Update-View) has a learning curve if unfamiliar
  - More verbose than Python/TypeScript for simple logic
- **Web research findings:** Go is the dominant language for developer-facing CLI tools distributed as single binaries. JetBrains Go ecosystem survey (late 2025) confirms CLI tooling as the #1 Go use case. Industry-wide adoption (Docker CLI, kubectl, Helm, GitHub CLI, Terraform) provides an enormous body of solved patterns and reference implementations.

##### Rust 1.94 (clap + ratatui)

- **Current stable version:** 1.94.0 (released 2026-03)
- **Pros:**
  - Fastest possible startup (under 10ms), smallest binaries (~3–5 MB)
  - `clap` derive macros give extremely ergonomic argument parsing
  - `ratatui` 0.30.0 (December 2025) is technically excellent with sub-millisecond rendering
- **Cons:**
  - Clean build of a clap+ratatui+reqwest+tokio project takes 60–120 seconds — ongoing developer friction
  - `serde_yaml` was deprecated and archived in 2024; the ecosystem fragmented into `serde_yml` and `serde-saphyr`, neither as settled as Go's `yaml.v3`
  - Higher learning curve for the async + TUI interaction model
- **Web research findings:** Rust CLIs excel when runtime performance is the primary constraint (rg, bat, starship). This tool is I/O-bound on network calls — Rust's performance advantage does not translate to a meaningful user-visible benefit here.

##### Node.js 24 / TypeScript

- **Current stable version:** 24.13.1 LTS (released 2026-02-10)
- **Pros:**
  - Fastest iteration cycle; excellent TypeScript DX
  - `yaml` (v2.8.2) and `dotenv` (v17.3.1, 92.5M weekly downloads) are the strongest library choices of any ecosystem
- **Cons:**
  - Node.js itself takes ~170ms to start before any app code runs — **hard failure of the 100ms NFR**
  - A real commander+inquirer+yaml app takes 300–600ms startup. Bun reduces this to ~6ms but introduces compatibility issues and distributes an ~80 MB bundled binary
  - No TUI equivalent to bubbletea; `inquirer.js` covers prompts but not a full keyboard-navigable folder browser
- **Web research findings:** The Gemini CLI (Google, TypeScript) was observed with 35-second startup times in November 2025 due to Node.js module loading overhead — a documented real-world failure mode at scale. Node.js fails this spec's 100ms requirement without fundamental runtime changes.

##### Python 3.13 (typer/click)

- **Current stable version:** 3.13.x
- **Pros:**
  - Easiest to write; `python-dotenv` (433M monthly downloads) and `PyYAML` are ubiquitous
- **Cons:**
  - `python3 -c "pass"` takes 30–50ms; importing `typer` + `rich` takes 200–500ms — **hard failure of the 100ms NFR**
  - Distribution without requiring Python installed is painful (PyInstaller produces 50–150 MB fragile bundles)
  - No bubbletea equivalent; `textual` adds substantial startup overhead
- **Web research findings:** Typer GitHub discussions confirm `rich` module loading accounts for >85% of startup time — a known unfixable issue for startup-sensitive CLIs.

#### Recommendation

**Use Go 1.26.** It is the only option that meets all three hard constraints simultaneously: sub-100ms startup, single-binary distribution with no runtime dependency, and a first-class interactive TUI library. The reference class of similar developer tools — `gh`, `helm`, `k9s`, `kubectl` — are all Go, providing proven patterns to follow.

---

### 2. CLI Argument Parsing Framework

**Why this matters for this spec:** The CLI needs subcommand structure (`run <file>`, `browse <dir>`), flag parsing (`--env`, `--raw`, `--only-body`, `--silent`), and auto-generated `--help` output (explicit NFR).

#### Options

##### cobra (spf13/cobra v1.8+)

- **Current stable version:** v1.8.x (43.5k GitHub stars)
- **Pros:**
  - De facto standard for Go CLIs; used by kubectl, helm, gh, Hugo
  - Automatic `--help` generation, shell completion, subcommand nesting
  - Integrates with `viper` for config file support if needed later
- **Cons:**
  - More boilerplate than `flag` stdlib for very simple single-command tools
- **Web research findings:** cobra is the unchallenged choice for multi-subcommand Go CLIs. No meaningful competitor exists in the same category.

##### Go `flag` stdlib

- **Pros:** Zero dependency, built in
- **Cons:** No subcommand support, no `--help` formatting, no shell completion — inadequate for this spec's UX requirements

#### Recommendation

**Use cobra.** The spec requires multiple command shapes (`run <file>` vs `browse <dir>` vs flags), `--help` output is an explicit NFR, and cobra is the proven standard for exactly this use case.

---

### 3. Interactive TUI (Folder Browser + Request Selection)

**Why this matters for this spec:** US-005 requires the user to navigate a folder of YAML request files and select one interactively — this is not a simple prompt; it needs keyboard navigation and folder structure display.

#### Options

##### bubbletea v2 + huh (Charmbracelet)

- **Current stable version:** bubbletea v2.0.2 (released 2026-03-09), huh v2.0.3 (released 2026-03-10)
- **Pros:**
  - `huh` provides high-level `Select` and `MultiSelect` components — folder browser with keyboard navigation is achievable with minimal custom code
  - bubbletea's `bubbles/list` and `bubbles/filepicker` cover custom scenarios
  - 40,798 GitHub stars — by far the most adopted TUI stack in any language
  - Both released within the last 2 weeks — actively maintained by Charmbracelet
- **Cons:**
  - bubbletea's Elm-architecture adds conceptual overhead for developers new to it; `huh` abstracts most of this away for forms/selections
- **Web research findings:** No TUI library in any other language approaches bubbletea/huh's combination of stars, active maintenance, and component quality as of March 2026.

##### promptui / survey

- Both are effectively unmaintained (last releases 2021–2023) — do not use for new projects.

#### Recommendation

**Use `huh` for interactive selection (folder browser, request picker) and `bubbletea` if custom TUI rendering is needed.** `huh` covers US-005 with a high-level `Select` API; bubbletea is available as an escape hatch for anything requiring a full custom terminal UI.

---

### 4. YAML Parsing

**Why this matters for this spec:** The entire domain model is YAML-defined. Malformed YAML must produce file path + line number errors (explicit constraint). The parser must handle maps, strings, and nested structures.

#### Options

##### gopkg.in/yaml.v3

- **Current stable version:** v3.0.1 (active maintenance, last push Apr 2025, 7,033 GitHub stars)
- **Pros:**
  - De facto standard in the Go ecosystem; used by Kubernetes and virtually all Go tools
  - `yaml.Node` API preserves comments and positions — enables accurate line-number error reporting
  - Full YAML 1.2 compliance
  - Zero-dependency, stable, no ecosystem fragmentation risk
- **Cons:** None meaningful for this use case

##### sigs.k8s.io/yaml

- A thin wrapper over `yaml.v3` that adds JSON tag bridging — useful in Kubernetes contexts, unnecessary here.

#### Recommendation

**Use `gopkg.in/yaml.v3`.** It is the unambiguous choice — stable, full-featured, and required for spec-compliant error messages with line numbers.

---

### 5. Environment Variable Loading

**Why this matters for this spec:** US-002 requires automatic `.env` file loading from the working directory and support for a custom `--env` flag path. Values must not appear in error output (security NFR).

#### Options

##### godotenv (joho/godotenv v1.5.1)

- **Current stable version:** v1.5.1 (last versioned release Feb 2023; last push Oct 2025, 10,308 GitHub stars)
- **Pros:**
  - The only established dotenv library in the Go ecosystem — widely used, stable API
  - Supports `Load` (don't override existing env), `Overload` (override), and `Read` (return map without modifying env) modes
  - `Read` mode is ideal here: load file into a map, merge with `os.Environ()`, interpolate into request fields — no risk of leaking values into child processes
- **Cons:**
  - No versioned release in ~3 years, though the project is feature-complete and actively accepts fixes
- **Web research findings:** godotenv is the only real option in Go and is trusted by a large portion of the Go community. Its stability without new releases is a sign of completeness, not abandonment.

#### Recommendation

**Use godotenv.** Read the `.env` file into a map, merge with `os.Environ()` (shell env takes precedence), and pass the resolved map to the interpolation layer. Never log or print the resolved values.

---

## Stack Recommendation Summary

| Decision Area | Recommendation | Version | Rationale (short) |
|---|---|---|---|
| Language / Runtime | Go | 1.26.1 | Only option meeting 100ms startup + single-binary distribution + strong TUI |
| CLI Framework | cobra | v1.8+ | De facto Go CLI standard; multi-subcommand support + auto `--help` |
| Interactive TUI | huh + bubbletea | huh v2.0.3 / bubbletea v2.0.2 | Strongest TUI ecosystem in any language; folder selector is a first-class use case |
| TUI Styling | lipgloss | latest | Charm's companion library; used alongside huh/bubbletea for colors and layout |
| YAML Parsing | gopkg.in/yaml.v3 | v3.0.1 | Go standard; `yaml.Node` API enables line-number error reporting |
| HTTP Client | net/http (stdlib) | — | No dependency needed; handles all required HTTP scenarios |
| dotenv Loading | godotenv | v1.5.1 | Only Go dotenv library; stable and feature-complete |
| Distribution | goreleaser + GitHub Actions | latest | Cross-platform builds + Homebrew tap in one config — proven by gh, helm, kubectl |

---

## Key Considerations for /plan

- [ ] **Distribution targets:** goreleaser supports Homebrew tap, direct binary download, and package manager publishing (apt/yum via Fury, Scoop for Windows) all from one config. `/plan` must decide which distribution targets to support from day one vs. defer — at minimum: macOS (arm64 + amd64) and Linux (amd64). Windows support requires additional testing of terminal color and interactive TUI behavior.

- [ ] **Folder-level config file (open question from spec):** The spec leaves open whether a `_config.yaml` (or similar) at the collection root should define shared headers or a base URL that all requests inherit. This decision affects the domain model and the YAML resolution logic. `/plan` must either include it in scope or explicitly defer it.

- [ ] **Variable interpolation engine:** The spec defines `${VAR_NAME}` syntax. `/plan` must decide whether to use Go's `os.Expand` (built-in, handles `${VAR}` and `$VAR`) or a custom regex-based replacer (needed if partial interpolation, escaping, or error collection across all fields is required). `os.Expand` with a custom mapping function is the simplest approach and handles the spec's requirements cleanly.

- [ ] **Output color support:** `lipgloss` uses the terminal's color capabilities and auto-detects no-color environments. `/plan` should confirm whether to respect the `NO_COLOR` environment variable standard and whether colored output should be disabled when stdout is not a TTY (i.e., when piping output via `--only-body`).

---

*Next step: Run `/plan specs/http-yaml-runner/spec.md` to generate a technical implementation plan using this research.*
