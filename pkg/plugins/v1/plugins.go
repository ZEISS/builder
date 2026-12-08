package plugins

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"plugin"
	"strings"

	"github.com/zeiss/pkg/filex"
	"github.com/zeiss/pkg/slices"
)

const (
	// DefaultPluginPrefix is the default prefix for plugin discovery.
	DefaultPluginPrefix = "sparkles"
)

// Unknown is the default value for unknown plugin fields.
var Unknown = "unknown"

var _ Plugin = (*NoopPlugin)(nil)

// ErrUnimplemented is returned when a plugin method is not implemented.
var ErrUnimplemented = errors.New("not implemented")

// Plugin interface defines the methods that a plugin must implement.
type Plugin interface {
	// Name returns the name of the plugin.
	Name() string
	// Description returns a brief description of the plugin.
	Description() string
	// Version returns the version of the plugin.
	Version() string
}

// Load loads the plugin with the given name and returns it.
func Load(path string) (Plugin, error) {
	plug, err := plugin.Open(path)
	if err != nil {
		return nil, err
	}

	symPlugin, err := plug.Lookup("Plugin")
	if err != nil {
		return nil, err
	}

	p, ok := symPlugin.(Plugin)
	if !ok {
		return nil, err
	}

	return p, nil
}

// Plugins is a map of plugin names to plugins.
type Plugins map[string]Plugin

// Discover scans the given directory for plugins.
func Discover(path, prefix string) (Plugins, error) {
	plugins := Plugins{}

	filepath.Walk(path, func(path string, f os.FileInfo, err error) error {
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

		p, err := Load(path)
		if err != nil {
			return err
		}

		cmd := strings.Join(parts, "-")
		plugins[cmd] = p

		return nil
	})

	return plugins, nil
}
