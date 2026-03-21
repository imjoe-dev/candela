package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/imjoe-dev/candela/internal/config"
	"github.com/imjoe-dev/candela/internal/env"
	"github.com/imjoe-dev/candela/internal/interpolate"
	"github.com/imjoe-dev/candela/internal/loader"
	"github.com/imjoe-dev/candela/internal/output"
	"github.com/imjoe-dev/candela/internal/runner"
	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:   "run <file>",
	Short: "Run a YAML request file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		// 1. Load environment
		environ, err := env.Load(envFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %s\n", err)
			os.Exit(1)
		}

		// 2. Parse the YAML request file
		req, err := loader.LoadFile(args[0])
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %s\n", err)
			os.Exit(1)
		}

		// 3. Load base config and merge defaults into request.
		cfg, err := config.Load()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %s\n", err)
			os.Exit(1)
		}
		req = config.MergeIntoRequest(cfg, req)

		// 4. Interpolate ${VAR} references
		resolved, err := interpolate.ApplyToRequest(req, environ)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %s\n", err)
			os.Exit(1)
		}

		// 5. Execute the HTTP request
		resp, err := runner.Run(resolved, version, 30*time.Second)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %s\n", err)
			os.Exit(1)
		}

		// 6. Print the response
		raw, _ := cmd.Flags().GetBool("raw")
		onlyBody, _ := cmd.Flags().GetBool("only-body")
		onlyStatus, _ := cmd.Flags().GetBool("only-status")
		silent, _ := cmd.Flags().GetBool("silent")

		opts := output.Options{
			Raw:        raw,
			OnlyBody:   onlyBody,
			OnlyStatus: onlyStatus,
			Silent:     silent,
		}

		output.Print(os.Stdout, resp, opts)
		return nil
	},
}

func init() {
	runCmd.Flags().Bool("raw", false, "Disable JSON pretty-printing")
	runCmd.Flags().Bool("only-body", false, "Print only the response body")
	runCmd.Flags().Bool("only-status", false, "Print only the HTTP status code")
	runCmd.Flags().Bool("silent", false, "Suppress all output")
	rootCmd.AddCommand(runCmd)
}
