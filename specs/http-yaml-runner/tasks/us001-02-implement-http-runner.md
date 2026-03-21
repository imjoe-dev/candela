# Implement HTTP Runner

**ID:** us001-02
**Story:** US-001, US-003, US-004, US-006
**Status:** Pending
**Parallelizable:** Yes
**Complexity:** M
**Wave:** 3

---

## Description

Implement `internal/runner/runner.go` — a function that takes a fully-interpolated `RequestFile` and executes the HTTP request using Go's `net/http` stdlib. Handles body serialization (map → JSON), query parameter appending, default `Content-Type` injection, redirect following, and timeout. Returns a populated `Response` struct including status, headers, and body bytes.

## Requirements

### Depends On
- `infra-02`: `RequestFile`, `Response` types must be defined
- `us001-01`: `LoadFile` must work (runner is tested with valid parsed requests)
- `us002-02`: `ApplyToRequest` must work (runner receives already-interpolated requests)

### Inputs
- `internal/types.RequestFile` — fully interpolated (no `${VAR}` references remain)
- `internal/types.Response` — output type
- `net/http` stdlib

### Outputs
- `internal/runner.Run(req *types.RequestFile, timeout time.Duration) (*types.Response, error)` — execute and return response

## Acceptance Criteria

- [ ] Sends the HTTP request using the method, URL, headers, and body from `RequestFile`
- [ ] Appends `query` parameters to the URL as a query string
- [ ] When `body` is a `map[string]any`, serializes it to JSON and sets `Content-Type: application/json` if not already set in `headers`
- [ ] When `body` is a `string`, sends it as-is without modifying `Content-Type`
- [ ] Body is not sent for `GET`, `HEAD`, and `OPTIONS` requests (already warned at parse time; runner enforces silently)
- [ ] Sets `User-Agent: candela/VERSION` on every request
- [ ] Follows redirects using default `http.Client` behavior (up to 10 redirects)
- [ ] Respects the `timeout` parameter — returns a timeout error if the request exceeds it
- [ ] `Response.IsJSON` is `true` when the response `Content-Type` contains `"application/json"`
- [ ] Returns a descriptive error (not a panic) for network failures (DNS, connection refused, timeout)

## Tests

- **Given** a `RequestFile` with `method: GET` and a valid URL, **When** `Run` is called against a test HTTP server, **Then** returns a `Response` with the correct status code and body
- **Given** a `RequestFile` with `method: POST`, a map body, and no `Content-Type` header, **When** `Run` is called, **Then** the request arrives at the server with `Content-Type: application/json` and a valid JSON body
- **Given** a `RequestFile` with `method: POST` and `Content-Type: text/plain` set in headers, **When** `Run` is called with a map body, **Then** `Content-Type` is not overridden (user value wins)
- **Given** a `RequestFile` with `query: {page: "1", limit: "10"}`, **When** `Run` is called, **Then** the server receives `?page=1&limit=10` in the URL
- **Given** a server that returns `Content-Type: application/json`, **When** `Run` is called, **Then** `Response.IsJSON` is `true`
- **Given** a URL that does not resolve (invalid host), **When** `Run` is called, **Then** returns a descriptive error without panicking
- **Given** a timeout of 1ms and a slow server, **When** `Run` is called, **Then** returns a timeout error
