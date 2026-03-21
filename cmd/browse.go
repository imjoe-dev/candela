package cmd

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/imjoe-dev/candela/internal/browser"
	"github.com/imjoe-dev/candela/internal/env"
	"github.com/imjoe-dev/candela/internal/interpolate"
	"github.com/imjoe-dev/candela/internal/loader"
	"github.com/imjoe-dev/candela/internal/output"
	"github.com/imjoe-dev/candela/internal/runner"
)

var browseOpts output.Options

var browseCmd = &cobra.Command{
	Use:   "browse <dir>",
	Short: "Browse a folder of requests and run one interactively",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		// 1. Load collection from directory.
		col, err := loader.LoadCollection(args[0])
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %s\n", err)
			os.Exit(1)
		}

		// 2. Ensure at least one entry exists.
		if len(col.Entries) == 0 {
			fmt.Fprintf(os.Stderr, "error: no .yaml or .yml request files found in %s\n", args[0])
			os.Exit(1)
		}

		// 3. Present interactive TUI.
		entry, err := browser.Select(col)
		if err != nil {
			if errors.Is(err, browser.ErrCancelled) {
				os.Exit(0)
			}
			fmt.Fprintf(os.Stderr, "error: %s\n", err)
			os.Exit(1)
		}

		// 4. Check for parse error on selected entry.
		if entry.ParseError != nil {
			fmt.Fprintf(os.Stderr, "error: %s\n", entry.ParseError)
			os.Exit(1)
		}

		// 5. Load environment.
		environment, err := env.Load(envFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %s\n", err)
			os.Exit(1)
		}

		// 6. Interpolate variables into request.
		resolved, err := interpolate.ApplyToRequest(entry.Request, environment)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %s\n", err)
			os.Exit(1)
		}

		// 7. Execute the request.
		version := cmd.Root().Version
		resp, err := runner.Run(resolved, version, 30*time.Second)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %s\n", err)
			os.Exit(1)
		}

		// 8. Print response.
		output.Print(os.Stdout, resp, browseOpts)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(browseCmd)
	browseCmd.Flags().BoolVar(&browseOpts.Raw, "raw", false, "Disable JSON pretty-printing")
	browseCmd.Flags().BoolVar(&browseOpts.OnlyBody, "only-body", false, "Print only the response body")
	browseCmd.Flags().BoolVar(&browseOpts.OnlyStatus, "only-status", false, "Print only the status code")
	browseCmd.Flags().BoolVar(&browseOpts.Silent, "silent", false, "Suppress all output")
}
