package env

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"github.com/imjoe-dev/candela/internal/types"
)

// Load builds an Environment by merging .env file values with os.Environ().
// Shell environment variables take precedence over file values.
//
// If envFilePath is empty, Load looks for a .env file in the current working
// directory. If none is found, it proceeds silently with only the shell env.
//
// If envFilePath is explicitly set and the file does not exist, Load returns
// an error.
func Load(envFilePath string) (types.Environment, error) {
	fileVars := make(map[string]string)

	if envFilePath != "" {
		// Explicit path: must exist
		vars, err := godotenv.Read(envFilePath)
		if err != nil {
			return nil, fmt.Errorf("cannot load env file %s: %w", envFilePath, err)
		}
		fileVars = vars
	} else {
		// Auto-detect: .env in working directory (optional)
		vars, err := godotenv.Read(".env")
		if err == nil {
			fileVars = vars
		}
		// If .env doesn't exist, silently continue with empty fileVars
	}

	// Build result: start with file vars, then overlay shell env (shell wins)
	result := make(types.Environment)
	for k, v := range fileVars {
		result[k] = v
	}
	for _, entry := range os.Environ() {
		parts := strings.SplitN(entry, "=", 2)
		if len(parts) == 2 {
			result[parts[0]] = parts[1]
		}
	}

	return result, nil
}
