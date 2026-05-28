// Package enrichment implements GitHub metadata catalog fetching and enrichment.
package enrichment

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// DefaultCatalogURL is the raw GitHub URL for the catalog.json catalog.
const DefaultCatalogURL = "https://raw.githubusercontent.com/danijeljw-RPC/ebay-inventory/main/catalog.json"

// FetchCatalog downloads the catalog JSON from a GitHub raw URL.
// Uses GITHUB_TOKEN environment variable if available.
func FetchCatalog(url string) ([]byte, error) {
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	// Use GitHub token if available to avoid rate limiting
	if token := os.Getenv("GITHUB_TOKEN"); token != "" {
		req.Header.Set("Authorization", "token "+token)
	}

	req.Header.Set("Accept", "application/vnd.github.v3.raw")
	req.Header.Set("User-Agent", "inventory/0.1.0")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch catalog: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("catalog fetch returned HTTP %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read catalog response: %w", err)
	}

	return data, nil
}

// catalogSchemaVersionFromBytes extracts the schemaVersion field from raw catalog JSON
// without fully parsing the catalog. Returns 0 if not found.
func catalogSchemaVersionFromBytes(data []byte) int {
	var partial struct {
		SchemaVersion int `json:"schemaVersion"`
	}
	if err := json.Unmarshal(data, &partial); err != nil {
		return 0
	}
	return partial.SchemaVersion
}

// IsCatalogCompatible returns true if the cached catalog JSON has a compatible schema version.
// If the cached version is lower than CurrentCatalogSchemaVersion, a refresh is needed.
func IsCatalogCompatible(data []byte) bool {
	v := catalogSchemaVersionFromBytes(data)
	// v == 0 means legacy config.json format (no version field) — still compatible.
	return v == 0 || v >= CurrentCatalogSchemaVersion
}
