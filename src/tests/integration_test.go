// Package tests contains integration tests for the inventory pipeline.
// Integration tests load real fixture files and exercise the full pipeline:
//
//	JSON fixture → schema.Validate → html.Generate → check output
package tests

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/repasscloud/inventory/internal/html"
	"github.com/repasscloud/inventory/internal/migration"
	"github.com/repasscloud/inventory/internal/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fixtureDir is the path to the testdata/captures directory.
// Must be relative from the tests/ directory.
var fixtureDir = filepath.Join("..", "testdata", "captures")

// loadCapture reads and parses a capture fixture file.
func loadCapture(t *testing.T, filename string) *schema.ListingRoot {
	t.Helper()
	path := filepath.Join(fixtureDir, filename)
	data, err := os.ReadFile(path)
	require.NoError(t, err, "loading fixture: %s", filename)

	var root schema.ListingRoot
	require.NoError(t, json.Unmarshal(data, &root), "parsing fixture: %s", filename)
	return &root
}

// TestIntegration_T580_WWANConfirmed exercises the full pipeline for a T580 with WWAN.
func TestIntegration_T580_WWANConfirmed(t *testing.T) {
	root := loadCapture(t, "t580_wwan_confirmed.json")

	// Validate schema
	errs := schema.Validate(root)
	assert.Empty(t, errs, "t580_wwan_confirmed.json should be valid: %s", schema.ValidationErrorSummary(errs))

	// Generate HTML
	out, err := html.Generate(root, html.GenerateOptions{})
	require.NoError(t, err)

	// Verify key content
	assert.Contains(t, out, "ThinkPad T580")
	assert.Contains(t, out, "512GB NVMe SSD", "should show NVMe SSD, not HDD (Bug Fix 3)")
	assert.Contains(t, out, "Sierra Wireless EM7455")
	assert.Contains(t, out, "confirmed")
	assert.Contains(t, out, "Very Good", "VeryGood grade should render with space (Bug Fix 2)")
	assert.NotContains(t, out, "&amp;bull;", "subtitle must not double-escape (Bug Fix 1)")
}

// TestIntegration_T580_NoWWAN exercises the pipeline for a T580 without WWAN.
func TestIntegration_T580_NoWWAN(t *testing.T) {
	root := loadCapture(t, "t580_no_wwan.json")

	errs := schema.Validate(root)
	assert.Empty(t, errs)

	out, err := html.Generate(root, html.GenerateOptions{})
	require.NoError(t, err)

	// WWAN Path B: chassis capable but no modem
	assert.Contains(t, out, "Not installed")
	assert.Contains(t, out, "PSREF confirmed")

	// Condition should be Excellent
	assert.Contains(t, out, "Excellent")
}

// TestIntegration_T480_ChassisCapable exercises the pipeline for a T480 with empty WWAN slot.
func TestIntegration_T480_ChassisCapable(t *testing.T) {
	root := loadCapture(t, "t480_chassis_capable.json")

	errs := schema.Validate(root)
	assert.Empty(t, errs)

	out, err := html.Generate(root, html.GenerateOptions{})
	require.NoError(t, err)

	assert.Contains(t, out, "NVMe SSD")
	// WWAN Path B: capable chassis, no modem
	assert.Contains(t, out, "Not installed")
}

// TestIntegration_LegacyImport tests importing a legacy JSON and generating HTML from it.
func TestIntegration_LegacyImport(t *testing.T) {
	path := filepath.Join(fixtureDir, "legacy_import_example.json")

	root, err := migration.ImportLegacyJSON(path)
	require.NoError(t, err)

	// Legacy import must have WWAN unknown
	assert.Equal(t, schema.WWANUnknown, root.WWAN.Confidence)
	assert.NotNil(t, root.WWAN.Devices)

	// Generate HTML from legacy import — must not panic
	out, genErr := html.Generate(root, html.GenerateOptions{})
	require.NoError(t, genErr)
	assert.NotEmpty(t, out)

	// WWAN section should show Path D (unknown/legacy)
	assert.Contains(t, out, "legacy import")
}

// TestIntegration_ValidateAllCaptures validates all fixture capture files.
func TestIntegration_ValidateAllCaptures(t *testing.T) {
	fixtures := []string{
		"t580_wwan_confirmed.json",
		"t580_no_wwan.json",
		"t480_chassis_capable.json",
	}

	for _, fixture := range fixtures {
		t.Run(fixture, func(t *testing.T) {
			root := loadCapture(t, fixture)
			errs := schema.Validate(root)
			assert.Empty(t, errs,
				"fixture %s should be valid:\n%s", fixture, schema.ValidationErrorSummary(errs))
		})
	}
}

// TestIntegration_SchemaVersion verifies all fixtures have the correct schema version.
func TestIntegration_SchemaVersion(t *testing.T) {
	fixtures := []string{
		"t580_wwan_confirmed.json",
		"t580_no_wwan.json",
		"t480_chassis_capable.json",
	}

	for _, fixture := range fixtures {
		root := loadCapture(t, fixture)
		assert.Equal(t, schema.CurrentSchemaVersion, root.SchemaVersion,
			"fixture %s should have schemaVersion=%d", fixture, schema.CurrentSchemaVersion)
	}
}
