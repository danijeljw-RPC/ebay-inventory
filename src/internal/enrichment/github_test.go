package enrichment_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/repasscloud/inventory/internal/enrichment"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIsCacheFresh_FreshFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "metadata.json")
	require.NoError(t, os.WriteFile(path, []byte(`{}`), 0644))

	assert.True(t, enrichment.IsCacheFresh(path, 24*time.Hour), "freshly created file should be fresh")
}

func TestIsCacheFresh_MissingFile(t *testing.T) {
	assert.False(t, enrichment.IsCacheFresh("/nonexistent/path/metadata.json", 24*time.Hour))
}

func TestSaveAndLoadCache(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "subdir", "metadata.json")
	data := []byte(`{"version": 1}`)

	require.NoError(t, enrichment.SaveCache(path, data))

	loaded, err := enrichment.LoadCache(path)
	require.NoError(t, err)
	assert.Equal(t, data, loaded)
}
