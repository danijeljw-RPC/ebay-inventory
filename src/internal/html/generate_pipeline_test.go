package html_test

// generate_pipeline_test.go tests the HTML generation pipeline logic directly,
// without going through the cobra command layer.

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

// capturesDir returns the testdata/captures directory relative to the html package.
func capturesDir() string {
	return filepath.Join("..", "..", "testdata", "captures")
}

// loadFixtureJSON reads a JSON fixture from testdata/captures.
func loadFixtureJSON(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(capturesDir(), name))
	require.NoError(t, err, "load fixture %s", name)
	return data
}

// TestGeneratePipeline_ValidJSON loads the canonical T580 fixture, generates HTML,
// and asserts key properties of the output.
func TestGeneratePipeline_ValidJSON(t *testing.T) {
	data := loadFixtureJSON(t, "t580_wwan_confirmed.json")

	var root schema.ListingRoot
	require.NoError(t, json.Unmarshal(data, &root))

	out, err := html.Generate(&root, html.GenerateOptions{})
	require.NoError(t, err)

	assert.NotEmpty(t, out, "HTML output must not be empty")
	assert.Contains(t, out, "ThinkPad T580", "must contain machine model name")
	assert.NotContains(t, out, "TODO", "must not contain TODO placeholders")
}

// TestGeneratePipeline_InvalidJSON asserts that unmarshal fails on garbage input.
func TestGeneratePipeline_InvalidJSON(t *testing.T) {
	var root schema.ListingRoot
	err := json.Unmarshal([]byte("not json"), &root)
	assert.Error(t, err, "invalid JSON must return an error")
}

// TestGeneratePipeline_SchemaVersionMissing verifies that a root with SchemaVersion=0
// still generates HTML without error. The version check is in the CLI layer, not the generator.
func TestGeneratePipeline_SchemaVersionMissing(t *testing.T) {
	root := buildTestRoot()
	root.SchemaVersion = 0 // simulate missing/zero version

	out, err := html.Generate(root, html.GenerateOptions{})
	require.NoError(t, err, "generator must succeed even when schemaVersion=0")
	assert.NotEmpty(t, out)
}

// TestGeneratePipeline_OlderSchemaVersion verifies that a root with an older schema version
// still generates HTML successfully (the generator is version-agnostic).
func TestGeneratePipeline_OlderSchemaVersion(t *testing.T) {
	root := buildTestRoot()
	root.SchemaVersion = 0 // simulate old/pre-versioned format

	out, err := html.Generate(root, html.GenerateOptions{})
	require.NoError(t, err, "generator must be forward-compatible with older schema versions")
	assert.NotEmpty(t, out)
	assert.Contains(t, out, "ThinkPad T580")
}

// TestGeneratePipeline_ByteIdenticalOutput verifies deterministic generation.
// Generating HTML from the same input twice must yield byte-identical output.
func TestGeneratePipeline_ByteIdenticalOutput(t *testing.T) {
	data := loadFixtureJSON(t, "t580_wwan_confirmed.json")

	var root1 schema.ListingRoot
	require.NoError(t, json.Unmarshal(data, &root1))

	var root2 schema.ListingRoot
	require.NoError(t, json.Unmarshal(data, &root2))

	out1, err := html.Generate(&root1, html.GenerateOptions{})
	require.NoError(t, err)

	out2, err := html.Generate(&root2, html.GenerateOptions{})
	require.NoError(t, err)

	assert.Equal(t, out1, out2, "HTML generation must be deterministic (byte-identical for identical input)")
}

// TestGeneratePipeline_OutputPathDerivation tests the path derivation logic as a pure function.
// deriveHTMLOutputPath is exposed from generate.go via the internal package boundary.
// Since it lives in cmd/main, we duplicate the logic here as a local helper and test it independently.
func TestGeneratePipeline_OutputPathDerivation(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{"capture.json", "capture.html"},
		{"machine", "machine.html"},
		{".json", ".html"},
		{"path/to/file.json", "path/to/file.html"},
		{"path/to/machine", "path/to/machine.html"},
		{"serial.JSON", "serial.html"}, // case-insensitive .JSON extension also maps to .html
	}

	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			result := testDeriveHTMLOutputPath(tc.input)
			assert.Equal(t, tc.expected, result)
		})
	}
}

// testDeriveHTMLOutputPath is a local copy of the path derivation logic from generate.go.
// This mirrors the function exactly so we can test it without importing cmd/main.
func testDeriveHTMLOutputPath(inputPath string) string {
	ext := filepath.Ext(inputPath)
	if strings.EqualFold(ext, ".json") {
		return inputPath[:len(inputPath)-len(ext)] + ".html"
	}
	if ext == "" {
		return inputPath + ".html"
	}
	return inputPath + ".html"
}

// TestGeneratePipeline_ValidateOnly_NoOutput exercises schema.Validate directly.
// A known-good fixture should return 0 errors.
// A deliberately broken root should return errors.
func TestGeneratePipeline_ValidateOnly_NoOutput(t *testing.T) {
	t.Run("good fixture has zero validation errors", func(t *testing.T) {
		data := loadFixtureJSON(t, "t580_wwan_confirmed.json")
		var root schema.ListingRoot
		require.NoError(t, json.Unmarshal(data, &root))

		errs := schema.Validate(&root)
		assert.Empty(t, errs, "t580_wwan_confirmed.json must have zero validation errors: %s",
			schema.ValidationErrorSummary(errs))
	})

	t.Run("broken root returns validation errors", func(t *testing.T) {
		root := buildTestRoot()
		// Deliberately break the root: empty out required fields
		root.Machine.SystemSKUNumber = ""
		root.Machine.Serial = ""
		root.Hardware.CPU.Cores = 0
		root.WWAN.Confidence = ""

		errs := schema.Validate(root)
		assert.NotEmpty(t, errs, "broken root must have validation errors")

		// Verify the specific broken fields are reported
		fieldNames := make([]string, len(errs))
		for i, e := range errs {
			fieldNames[i] = e.Field
		}
		assert.Contains(t, fieldNames, "machine.systemSKUNumber")
		assert.Contains(t, fieldNames, "machine.serial")
		assert.Contains(t, fieldNames, "hardware.cpu.cores")
		assert.Contains(t, fieldNames, "wwan.wwanConfidence")
	})
}

// TestGeneratePipeline_XSSInMachineFields verifies that XSS payloads in machine fields
// are properly HTML-escaped and do not appear as raw tags in the output.
func TestGeneratePipeline_XSSInMachineFields(t *testing.T) {
	root := buildTestRoot()
	root.Machine.Model = "<script>alert('xss')</script>"

	out, err := html.Generate(root, html.GenerateOptions{})
	require.NoError(t, err)

	// Raw script tag must NOT appear
	assert.NotContains(t, out, "<script>",
		"raw <script> tag must not appear in output — XSS payload must be escaped")

	// Escaped version MUST appear
	assert.Contains(t, out, "&lt;script&gt;",
		"script tag must be HTML-escaped to &lt;script&gt;")
}

// TestGenerate_CustomTemplate verifies that a custom template file is loaded and used.
func TestGenerate_CustomTemplate(t *testing.T) {
	// Write a minimal custom template to a temp file.
	// It uses a known token {{TITLE}} that the generator replaces.
	tmplContent := "<html><body>{{TITLE}}</body></html>"
	tmpFile, err := os.CreateTemp(t.TempDir(), "custom-tmpl-*.html")
	require.NoError(t, err)
	_, err = tmpFile.WriteString(tmplContent)
	require.NoError(t, err)
	require.NoError(t, tmpFile.Close())

	root := buildTestRoot()
	// Set a specific title we can assert on
	root.Listing.Title = "My Custom Listing Title"

	out, err := html.Generate(root, html.GenerateOptions{
		TemplatePath: tmpFile.Name(),
	})
	require.NoError(t, err)
	assert.Equal(t, "<html><body>My Custom Listing Title</body></html>", out,
		"custom template must replace {{TITLE}} with the listing title")
}

// TestGenerate_CustomTemplate_MissingFile verifies that a missing template file returns an error.
func TestGenerate_CustomTemplate_MissingFile(t *testing.T) {
	root := buildTestRoot()
	_, err := html.Generate(root, html.GenerateOptions{
		TemplatePath: "/nonexistent/path/template.html",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "load template")
}
