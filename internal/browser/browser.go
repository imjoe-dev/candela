package browser

import (
	"errors"
	"fmt"
	"sort"

	"github.com/charmbracelet/huh"
	"github.com/imjoe-dev/candela/internal/types"
)

// ErrCancelled is returned when the user cancels the selection (Ctrl+C / Escape).
var ErrCancelled = errors.New("cancelled")

// Select presents an interactive terminal UI listing all entries in col and
// returns the entry the user selects. It returns ErrCancelled if the user
// presses Ctrl+C or Escape, and an error if the collection has no entries.
func Select(col *types.Collection) (*types.CollectionEntry, error) {
	if len(col.Entries) == 0 {
		return nil, errors.New("collection has no entries")
	}

	// Sort entries by RelPath so folder structure is preserved in display order.
	sorted := make([]types.CollectionEntry, len(col.Entries))
	copy(sorted, col.Entries)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].RelPath < sorted[j].RelPath
	})

	// Build huh options.
	options := make([]huh.Option[int], len(sorted))
	for i, entry := range sorted {
		label := entry.RelPath
		if entry.ParseError != nil {
			label = fmt.Sprintf("%s [parse error]", label)
		}
		options[i] = huh.NewOption(label, i)
	}

	var selectedIdx int
	sel := huh.NewSelect[int]().
		Title("Select a request").
		Options(options...).
		Value(&selectedIdx)

	err := huh.NewForm(huh.NewGroup(sel)).Run()
	if err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return nil, ErrCancelled
		}
		return nil, err
	}

	result := sorted[selectedIdx]
	return &result, nil
}
