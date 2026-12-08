package plugins

import (
	"github.com/spf13/cobra"
)

func init() {
	PluginsCmd.AddCommand(List)
}

var PluginsCmd = &cobra.Command{
	Use:   "plugins",
	Short: "Manages plugins",
}
