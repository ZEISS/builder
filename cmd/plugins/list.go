package plugins

import (
	"fmt"

	"github.com/zeiss/builder/internal/config"
	v1 "github.com/zeiss/builder/pkg/plugins/v1"

	"github.com/spf13/cobra"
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

	plugins, err := v1.Discover(path, v1.DefaultPluginPrefix)
	if err != nil {
		return err
	}

	for _, plugin := range plugins {
		fmt.Println(plugin)
	}

	return nil
}
