# Configure goreleaser for macOS Distribution

**ID:** infra-03
**Story:** Infrastructure
**Status:** Pending
**Parallelizable:** Yes
**Complexity:** S
**Wave:** 1

---

## Description

Create `.goreleaser.yaml` targeting macOS arm64 and amd64. Configure GitHub Releases with checksums and compressed archives. Add a GitHub Actions workflow (`.github/workflows/release.yml`) that triggers goreleaser on version tags (`v*`). No Homebrew tap for v1 — direct binary download from GitHub Releases is sufficient.

## Requirements

### Depends On
- None (config only — does not require the binary to compile successfully)

### Inputs
- Module name: `github.com/imjoe-dev/candela`
- Binary name: `candela`
- Distribution targets: `darwin/arm64`, `darwin/amd64`

### Outputs
- `.goreleaser.yaml` — goreleaser configuration
- `.github/workflows/release.yml` — CI release workflow

## Acceptance Criteria

- [ ] `.goreleaser.yaml` targets only `darwin/arm64` and `darwin/amd64`
- [ ] Archives are named `candela_VERSION_darwin_ARCH.tar.gz`
- [ ] A `checksums.txt` file is included in each GitHub Release
- [ ] `goreleaser check` passes without errors (validates config syntax)
- [ ] GitHub Actions workflow triggers on `push` to tags matching `v*`
- [ ] Workflow uses `goreleaser/goreleaser-action` and `GITHUB_TOKEN` for release creation
- [ ] `ldflags` inject the version string from the git tag into a `version` variable in `main.go`
