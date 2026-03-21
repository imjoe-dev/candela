package loader

import (
	"fmt"
	"os"
	"strings"

	"github.com/imjoe-dev/candela/internal/types"
	"gopkg.in/yaml.v3"
)

// LoadFile reads a YAML request file from disk, parses it into a RequestFile,
// and validates required fields. Line numbers are preserved for error messages.
func LoadFile(path string) (*types.RequestFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read file %s: %w", path, err)
	}

	var node yaml.Node
	if err := yaml.Unmarshal(data, &node); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	if node.Kind == 0 {
		return nil, fmt.Errorf("%s: file is empty", path)
	}

	// Before decoding into RequestFile, check for YAML 1.1 boolean coercion
	// in fields that must be strings (headers, url, name).
	if err := checkBoolCoercion(path, &node); err != nil {
		return nil, err
	}

	var req types.RequestFile
	if err := node.Decode(&req); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	// Validate required fields.
	if req.Method == "" {
		return nil, fmt.Errorf("%s: missing required field 'method'", path)
	}
	if !types.ValidMethods[req.Method] {
		return nil, fmt.Errorf("%s: invalid method %q (must be one of GET, POST, PUT, PATCH, DELETE, HEAD, OPTIONS)", path, req.Method)
	}
	if req.URL == "" {
		return nil, fmt.Errorf("%s: missing required field 'url'", path)
	}

	noBodyMethods := map[types.HTTPMethod]bool{
		types.MethodGET:     true,
		types.MethodHEAD:    true,
		types.MethodOPTIONS: true,
	}
	if req.Body != nil && noBodyMethods[req.Method] {
		fmt.Fprintf(os.Stderr, "warning: %s: body is ignored for %s requests\n", path, req.Method)
	}

	// files + string body is an unsupported combination
	if len(req.Files) > 0 {
		if _, isString := req.Body.(string); isString {
			return nil, fmt.Errorf("%s: 'files' and a string 'body' cannot be used together; use a map 'body' for additional form fields", path)
		}
	}

	return &req, nil
}

// checkBoolCoercion inspects the raw yaml.Node tree for fields that should be
// strings but were parsed as booleans due to YAML 1.1 coercion (e.g., "yes",
// "no", "on", "off", "true", "false" unquoted). Affected fields: name, url,
// and all header values.
func checkBoolCoercion(path string, root *yaml.Node) error {
	// The root node is a document node; its first child is the mapping.
	if root.Kind != yaml.DocumentNode || len(root.Content) == 0 {
		return nil
	}
	mapping := root.Content[0]
	if mapping.Kind != yaml.MappingNode {
		return nil
	}

	// Walk key-value pairs in the top-level mapping.
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		keyNode := mapping.Content[i]
		valNode := mapping.Content[i+1]
		key := strings.ToLower(keyNode.Value)

		switch key {
		case "name", "url":
			if isBoolNode(valNode) {
				return fmt.Errorf("%s:%d: field %q looks like a boolean (YAML 1.1 coercion); quote the value to treat it as a string",
					path, valNode.Line, keyNode.Value)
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
						path, hVal.Line, hKey.Value)
				}
			}
		case "query":
			if valNode.Kind != yaml.MappingNode {
				continue
			}
			for j := 0; j+1 < len(valNode.Content); j += 2 {
				qKey := valNode.Content[j]
				qVal := valNode.Content[j+1]
				if isBoolNode(qVal) {
					return fmt.Errorf("%s:%d: query param %q value looks like a boolean (YAML 1.1 coercion); quote the value to treat it as a string",
						path, qVal.Line, qKey.Value)
				}
			}
		}
	}
	return nil
}

// isBoolNode returns true when the node was parsed as a boolean tag,
// which indicates YAML 1.1 boolean coercion occurred.
func isBoolNode(n *yaml.Node) bool {
	return n.Kind == yaml.ScalarNode && n.Tag == "!!bool"
}
