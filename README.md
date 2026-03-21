# candela

> **⚠️ Experiment:** This project was built as a demonstration of the [Spec-Driven Development (SDD)](https://github.com/imjoe-dev/candela/tree/main/specs) workflow using Claude Code skills (`/spec` → `/research` → `/plan` → `/task` → `/implement`). The entire codebase — from specification to implementation — was generated through structured AI-assisted development. Use with that context in mind.

Run HTTP requests defined in YAML files from your terminal.

Built by [Joe](https://imjoe.dev).

## Installation

```bash
curl -fsSL https://candela.imjoe.dev/install.sh | sh
```

This installs the latest release to `/usr/local/bin`. To install elsewhere:

```bash
CANDELA_INSTALL_DIR=~/.local/bin curl -fsSL https://candela.imjoe.dev/install.sh | sh
```

Or download a binary directly from the [releases page](https://github.com/imjoe-dev/candela/releases).

## Usage

### Run a single request

```bash
candela run requests/login.yaml
```

### Browse a folder interactively

```bash
candela browse requests/
```

Selecting a request runs it and returns you to the selector — press `Escape` or `Ctrl+C` to exit.

### With a custom .env file

```bash
candela run requests/create-user.yaml --env .env.staging
```

## Request file format

```yaml
name: Create user
method: POST
url: ${BASE_URL}/users
headers:
  Authorization: Bearer ${TOKEN}
  Content-Type: application/json
body:
  name: Jane Doe
  email: jane@example.com
query:
  dry_run: "true"
```

Variables use `${VAR_NAME}` syntax and are resolved from the shell environment or a `.env` file.

## Base config

Place a `candela.yaml` file in your working directory to define shared defaults for all requests:

```yaml
base_url: ${API_HOST}
headers:
  Authorization: Bearer ${TOKEN}
  Content-Type: application/json
```

**`base_url`** is automatically prepended to any request URL that starts with `/`:

```yaml
# request.yaml
method: GET
url: /users      # resolves to ${API_HOST}/users
```

Absolute URLs (`http://` or `https://`) in a request file bypass `base_url` entirely.

**`headers`** defined in `candela.yaml` are merged into every request. If the same header is defined in both the config and the request file, the request file wins.

Both fields support `${VAR_NAME}` interpolation. The config file is optional — if it doesn't exist, behavior is unchanged.

## File uploads

Use the `files` field to send `multipart/form-data` requests. Each entry maps a form field name to a local file path.

```yaml
name: Upload document
method: POST
url: ${BASE_URL}/uploads
headers:
  Authorization: Bearer ${TOKEN}
files:
  attachment: ./report.pdf
```

Mix file fields with text form fields using `body` (must be a map, not a string):

```yaml
name: Upload with metadata
method: POST
url: ${BASE_URL}/uploads
files:
  photo: ${ASSETS_DIR}/avatar.jpg
body:
  description: Profile picture
  user_id: "42"
```

MIME type is detected automatically from the file extension. File paths support `${VAR_NAME}` interpolation.

## Flags

| Flag | Description |
|------|-------------|
| `--env <file>` | Path to a .env file (default: `.env` in working directory) |
| `--raw` | Disable JSON pretty-printing |
| `--only-body` | Print only the response body |
| `--only-status` | Print only the HTTP status code |
| `--silent` | Suppress all output |
