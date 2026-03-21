package interpolate

import (
	"fmt"
	"os"
	"strings"

	"github.com/imjoe-dev/candela/internal/types"
)

// Interpolate replaces ${VAR} and $VAR references in s using values from env.
// All undefined variables are collected and returned as a single error.
// Variable values are never included in error messages.
func Interpolate(s string, env types.Environment) (string, error) {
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

// ApplyToRequest interpolates all string fields of req using env and returns
// a new RequestFile with all ${VAR} references resolved. The input is not
// mutated. All missing variables across all fields are collected and returned
// in a single error.
func ApplyToRequest(req *types.RequestFile, env types.Environment) (*types.RequestFile, error) {
	var allMissing []string

	interpolate := func(s string) string {
		result := os.Expand(s, func(key string) string {
			val, ok := env[key]
			if !ok {
				allMissing = append(allMissing, key)
				return ""
			}
			return val
		})
		return result
	}

	resolved := &types.RequestFile{
		Method: req.Method,
		Name:   req.Name,
	}

	resolved.URL = interpolate(req.URL)

	if req.Headers != nil {
		resolved.Headers = make(map[string]string, len(req.Headers))
		for k, v := range req.Headers {
			resolved.Headers[k] = interpolate(v)
		}
	}

	if req.Query != nil {
		resolved.Query = make(map[string]string, len(req.Query))
		for k, v := range req.Query {
			resolved.Query[k] = interpolate(v)
		}
	}

	// Interpolate body: string bodies are interpolated; map bodies are
	// walked recursively to interpolate string values.
	switch b := req.Body.(type) {
	case string:
		resolved.Body = interpolate(b)
	case map[string]any:
		resolved.Body = interpolateMap(b, interpolate)
	default:
		resolved.Body = req.Body
	}

	if req.Files != nil {
		resolved.Files = make(map[string]string, len(req.Files))
		for k, v := range req.Files {
			resolved.Files[k] = interpolate(v)
		}
	}

	if len(allMissing) > 0 {
		// Deduplicate
		seen := make(map[string]bool)
		unique := allMissing[:0]
		for _, v := range allMissing {
			if !seen[v] {
				seen[v] = true
				unique = append(unique, v)
			}
		}
		return nil, fmt.Errorf("undefined variables: %s", strings.Join(unique, ", "))
	}

	return resolved, nil
}

// interpolateMap recursively walks a map and interpolates string values.
func interpolateMap(m map[string]any, interpolate func(string) string) map[string]any {
	result := make(map[string]any, len(m))
	for k, v := range m {
		switch val := v.(type) {
		case string:
			result[k] = interpolate(val)
		case map[string]any:
			result[k] = interpolateMap(val, interpolate)
		default:
			result[k] = v
		}
	}
	return result
}
