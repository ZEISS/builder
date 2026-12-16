package files

import (
	"context"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"
	"github.com/zeiss/builder/internal/models"
	"github.com/zeiss/builder/pkg/sbac"
)

type uploadStorage struct {
	fiber.Storage
	files map[string][]byte
}

func (s *uploadStorage) SetWithContext(_ context.Context, key string, data []byte, _ time.Duration) error {
	s.files[key] = data
	return nil
}

func TestUploadFile(t *testing.T) {
	for _, tc := range []struct {
		name     string
		filename string
		wantKey  string
	}{
		{"Windows root", `\index.html`, "test-site/index.html"},
		{"Unix root", "/index.html", "test-site/index.html"},
		{"relative", "index.html", "test-site/index.html"},
		{"parent traversal stays within site", "../../other-site/index.html", "test-site/other-site/index.html"},
		{"Windows nested", `docs\guide\index.html`, "test-site/docs/guide/index.html"},
		{"Unix nested", "docs/guide/index.html", "test-site/docs/guide/index.html"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			storage := &uploadStorage{files: make(map[string][]byte)}
			data := []byte("<html>test upload</html>")
			err := New(storage).UploadFile(t.Context(), &sbac.Site{Name: "test-site"}, &models.File{Name: tc.filename, Data: data})
			require.NoError(t, err)
			require.Equal(t, map[string][]byte{tc.wantKey: data}, storage.files)
		})
	}
}
