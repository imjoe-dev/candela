package runner

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"sort"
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

	if len(req.Files) > 0 && !noBodyMethods[req.Method] {
		bodyReader, contentType, err = buildMultipart(req.Files, req.Body)
		if err != nil {
			return nil, fmt.Errorf("cannot build multipart body: %w", err)
		}
	} else if req.Body != nil && !noBodyMethods[req.Method] {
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

	// Warn if user set Content-Type alongside files — boundary must come from multipart writer
	if len(req.Files) > 0 && req.Headers["Content-Type"] != "" {
		fmt.Fprintf(os.Stderr, "warning: 'Content-Type' header is ignored when 'files' is present; boundary is set automatically\n")
	}

	// Set headers from request file
	for k, v := range req.Headers {
		if len(req.Files) > 0 && strings.EqualFold(k, "Content-Type") {
			continue
		}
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

// buildMultipart constructs a multipart/form-data body.
// files: field name → resolved file path (all ${VAR} already interpolated).
// formFields: optional map body entries written as text parts before file parts.
func buildMultipart(files map[string]string, formFields any) (io.Reader, string, error) {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)

	// 1. Write text form fields first (from body map, sorted for determinism)
	if fm, ok := formFields.(map[string]any); ok {
		keys := make([]string, 0, len(fm))
		for k := range fm {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if err := mw.WriteField(k, fmt.Sprintf("%v", fm[k])); err != nil {
				return nil, "", fmt.Errorf("cannot write form field %q: %w", k, err)
			}
		}
	}

	// 2. Validate all files exist before writing any parts
	fileKeys := make([]string, 0, len(files))
	for k := range files {
		fileKeys = append(fileKeys, k)
	}
	sort.Strings(fileKeys)

	var missingFiles []string
	for _, fieldName := range fileKeys {
		if _, err := os.Stat(files[fieldName]); os.IsNotExist(err) {
			missingFiles = append(missingFiles, fmt.Sprintf("%s (%s)", fieldName, filepath.Base(files[fieldName])))
		}
	}
	if len(missingFiles) > 0 {
		return nil, "", fmt.Errorf("file(s) not found: %s", strings.Join(missingFiles, ", "))
	}

	// 3. Write file parts in sorted field-name order
	for _, fieldName := range fileKeys {
		filePath := files[fieldName]

		mimeType := mime.TypeByExtension(filepath.Ext(filePath))
		if mimeType == "" {
			mimeType = "application/octet-stream"
		}

		h := make(textproto.MIMEHeader)
		h.Set("Content-Disposition", fmt.Sprintf(`form-data; name=%q; filename=%q`, fieldName, filepath.Base(filePath)))
		h.Set("Content-Type", mimeType)

		part, err := mw.CreatePart(h)
		if err != nil {
			return nil, "", fmt.Errorf("cannot create part for field %q: %w", fieldName, err)
		}

		f, err := os.Open(filePath)
		if err != nil {
			return nil, "", fmt.Errorf("cannot open file for field %q: %w", fieldName, err)
		}
		_, copyErr := io.Copy(part, f)
		f.Close()
		if copyErr != nil {
			return nil, "", fmt.Errorf("cannot write file for field %q: %w", fieldName, copyErr)
		}
	}

	if err := mw.Close(); err != nil {
		return nil, "", fmt.Errorf("cannot finalize multipart body: %w", err)
	}

	return &buf, mw.FormDataContentType(), nil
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
