// Package tests — round-trip consistency tests.
//
// These tests verify that the JSON→unmarshal→generate pipeline is deterministic:
// marshalling and unmarshalling a ListingRoot must produce byte-identical HTML output.
package tests

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/repasscloud/inventory/internal/html"
	"github.com/repasscloud/inventory/internal/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRoundTrip_CaptureToGenerate verifies that:
//
//  1. Loading a fixture JSON and generating HTML produces output html1.
//  2. Re-marshalling root1 to bytes and unmarshalling into root2 produces html2.
//  3. html1 == html2 (byte-identical — pipeline is deterministic).
func TestRoundTrip_CaptureToGenerate(t *testing.T) {
	// Step 1: Load fixture
	fixtureBytes, err := os.ReadFile(filepath.Join("..", "testdata", "captures", "t580_wwan_confirmed.json"))
	require.NoError(t, err)

	var root1 schema.ListingRoot
	require.NoError(t, json.Unmarshal(fixtureBytes, &root1))

	// Step 2: Marshal root1 → normalized bytes → unmarshal into root2
	normalized, err := json.Marshal(&root1)
	require.NoError(t, err)

	var root2 schema.ListingRoot
	require.NoError(t, json.Unmarshal(normalized, &root2))

	// Step 3: Generate HTML from both roots
	html1, err := html.Generate(&root1, html.GenerateOptions{})
	require.NoError(t, err)

	html2, err := html.Generate(&root2, html.GenerateOptions{})
	require.NoError(t, err)

	// Step 4: Assert byte-identical
	assert.Equal(t, html1, html2,
		"HTML output must be byte-identical across marshal→unmarshal round-trip; "+
			"check for non-determinism (map iteration, time.Now(), etc.)")
}

// TestRoundTrip_ValidateAllFixtures loads every JSON file in testdata/captures/ and
// testdata/real-captures/, validates the schema, and generates HTML. All must succeed.
func TestRoundTrip_ValidateAllFixtures(t *testing.T) {
	dirs := []string{
		filepath.Join("..", "testdata", "captures"),
		filepath.Join("..", "testdata", "real-captures"),
	}

	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		require.NoError(t, err, "read dir %s", dir)

		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			if !strings.HasSuffix(strings.ToLower(entry.Name()), ".json") {
				continue
			}

			name := entry.Name()
			fullPath := filepath.Join(dir, name)

			t.Run(filepath.Join(filepath.Base(dir), name), func(t *testing.T) {
				// Parse
				data, err := os.ReadFile(fullPath)
				require.NoError(t, err, "read fixture %s", fullPath)

				var root schema.ListingRoot
				require.NoError(t, json.Unmarshal(data, &root),
					"JSON parse must succeed for %s", name)

				// Schema validate — report warnings but do not fail the test
				errs := schema.Validate(&root)
				if len(errs) > 0 {
					t.Logf("validation warnings for %s (%d):", name, len(errs))
					for _, e := range errs {
						t.Logf("  WARN [%s] %s", e.Field, e.Message)
					}
				}

				// Generate HTML — must succeed
				out, err := html.Generate(&root, html.GenerateOptions{})
				require.NoError(t, err, "HTML generation must succeed for %s", name)
				assert.NotEmpty(t, out, "HTML output must be non-empty for %s", name)
			})
		}
	}
}
