package types

import "net/http"

// HTTPMethod represents a supported HTTP method.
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

// ValidMethods is the set of allowed HTTP method values.
var ValidMethods = map[HTTPMethod]bool{
	MethodGET:     true,
	MethodPOST:    true,
	MethodPUT:     true,
	MethodPATCH:   true,
	MethodDELETE:  true,
	MethodHEAD:    true,
	MethodOPTIONS: true,
}

// RequestFile is the parsed representation of a single .yaml request file.
// All string fields may contain ${VAR} references — interpolation happens
// after parsing, not during.
type RequestFile struct {
	Name    string            `yaml:"name"`
	Method  HTTPMethod        `yaml:"method"`
	URL     string            `yaml:"url"`
	Headers map[string]string `yaml:"headers,omitempty"`
	Body    any               `yaml:"body,omitempty"`
	Query   map[string]string `yaml:"query,omitempty"`
	Files   map[string]string `yaml:"files,omitempty"` // field name → file path; triggers multipart/form-data
}

// Environment holds resolved key-value pairs used for ${VAR} interpolation.
// Built by merging a .env file (lower precedence) with os.Environ() (higher).
type Environment map[string]string

// Collection is a discovered folder of request files.
type Collection struct {
	RootPath string
	Entries  []CollectionEntry
}

// CollectionEntry pairs a relative display path with its parsed request.
type CollectionEntry struct {
	RelPath    string       // relative to Collection.RootPath, e.g. "auth/login.yaml"
	AbsPath    string       // absolute path on disk
	Request    *RequestFile // nil if ParseError is set
	ParseError error        // non-nil if YAML parsing failed
}

// Response holds the result of executing an HTTP request.
type Response struct {
	StatusCode int
	Status     string
	Headers    http.Header
	Body       []byte
	IsJSON     bool // true if Content-Type contains "application/json"
}
