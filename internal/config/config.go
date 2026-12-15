package config

import (
	"cmp"
	"context"
	"embed"
	_ "embed"
	"net/url"
	"os"
	"os/user"
	"path/filepath"
	"runtime"

	"github.com/zeiss/builder/internal/adapters/db"
	"github.com/zeiss/builder/internal/services"
	"github.com/zeiss/builder/pkg/specs"
	"github.com/zeiss/builder/pkg/utils"

	discovery "github.com/zeiss/fiber-discovery"
	"github.com/zeiss/pkg/conv"
	"github.com/zeiss/pkg/dbx"
	"github.com/zeiss/pkg/utilx"
)

//go:embed prompt.md
var Files embed.FS

// DefaultFlags holds the default command line flags.
var DefaultFlags = NewFlags()

// DefaultConfig holds the configuration for the builder.
var DefaultConfig = NewConfig()

const appName = "sparkles"

const (
	// DefaultDataDir is the default data directory for the application.
	DefaultDataDir = "sparkles.db"
	// DefaultPluginDir is the default plugin directory.
	DefaultPluginDir = "plugins"
	// DefaultClientID is the default client ID using the PKCE flow.
	DefaultClientID = "builder-cli"
	// DefaultSpecFileName is the default spec file name.
	DefaultSpecFileName = ".builder.yml"
	// DefaultPath is the default path to store workspace data.
	DefaultPath = ".sparkles"
	// UnknownCwd is the unknown current working directory.
	UnknownCwd = ""
)

// Flags contains the command line flags.
type Flags struct {
	// URL is the URL of the builder server.
	URL string
	// Plugins contains the plugins to use.
	Plugins []string
	// Vars contains the variables to use.
	Vars []string
	// Force indicates whether to force overwrite.
	Force bool
	// Verbose indicates whether to print verbose messages.
	Verbose bool
	// Debug indicates whether to enable debug mode.
	Debug bool
	// Yolo indicates whether to enable yolo mode.
	Yolo bool
	// TaskFlags contains the flags for a task.
	TaskFlags TaskFlags
	// Config is the path to the config file.
	Config string
	// Path is the path to the store file.
	Path string
	// Session is the session ID to use.
	Session string
	// Continue indicates whether to continue a session.
	Continue bool
	// Experimental indicates whether to enable experimental features.
	Experimental bool
}

// NewFlags returns a new flags.
func NewFlags() Flags {
	return Flags{
		Config:       DefaultSpecFileName,
		Experimental: false,
		Path:         DefaultPath,
	}
}

// Config contains the configuration.
type Config struct {
	// Stderr is the stderr file.
	Stderr *os.File
	// Stdin is the stdin file.
	Stdin *os.File
	// Stdout is the stdout file.
	Stdout *os.File
	// Task contains the flags for a task.
	Task TaskFlags
}

// TaskFlags contains the flags for a task.
type TaskFlags struct {
	// Name is the name of the task to execute.
	Name string
}

// New returns a new config.
func NewConfig() Config {
	return Config{
		Stdin:  os.Stdin,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	}
}

// Spec is a helper to load the spec from the config file.
func (f *Flags) Spec() (*specs.Spec, error) {
	path, err := f.ConfigPath()
	if err != nil {
		return nil, err
	}

	s, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	spec := &specs.Spec{}
	if err := spec.UnmarshalYAML(s); err != nil {
		return nil, err
	}

	return spec, nil
}

// Abs returns the absolute path of the config file.
func (f *Flags) ConfigPath() (string, error) {
	return filepath.Abs(f.Config)
}

// AppDirPath returns the path to the main data directory for the application.
func AppDirPath() (string, error) {
	if xdgDataHome := os.Getenv("XDG_DATA_HOME"); utilx.NotEmpty(xdgDataHome) {
		return filepath.Join(xdgDataHome, appName), nil
	}

	if runtime.GOOS == "windows" {
		localAppData := cmp.Or(
			os.Getenv("LOCALAPPDATA"),
			filepath.Join(os.Getenv("USERPROFILE"), "AppData", "Local"),
		)
		return filepath.Join(localAppData, appName), nil
	}

	home, err := HomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, ".local", "share", appName), nil
}

// DataDir returns the path to the data directory for the application.
func DataDir() (string, error) {
	path, err := AppDirPath()
	if err != nil {
		return "", err
	}

	dataDir := filepath.Clean(filepath.Join(path, DefaultDataDir))

	return dataDir, nil
}

// PluginDir returns the path to the plugin directory.
func PluginDir() (string, error) {
	path, err := AppDirPath()
	if err != nil {
		return "", err
	}

	pluginDir := filepath.Clean(filepath.Join(path, DefaultPluginDir))

	return pluginDir, nil
}

// HomeDir returns the home directory.
func HomeDir() (string, error) {
	usr, err := user.Current()
	if err != nil {
		return "", err
	}

	return usr.HomeDir, err
}

// Cwd returns the current working directory.
func Cwd() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	return filepath.Clean(wd), nil
}

// DiscoverWellKnownConfig discovers the well-known configuration for the given URL.
func DiscoverWellKnownConfig(ctx context.Context, u string) (*utils.WellknownConfig, error) {
	config := &utils.WellknownConfig{}

	uri, err := url.JoinPath(u, ".well-known", "builder-configuration")
	if err != nil {
		return nil, err
	}

	client := discovery.NewClient()
	err = client.Discover(ctx, uri, config)
	if err != nil {
		return nil, err
	}

	return config, nil
}

// SetupServices sets up the services for the application.
func SetupServices(ctx context.Context, path string) (services.Service, error) {
	database, err := db.NewDB(db.WithSqlite3(path))
	if err != nil {
		return nil, err
	}

	err = database.Migrate(ctx)
	if err != nil {
		return nil, err
	}

	store, err := dbx.NewDatabase(database.Conn(), db.NewReadTx(), db.NewWriteTx())
	if err != nil {
		return nil, err
	}
	srv := services.NewService(store)

	return srv, nil
}

// DefaultPrompt returns the default prompt string.
func DefaultPrompt() (string, error) {
	prompt, err := Files.ReadFile("prompt.md")
	if err != nil {
		return "", err
	}

	return conv.String(prompt), nil
}
