package cmd

import (
	"github.com/spf13/cobra"
)

var envFile string
var version string

var rootCmd = &cobra.Command{
	Use:   "candela",
	Short: "Run HTTP requests defined in YAML files",
}

func Execute(v string) {
	version = v
	rootCmd.Version = version
	if err := rootCmd.Execute(); err != nil {
		// cobra prints the error
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&envFile, "env", "", "Path to .env file (default: .env in working directory)")
}
