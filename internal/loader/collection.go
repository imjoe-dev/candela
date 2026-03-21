package loader

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"

	"github.com/imjoe-dev/candela/internal/types"
)

// LoadCollection walks dir recursively, loads every .yaml and .yml file it
// finds, and returns a Collection whose entries are sorted by RelPath.
// Files that fail to parse are included with ParseError set; the walk
// continues rather than aborting.
func LoadCollection(dir string) (*types.Collection, error) {
	// Verify the directory exists by attempting to stat it.
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("cannot resolve path %s: %w", dir, err)
	}

	info, err := filepath.EvalSymlinks(absDir)
	if err != nil {
		return nil, fmt.Errorf("directory does not exist: %s", dir)
	}
	absDir = info

	var entries []types.CollectionEntry

	walkErr := filepath.WalkDir(absDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			// Report the error but keep walking.
			return nil
		}
		if d.IsDir() {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".yaml" && ext != ".yml" {
			return nil
		}

		base := filepath.Base(path)
		if base == "candela.yml" || base == "candela.yaml" {
			return nil
		}

		relPath, relErr := filepath.Rel(absDir, path)
		if relErr != nil {
			relPath = path
		}

		entry := types.CollectionEntry{
			RelPath: relPath,
			AbsPath: path,
		}

		req, parseErr := LoadFile(path)
		if parseErr != nil {
			entry.ParseError = parseErr
		} else {
			entry.Request = req
		}

		entries = append(entries, entry)
		return nil
	})
	if walkErr != nil {
		return nil, fmt.Errorf("error walking directory %s: %w", dir, walkErr)
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].RelPath < entries[j].RelPath
	})

	return &types.Collection{
		RootPath: absDir,
		Entries:  entries,
	}, nil
}
