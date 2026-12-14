package plugins

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/zeiss/builder/internal/config"
)

var List = &cobra.Command{
	Use:   "list",
	Short: "Lists all plugins",
	RunE:  runList,
}

func runList(cmd *cobra.Command, _ []string) error {
	path, err := config.PluginDir()
	if err != nil {
		return err
	}

	manager := NewManager(path)

	plugins := manager.List()
	for _, plugin := range plugins {
		fmt.Println(plugin.name)
	}

	return nil
}
