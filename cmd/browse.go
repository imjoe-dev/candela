package cmd

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"

	"github.com/imjoe-dev/candela/internal/browser"
	"github.com/imjoe-dev/candela/internal/config"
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
		// 1. Load collection from directory once.
		col, err := loader.LoadCollection(args[0])
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %s\n", err)
			os.Exit(1)
		}

		if len(col.Entries) == 0 {
			fmt.Fprintf(os.Stderr, "error: no .yaml or .yml request files found in %s\n", args[0])
			os.Exit(1)
		}

		// 2. Load environment once.
		environment, err := env.Load(envFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %s\n", err)
			os.Exit(1)
		}

		// 3. Load base config once.
		cfg, err := config.Load()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %s\n", err)
			os.Exit(1)
		}

		// 4. Session loop — exits only on Escape / Ctrl+C.
		version := cmd.Root().Version
		for {
			entry, err := browser.Select(col)
			if err != nil {
				if errors.Is(err, browser.ErrCancelled) {
					break
				}
				fmt.Fprintf(os.Stderr, "error: %s\n", err)
				continue
			}

			if entry.ParseError != nil {
				fmt.Fprintf(os.Stderr, "error: %s\n", entry.ParseError)
				continue
			}

			merged := config.MergeIntoRequest(cfg, entry.Request)

			resolved, err := interpolate.ApplyToRequest(merged, environment)
			if err != nil {
				fmt.Fprintf(os.Stderr, "error: %s\n", err)
				continue
			}

			resp, err := runner.Run(resolved, version, 30*time.Second)
			if err != nil {
				fmt.Fprintf(os.Stderr, "error: %s\n", err)
				continue
			}

			output.Print(os.Stdout, resp, browseOpts)
			printSeparator()
		}

		return nil
	},
}

func printSeparator() {
	rule := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render(strings.Repeat("─", 40))
	fmt.Println(rule)
}

func init() {
	rootCmd.AddCommand(browseCmd)
	browseCmd.Flags().BoolVar(&browseOpts.Raw, "raw", false, "Disable JSON pretty-printing")
	browseCmd.Flags().BoolVar(&browseOpts.OnlyBody, "only-body", false, "Print only the response body")
	browseCmd.Flags().BoolVar(&browseOpts.OnlyStatus, "only-status", false, "Print only the status code")
	browseCmd.Flags().BoolVar(&browseOpts.Silent, "silent", false, "Suppress all output")
}
