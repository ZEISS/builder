package main

import (
	"context"
	"log"
	"os"

	"github.com/zeiss/builder/cmd"
	"github.com/zeiss/builder/cmd/plugins"
	"github.com/zeiss/builder/internal/config"
	"github.com/zeiss/builder/internal/versions"

	"github.com/charmbracelet/fang"
)

func main() {
	log.SetFlags(0)
	log.SetOutput(os.Stderr)

	path, err := config.PluginDir()
	if err != nil {
		os.Exit(1)
	}

	manager := plugins.NewManager(path)
	err = manager.Register(cmd.RootCmd)
	if err != nil {
		os.Exit(1)
	}

	err = fang.Execute(
		context.Background(),
		cmd.RootCmd,
		fang.WithVersion(versions.VersionString),
	)
	if err != nil {
		os.Exit(1)
	}
}
