package plugins

import (
	"sync"

	"github.com/spf13/cobra"
)

func init() {
	PluginsCmd.AddCommand(List)
}

// Plugin represents a plugin on the system.
type Plugin struct {
	path string
	name string

	mu sync.RWMutex
}

var PluginsCmd = &cobra.Command{
	Use:   "plugins",
	Short: "Manages plugins",
}
