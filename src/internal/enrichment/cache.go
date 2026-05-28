package enrichment

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// statFile is a thin wrapper around os.Stat, extracted for testability.
var statFile = os.Stat

// DefaultCacheTTL is how long the local catalog cache is considered fresh.
const DefaultCacheTTL = 24 * time.Hour

// CacheDir returns the platform-appropriate cache directory path.
func CacheDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".inventory"
	}
	return filepath.Join(home, ".inventory")
}

// CacheFilePath returns the full path to the metadata cache file.
func CacheFilePath() string {
	return filepath.Join(CacheDir(), "metadata.json")
}

// IsCacheFresh returns true if the cache file exists and is within the TTL.
func IsCacheFresh(path string, ttl time.Duration) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return time.Since(info.ModTime()) < ttl
}

// SaveCache writes data to the cache file, creating directories as needed.
func SaveCache(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create cache dir %q: %w", dir, err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write cache %q: %w", path, err)
	}
	return nil
}

// LoadCache reads the cache file and returns its contents.
func LoadCache(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read cache %q: %w", path, err)
	}
	return data, nil
}
