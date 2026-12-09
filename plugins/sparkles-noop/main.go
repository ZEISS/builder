// Package main is the entrypoint for the gh-token CLI
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// Version is the version of the plugin.
const Version = "1.0.0"

type flags struct {
	Message string
}

var f flags

func init() {
	noopCmd.PersistentFlags().StringVar(&f.Message, "message", "howdy cowboy!", "message to print")
}

var noopCmd = &cobra.Command{
	Use:     "sparkles-noop",
	Version: Version,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println(f.Message)
		return nil
	},
}

func main() {
	err := noopCmd.Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
