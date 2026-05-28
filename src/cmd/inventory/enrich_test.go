package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/repasscloud/inventory/internal/schema"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// enrichCatalogFixture is the path to the shared catalog test fixture.
var enrichCatalogFixture = filepath.Join("..", "..", "testdata", "fixtures", "catalog_test.json")

// makeT580Capture returns a minimal T580 capture JSON (SKU present in catalog_test.json).
func makeT580Capture(t *testing.T) []byte {
	t.Helper()
	root := schema.ListingRoot{
		SchemaVersion: schema.CurrentSchemaVersion,
		Machine: schema.MachineInfo{
			SystemSKUNumber: "20L9001MUS",
			MachineType:     "20L9",
			Manufacturer:    "Lenovo",
			Model:           "ThinkPad T580",
			Serial:          "PF26X6RQ",
			SKUSource:       schema.SKUSourceComputerSystem,
		},
		WWAN: schema.WWANInfo{
			ModemDetected: false,
			Confidence:    schema.WWANAbsent,
			Devices:       []schema.WWANDevice{},
		},
	}
	data, err := json.MarshalIndent(root, "", "  ")
	require.NoError(t, err)
	return data
}

// makeUnknownCapture returns a minimal capture JSON for a SKU not in the catalog.
func makeUnknownCapture(t *testing.T) []byte {
	t.Helper()
	root := schema.ListingRoot{
		SchemaVersion: schema.CurrentSchemaVersion,
		Machine: schema.MachineInfo{
			SystemSKUNumber: "99ZZ999XAU",
			MachineType:     "99ZZ",
			Manufacturer:    "Lenovo",
			Model:           "ThinkPad Unknown",
			Serial:          "UNKNOWN01",
			SKUSource:       schema.SKUSourceComputerSystem,
		},
		WWAN: schema.WWANInfo{
			Confidence: schema.WWANUnknown,
			Devices:    []schema.WWANDevice{},
		},
	}
	data, err := json.MarshalIndent(root, "", "  ")
	require.NoError(t, err)
	return data
}

// saveEnrichFlags saves and restores the enrich flags around a test.
func saveEnrichFlags(t *testing.T) {
	t.Helper()
	savedCatalog := enrichFlags.catalog
	savedOut := enrichFlags.out
	t.Cleanup(func() {
		enrichFlags.catalog = savedCatalog
		enrichFlags.out = savedOut
	})
}

// TestRunEnrich_SuccessInPlace verifies that runEnrich enriches a JSON file in place.
func TestRunEnrich_SuccessInPlace(t *testing.T) {
	saveEnrichFlags(t)
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "PF26X6RQ.json")
	require.NoError(t, os.WriteFile(inputPath, makeT580Capture(t), 0644))

	enrichFlags.catalog = enrichCatalogFixture
	enrichFlags.out = ""

	err := runEnrich(&cobra.Command{}, []string{inputPath})
	require.NoError(t, err)

	data, err := os.ReadFile(inputPath)
	require.NoError(t, err)
	var result schema.ListingRoot
	require.NoError(t, json.Unmarshal(data, &result))

	assert.True(t, result.Metadata.ModelFound, "metadata.modelFound should be true after enrichment")
	assert.Equal(t, "Lenovo", result.Metadata.Manufacturer)
	assert.NotEmpty(t, result.Metadata.EnrichedAt, "metadata.enrichedAt should be populated")
	assert.Contains(t, result.Metadata.ModelGenericName, "T580")
}

// TestRunEnrich_OutFlag verifies --out writes enriched data to a different file without modifying the input.
func TestRunEnrich_OutFlag(t *testing.T) {
	saveEnrichFlags(t)
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "PF26X6RQ.json")
	outputPath := filepath.Join(dir, "PF26X6RQ.enriched.json")
	originalData := makeT580Capture(t)
	require.NoError(t, os.WriteFile(inputPath, originalData, 0644))

	enrichFlags.catalog = enrichCatalogFixture
	enrichFlags.out = outputPath

	err := runEnrich(&cobra.Command{}, []string{inputPath})
	require.NoError(t, err)

	// Input file must be unchanged.
	currentInput, _ := os.ReadFile(inputPath)
	assert.Equal(t, string(originalData), string(currentInput), "input file must not be modified when --out is used")

	// Output file must contain enriched data.
	outData, readErr := os.ReadFile(outputPath)
	require.NoError(t, readErr, "output file should exist")
	var enriched schema.ListingRoot
	require.NoError(t, json.Unmarshal(outData, &enriched))
	assert.True(t, enriched.Metadata.ModelFound)
	assert.NotEmpty(t, enriched.Metadata.EnrichedAt)
}

// TestRunEnrich_SKUNotFound_FileUnchanged verifies that the file is not modified when SKU is absent from catalog.
func TestRunEnrich_SKUNotFound_FileUnchanged(t *testing.T) {
	saveEnrichFlags(t)
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "UNKNOWN01.json")
	originalData := makeUnknownCapture(t)
	require.NoError(t, os.WriteFile(inputPath, originalData, 0644))

	enrichFlags.catalog = enrichCatalogFixture
	enrichFlags.out = ""

	err := runEnrich(&cobra.Command{}, []string{inputPath})
	require.Error(t, err, "should return an error when SKU not found in catalog")
	assert.Contains(t, err.Error(), "99ZZ999XAU")

	// File must not have been modified.
	currentData, _ := os.ReadFile(inputPath)
	assert.Equal(t, string(originalData), string(currentData), "file must not be modified when no metadata found")
}

// TestRunEnrich_MissingInputFile verifies a clear error when the input file does not exist.
func TestRunEnrich_MissingInputFile(t *testing.T) {
	saveEnrichFlags(t)
	enrichFlags.catalog = enrichCatalogFixture

	err := runEnrich(&cobra.Command{}, []string{"/nonexistent/path/missing.json"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing.json")
}

// TestRunEnrich_MissingCatalogFile verifies a clear error when --catalog points to a non-existent file.
func TestRunEnrich_MissingCatalogFile(t *testing.T) {
	saveEnrichFlags(t)
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "test.json")
	require.NoError(t, os.WriteFile(inputPath, makeT580Capture(t), 0644))

	enrichFlags.catalog = "/nonexistent/catalog.json"
	enrichFlags.out = ""

	err := runEnrich(&cobra.Command{}, []string{inputPath})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "catalog")
}

// TestRunEnrich_NotTODO verifies the enrich command no longer returns the TODO stub message.
func TestRunEnrich_NotTODO(t *testing.T) {
	saveEnrichFlags(t)
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "PF26X6RQ.json")
	require.NoError(t, os.WriteFile(inputPath, makeT580Capture(t), 0644))

	enrichFlags.catalog = enrichCatalogFixture
	enrichFlags.out = ""

	err := runEnrich(&cobra.Command{}, []string{inputPath})
	// Whether or not it succeeds, it must not be the TODO stub.
	if err != nil {
		assert.NotContains(t, err.Error(), "TODO", "enrich must not return TODO stub error")
	}
}
