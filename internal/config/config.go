package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/imjoe-dev/candela/internal/types"
	"gopkg.in/yaml.v3"
)

// Config holds the parsed contents of candela.yaml.
// All fields are optional — a zero-value Config has no effect on requests.
type Config struct {
	BaseURL string            `yaml:"base_url"`
	Headers map[string]string `yaml:"headers"`
}

// IsEmpty reports whether the config has no values to apply.
func (c *Config) IsEmpty() bool {
	return c.BaseURL == "" && len(c.Headers) == 0
}

// Load reads candela.yaml or candela.yml from the current working directory.
// If neither file exists, a zero-value Config is returned with no error.
// If the file is empty or contains only comments, a zero-value Config is
// returned with no error. Any other read or parse error is returned.
func Load() (*Config, error) {
	matches, err := filepath.Glob("candela.y*ml")
	if err != nil || len(matches) == 0 {
		return &Config{}, nil
	}
	return load(matches[0])
}

// load is the internal implementation, accepting an explicit path for testability.
func load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return &Config{}, nil
		}
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	var node yaml.Node
	if err := yaml.Unmarshal(data, &node); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	// Empty file or only comments — treat as no config.
	if node.Kind == 0 {
		return &Config{}, nil
	}

	// Warn on YAML 1.1 boolean coercion in base_url and header values.
	if err := checkBoolCoercion(path, &node); err != nil {
		return nil, err
	}

	var cfg Config
	if err := node.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	return &cfg, nil
}

// MergeIntoRequest returns a new RequestFile with cfg's values applied as
// defaults. The original req is not mutated.
//
// Merge rules:
//   - URL: if cfg.BaseURL is non-empty and req.URL starts with "/", the
//     effective URL is cfg.BaseURL (trailing slash stripped) + req.URL.
//     Absolute URLs (http:// or https://) are used as-is.
//   - Headers: cfg.Headers are the base; req.Headers override on conflict.
func MergeIntoRequest(cfg *Config, req *types.RequestFile) *types.RequestFile {
	if cfg.IsEmpty() {
		return req
	}

	merged := *req // shallow copy — we only reassign top-level fields

	merged.URL = joinURL(cfg.BaseURL, req.URL)

	if len(cfg.Headers) > 0 {
		merged.Headers = make(map[string]string, len(cfg.Headers)+len(req.Headers))
		for k, v := range cfg.Headers {
			merged.Headers[k] = v
		}
		for k, v := range req.Headers {
			merged.Headers[k] = v // request wins on conflict
		}
	}

	return &merged
}

// joinURL prepends base to path when path starts with "/".
// Absolute paths (http:// or https://) bypass the join and are returned as-is.
// If base is empty or path does not start with "/", path is returned unchanged.
// Handles the trailing-slash / leading-slash edge case without double slashes.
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
func checkBoolCoercion(filename string, root *yaml.Node) error {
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
					filename, valNode.Line, keyNode.Value)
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
						filename, hVal.Line, hKey.Value)
				}
			}
		}
	}
	return nil
}

func isBoolNode(n *yaml.Node) bool {
	return n.Kind == yaml.ScalarNode && n.Tag == "!!bool"
}
