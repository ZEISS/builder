package plugins

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
	"github.com/zeiss/pkg/filex"
	"github.com/zeiss/pkg/slices"
)

const prefix = "sparkles"

// Manager is responsible for managing plugins.
type Manager struct {
	pluginDir  string
	lookPath   func(string) (string, error)
	newCommand func(string, ...string) *exec.Cmd
	platform   func() (string, string)
	dryRunMode bool
}

// NewManager creates a new Manager instance.
func NewManager(pluginDir string) *Manager {
	return &Manager{
		pluginDir:  pluginDir,
		newCommand: exec.Command,
		platform: func() (string, string) {
			ext := ""
			if runtime.GOOS == "windows" {
				ext = ".exe"
			}
			return fmt.Sprintf("%s-%s", runtime.GOOS, runtime.GOARCH), ext
		},
	}
}

// List returns a list of all plugins.
func (m *Manager) List() []*Plugin {
	plugins, _ := m.list()
	r := make([]*Plugin, len(plugins))
	copy(r, plugins)

	return r
}

// Register registers all plugins with the given root command.
func (m *Manager) Register(root *cobra.Command) error {
	plugins := m.List()

	for _, plugin := range plugins {
		cmd := &cobra.Command{
			Use:                plugin.name,
			Short:              plugin.name,
			DisableFlagParsing: true,
			RunE: func(cmd *cobra.Command, args []string) error {
				args = append([]string{plugin.name}, args...)

				_, err := m.Execute(plugin, args)
				if err != nil {
					return err
				}

				return nil
			},
		}
		root.AddCommand(cmd)
	}

	return nil
}

// Execute executes the given plugin with the given arguments.
func (m *Manager) Execute(plugin *Plugin, args []string) (bool, error) {
	forwardArgs := args[1:]

	externalCmd := m.newCommand(plugin.path, forwardArgs...)

	externalCmd.Stderr = os.Stderr
	externalCmd.Stdout = os.Stdout
	externalCmd.Stdin = os.Stdin

	return true, externalCmd.Run()
}

func (m *Manager) list() ([]*Plugin, error) {
	plugins := make([]*Plugin, 0)

	err := filepath.Walk(m.pluginDir, func(path string, f os.FileInfo, err error) error {
		if err != nil || f.IsDir() {
			return err
		}

		base := filepath.Base(path)
		root, parts := slices.Shift(strings.Split(base, "-")...)
		if root != prefix {
			return nil
		}

		if !filex.IsExecOwner(f.Mode()) {
			return fmt.Errorf("plugins: %s is not executable", path)
		}

		plugin := &Plugin{
			name: strings.Join(parts, "-"),
			path: path,
		}
		plugins = append(plugins, plugin)

		return nil
	})
	if err != nil {
		return nil, err
	}

	return plugins, nil
}
