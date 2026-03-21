package output

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"

	"github.com/charmbracelet/lipgloss"
	"github.com/imjoe-dev/candela/internal/types"
	"golang.org/x/term"
)

// Options controls what is printed and how.
type Options struct {
	Raw        bool // disable JSON pretty-printing
	OnlyBody   bool // print only the response body
	OnlyStatus bool // print only the status code integer
	Silent     bool // suppress all output
}

var (
	styleSuccess  = lipgloss.NewStyle().Foreground(lipgloss.Color("2")).Bold(true) // green
	styleRedirect = lipgloss.NewStyle().Foreground(lipgloss.Color("3")).Bold(true) // yellow
	styleError    = lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Bold(true) // red
)

// isTTY reports whether w is a terminal.
func isTTY(w io.Writer) bool {
	if f, ok := w.(*os.File); ok {
		return term.IsTerminal(int(f.Fd()))
	}
	return false
}

// colorStatus returns the status string styled by code range, or unstyled if
// w is not a TTY or NO_COLOR is set.
func colorStatus(status string, code int, w io.Writer) string {
	if os.Getenv("NO_COLOR") != "" || !isTTY(w) {
		return status
	}
	switch {
	case code >= 200 && code < 300:
		return styleSuccess.Render(status)
	case code >= 300 && code < 400:
		return styleRedirect.Render(status)
	default:
		return styleError.Render(status)
	}
}

// formatBody returns the body as a string, pretty-printing JSON if applicable.
func formatBody(resp *types.Response, raw bool) string {
	if resp.IsJSON && !raw {
		var v any
		if err := json.Unmarshal(resp.Body, &v); err == nil {
			if pretty, err := json.MarshalIndent(v, "", "  "); err == nil {
				return string(pretty)
			}
		}
	}
	return string(resp.Body)
}

// Print writes the formatted response to w according to opts.
func Print(w io.Writer, resp *types.Response, opts Options) {
	if opts.Silent {
		return
	}

	if opts.OnlyStatus {
		fmt.Fprintf(w, "%d\n", resp.StatusCode)
		return
	}

	body := formatBody(resp, opts.Raw)

	if opts.OnlyBody {
		fmt.Fprintln(w, body)
		return
	}

	// Default: status line + headers + body
	fmt.Fprintln(w, colorStatus(resp.Status, resp.StatusCode, w))
	fmt.Fprintln(w)

	// Print headers in sorted order for deterministic output
	keys := make([]string, 0, len(resp.Headers))
	for k := range resp.Headers {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		for _, v := range resp.Headers[k] {
			fmt.Fprintf(w, "%s: %s\n", k, v)
		}
	}
	fmt.Fprintln(w)

	fmt.Fprintln(w, body)
}
