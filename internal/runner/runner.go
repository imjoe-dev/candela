package runner

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/imjoe-dev/candela/internal/types"
)

// noBodyMethods are methods that must not send a request body.
var noBodyMethods = map[types.HTTPMethod]bool{
	types.MethodGET:     true,
	types.MethodHEAD:    true,
	types.MethodOPTIONS: true,
}

// Run executes the HTTP request described by req and returns the response.
// req must already have all ${VAR} references resolved (call interpolate.ApplyToRequest first).
// timeout controls the maximum duration for the entire request.
func Run(req *types.RequestFile, version string, timeout time.Duration) (*types.Response, error) {
	// Build URL with query parameters
	reqURL, err := buildURL(req)
	if err != nil {
		return nil, fmt.Errorf("invalid URL %q: %w", req.URL, err)
	}

	// Build body
	var bodyReader io.Reader
	var contentType string

	if req.Body != nil && !noBodyMethods[req.Method] {
		bodyReader, contentType, err = buildBody(req.Body)
		if err != nil {
			return nil, fmt.Errorf("cannot serialize body: %w", err)
		}
	}

	// Create request
	httpReq, err := http.NewRequest(string(req.Method), reqURL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("cannot create request: %w", err)
	}

	// Set headers from request file
	for k, v := range req.Headers {
		httpReq.Header.Set(k, v)
	}

	// Set Content-Type default only if we have a body and no explicit header
	if contentType != "" && httpReq.Header.Get("Content-Type") == "" {
		httpReq.Header.Set("Content-Type", contentType)
	}

	// Set User-Agent
	httpReq.Header.Set("User-Agent", fmt.Sprintf("candela/%s", version))

	// Execute
	client := &http.Client{
		Timeout: timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return fmt.Errorf("too many redirects")
			}
			return nil
		},
	}

	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("cannot read response body: %w", err)
	}

	isJSON := strings.Contains(resp.Header.Get("Content-Type"), "application/json")

	return &types.Response{
		StatusCode: resp.StatusCode,
		Status:     resp.Status,
		Headers:    resp.Header,
		Body:       body,
		IsJSON:     isJSON,
	}, nil
}

// buildURL appends query parameters from req.Query to req.URL.
func buildURL(req *types.RequestFile) (string, error) {
	if len(req.Query) == 0 {
		return req.URL, nil
	}

	u, err := url.Parse(req.URL)
	if err != nil {
		return "", err
	}

	q := u.Query()
	for k, v := range req.Query {
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// buildBody serializes the body to bytes and returns the appropriate Content-Type.
// If body is a string, it is returned as-is with no Content-Type suggestion.
// If body is a map, it is serialized to JSON with Content-Type "application/json".
func buildBody(body any) (io.Reader, string, error) {
	switch b := body.(type) {
	case string:
		return strings.NewReader(b), "", nil
	default:
		data, err := json.Marshal(b)
		if err != nil {
			return nil, "", err
		}
		return bytes.NewReader(data), "application/json", nil
	}
}
