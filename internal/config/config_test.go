package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/imjoe-dev/candela/internal/types"
)

// writeConfig writes content to candela.yaml in dir and returns the full path.
func writeConfig(t *testing.T, dir, content string) string {
	t.Helper()
	path := filepath.Join(dir, Filename)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("writeConfig: %v", err)
	}
	return path
}

// ─── Load ────────────────────────────────────────────────────────────────────

func TestLoad_FileAbsent(t *testing.T) {
	// Given no candela.yaml in the directory
	dir := t.TempDir()
	path := filepath.Join(dir, Filename)

	cfg, err := load(path)

	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !cfg.IsEmpty() {
		t.Errorf("expected empty config, got %+v", cfg)
	}
}

func TestLoad_EmptyFile(t *testing.T) {
	// Given an empty candela.yaml
	dir := t.TempDir()
	path := writeConfig(t, dir, "")

	cfg, err := load(path)

	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !cfg.IsEmpty() {
		t.Errorf("expected empty config, got %+v", cfg)
	}
}

func TestLoad_CommentsOnly(t *testing.T) {
	// Given a candela.yaml with only comments
	dir := t.TempDir()
	path := writeConfig(t, dir, "# this is just a comment\n# another comment\n")

	cfg, err := load(path)

	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !cfg.IsEmpty() {
		t.Errorf("expected empty config, got %+v", cfg)
	}
}

func TestLoad_ValidConfig(t *testing.T) {
	// Given a valid candela.yaml with base_url and headers
	dir := t.TempDir()
	path := writeConfig(t, dir, `
base_url: https://api.example.com
headers:
  Authorization: Bearer token123
  Content-Type: application/json
`)

	cfg, err := load(path)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.BaseURL != "https://api.example.com" {
		t.Errorf("BaseURL: got %q, want %q", cfg.BaseURL, "https://api.example.com")
	}
	if cfg.Headers["Authorization"] != "Bearer token123" {
		t.Errorf("Authorization header: got %q", cfg.Headers["Authorization"])
	}
	if cfg.Headers["Content-Type"] != "application/json" {
		t.Errorf("Content-Type header: got %q", cfg.Headers["Content-Type"])
	}
}

func TestLoad_BaseURLOnly(t *testing.T) {
	dir := t.TempDir()
	path := writeConfig(t, dir, "base_url: https://api.example.com\n")

	cfg, err := load(path)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.BaseURL != "https://api.example.com" {
		t.Errorf("BaseURL: got %q", cfg.BaseURL)
	}
	if len(cfg.Headers) != 0 {
		t.Errorf("expected no headers, got %v", cfg.Headers)
	}
}

func TestLoad_InvalidYAML(t *testing.T) {
	// Given a candela.yaml with invalid YAML
	dir := t.TempDir()
	path := writeConfig(t, dir, "base_url: [\nbad yaml")

	_, err := load(path)

	if err == nil {
		t.Fatal("expected error for invalid YAML, got nil")
	}
}

func TestLoad_UnknownKeyIgnored(t *testing.T) {
	// Given a candela.yaml with an unknown top-level key
	dir := t.TempDir()
	path := writeConfig(t, dir, `
base_url: https://api.example.com
unknown_future_key: some_value
`)

	cfg, err := load(path)

	if err != nil {
		t.Fatalf("expected unknown key to be silently ignored, got error: %v", err)
	}
	if cfg.BaseURL != "https://api.example.com" {
		t.Errorf("BaseURL: got %q", cfg.BaseURL)
	}
}

func TestLoad_HeadersWrongType(t *testing.T) {
	// Given headers set to a string instead of a map
	dir := t.TempDir()
	path := writeConfig(t, dir, "headers: \"not a map\"\n")

	_, err := load(path)

	if err == nil {
		t.Fatal("expected error for wrong headers type, got nil")
	}
}

func TestLoad_BoolCoercionBaseURL(t *testing.T) {
	// Given base_url with an unquoted boolean value (yaml.v3 tags true/false as !!bool)
	dir := t.TempDir()
	path := writeConfig(t, dir, "base_url: true\n")

	_, err := load(path)

	if err == nil {
		t.Fatal("expected bool coercion error, got nil")
	}
}

func TestLoad_BoolCoercionHeader(t *testing.T) {
	// Given a header value that is an unquoted boolean (yaml.v3 tags true/false as !!bool)
	dir := t.TempDir()
	path := writeConfig(t, dir, "headers:\n  X-Flag: true\n")

	_, err := load(path)

	if err == nil {
		t.Fatal("expected bool coercion error for header value, got nil")
	}
}

// ─── IsEmpty ─────────────────────────────────────────────────────────────────

func TestIsEmpty(t *testing.T) {
	cases := []struct {
		name  string
		cfg   Config
		empty bool
	}{
		{"zero value", Config{}, true},
		{"base_url only", Config{BaseURL: "https://api.example.com"}, false},
		{"headers only", Config{Headers: map[string]string{"X-A": "v"}}, false},
		{"both set", Config{BaseURL: "https://x.com", Headers: map[string]string{"X-A": "v"}}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.cfg.IsEmpty(); got != tc.empty {
				t.Errorf("IsEmpty() = %v, want %v", got, tc.empty)
			}
		})
	}
}

// ─── joinURL ─────────────────────────────────────────────────────────────────

func TestJoinURL(t *testing.T) {
	cases := []struct {
		base, path, want string
	}{
		// base_url + relative path
		{"https://api.example.com", "/users", "https://api.example.com/users"},
		// trailing slash on base
		{"https://api.example.com/", "/users", "https://api.example.com/users"},
		// absolute URL in request — bypass base
		{"https://api.example.com", "https://other.com/users", "https://other.com/users"},
		{"https://api.example.com", "http://other.com/users", "http://other.com/users"},
		// no base_url set
		{"", "/users", "/users"},
		// path does not start with /
		{"https://api.example.com", "users", "users"},
		// nested path
		{"https://api.example.com/v1", "/users/42", "https://api.example.com/v1/users/42"},
	}
	for _, tc := range cases {
		t.Run(tc.base+"+"+tc.path, func(t *testing.T) {
			got := joinURL(tc.base, tc.path)
			if got != tc.want {
				t.Errorf("joinURL(%q, %q) = %q, want %q", tc.base, tc.path, got, tc.want)
			}
		})
	}
}

// ─── MergeIntoRequest ────────────────────────────────────────────────────────

func TestMergeIntoRequest_EmptyConfig(t *testing.T) {
	// Given a zero-value Config, MergeIntoRequest returns the original pointer.
	cfg := &Config{}
	req := &types.RequestFile{Method: "GET", URL: "/users"}

	merged := MergeIntoRequest(cfg, req)

	if merged != req {
		t.Error("expected original req pointer to be returned unchanged for empty config")
	}
}

func TestMergeIntoRequest_URLJoin(t *testing.T) {
	// Given base_url and relative request URL, merged URL is concatenated.
	cfg := &Config{BaseURL: "https://api.example.com"}
	req := &types.RequestFile{Method: "GET", URL: "/users"}

	merged := MergeIntoRequest(cfg, req)

	if merged.URL != "https://api.example.com/users" {
		t.Errorf("merged URL: got %q, want %q", merged.URL, "https://api.example.com/users")
	}
	if req.URL != "/users" {
		t.Error("original req.URL was mutated")
	}
}

func TestMergeIntoRequest_AbsoluteURLBypassesBase(t *testing.T) {
	// Given base_url and an absolute request URL, base_url is ignored.
	cfg := &Config{BaseURL: "https://api.example.com"}
	req := &types.RequestFile{Method: "GET", URL: "https://other.com/resource"}

	merged := MergeIntoRequest(cfg, req)

	if merged.URL != "https://other.com/resource" {
		t.Errorf("merged URL: got %q, want %q", merged.URL, "https://other.com/resource")
	}
}

func TestMergeIntoRequest_HeaderMerge_RequestWins(t *testing.T) {
	// Given the same header key in both config and request, request wins.
	cfg := &Config{Headers: map[string]string{"Authorization": "config-token", "X-App": "candela"}}
	req := &types.RequestFile{
		Method:  "GET",
		URL:     "/users",
		Headers: map[string]string{"Authorization": "request-token"},
	}

	merged := MergeIntoRequest(cfg, req)

	if merged.Headers["Authorization"] != "request-token" {
		t.Errorf("Authorization: got %q, want %q", merged.Headers["Authorization"], "request-token")
	}
	if merged.Headers["X-App"] != "candela" {
		t.Errorf("X-App: got %q, want %q", merged.Headers["X-App"], "candela")
	}
}

func TestMergeIntoRequest_ConfigOnlyHeader(t *testing.T) {
	// Given a header only in config and no headers in request.
	cfg := &Config{Headers: map[string]string{"X-App": "candela"}}
	req := &types.RequestFile{Method: "GET", URL: "/users"}

	merged := MergeIntoRequest(cfg, req)

	if merged.Headers["X-App"] != "candela" {
		t.Errorf("X-App: got %q, want %q", merged.Headers["X-App"], "candela")
	}
}

func TestMergeIntoRequest_DoesNotMutateInput(t *testing.T) {
	// MergeIntoRequest must not mutate the original RequestFile.
	cfg := &Config{BaseURL: "https://api.example.com", Headers: map[string]string{"X-App": "candela"}}
	req := &types.RequestFile{
		Method:  "POST",
		URL:     "/users",
		Headers: map[string]string{"Content-Type": "application/json"},
	}
	originalURL := req.URL
	originalHeaderCount := len(req.Headers)

	MergeIntoRequest(cfg, req)

	if req.URL != originalURL {
		t.Errorf("req.URL was mutated: got %q", req.URL)
	}
	if len(req.Headers) != originalHeaderCount {
		t.Errorf("req.Headers was mutated: len %d → %d", originalHeaderCount, len(req.Headers))
	}
}

func TestMergeIntoRequest_NonDestructiveAcrossIterations(t *testing.T) {
	// Calling MergeIntoRequest multiple times with the same req must produce
	// consistent results (simulates browse mode loop).
	cfg := &Config{BaseURL: "https://api.example.com"}
	req := &types.RequestFile{Method: "GET", URL: "/ping"}

	m1 := MergeIntoRequest(cfg, req)
	m2 := MergeIntoRequest(cfg, req)

	if m1.URL != m2.URL {
		t.Errorf("inconsistent results across calls: %q vs %q", m1.URL, m2.URL)
	}
	if req.URL != "/ping" {
		t.Errorf("original req.URL mutated after second call: %q", req.URL)
	}
}
