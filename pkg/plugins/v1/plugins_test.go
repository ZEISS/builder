package plugins_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/zeiss/builder/pkg/plugins/v1"
)

func setupTestDir(t *testing.T, files map[string]string) string {
	t.Helper()

	baseDir := t.TempDir()

	for relPath, content := range files {
		fullPath := filepath.Join(baseDir, relPath)

		err := os.MkdirAll(filepath.Dir(fullPath), 0o755)
		require.NoError(t, err)

		err = os.WriteFile(fullPath, []byte(content), 0o755)
		require.NoError(t, err)
	}

	return baseDir
}

func TestDiscover(t *testing.T) {
	tests := []struct {
		name     string
		prefix   string
		files    map[string]string
		expected plugins.Plugins
	}{
		{
			name:   "discover only with available plugins",
			prefix: "sparkles",
			files: map[string]string{
				"sparkles-demo": "",
				"fizzy-buzzy":   "",
			},
			expected: plugins.Plugins{
				"sparkles-demo": &plugins.NoopPlugin{},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			baseDir := setupTestDir(t, test.files)
			defer os.RemoveAll(baseDir)

			plugins, err := plugins.Discover(baseDir, test.prefix)
			require.NoError(t, err)
			require.Equal(t, test.expected, plugins)
		})
	}
}
