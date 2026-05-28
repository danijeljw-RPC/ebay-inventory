package enrichment_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/repasscloud/inventory/internal/enrichment"
	"github.com/repasscloud/inventory/internal/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// loadTestCatalog reads the catalog_test.json fixture.
func loadTestCatalog(t *testing.T) []byte {
	t.Helper()
	// Traverse up from the package dir to the testdata dir.
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", "catalog_test.json"))
	require.NoError(t, err, "catalog_test.json fixture not found")
	return data
}

// writeCatalogToDir writes catalog data to a temp dir as cache file.
func writeCatalogToDir(t *testing.T, data []byte) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "metadata.json")
	require.NoError(t, os.WriteFile(path, data, 0644))
	return path
}

// makeT580Root returns a minimal ListingRoot for the T580.
func makeT580Root() *schema.ListingRoot {
	return &schema.ListingRoot{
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
}

// makeUnknownRoot returns a ListingRoot for a machine not in the catalog.
func makeUnknownRoot() *schema.ListingRoot {
	return &schema.ListingRoot{
		SchemaVersion: schema.CurrentSchemaVersion,
		Machine: schema.MachineInfo{
			SystemSKUNumber: "20ZZ999XAU",
			MachineType:     "20ZZ",
			Manufacturer:    "Lenovo",
			Model:           "ThinkPad X999",
			Serial:          "UNKNOWN01",
			SKUSource:       schema.SKUSourceComputerSystem,
		},
		WWAN: schema.WWANInfo{
			Confidence: schema.WWANUnknown,
			Devices:    []schema.WWANDevice{},
		},
	}
}

// TestEnrich_SKUFound verifies that a known SKU enriches the ListingRoot correctly.
func TestEnrich_SKUFound(t *testing.T) {
	catalogData := loadTestCatalog(t)
	cachePath := writeCatalogToDir(t, catalogData)

	root := makeT580Root()
	result, err := enrichment.Enrich(root, enrichment.EnrichOptions{
		CachePath:  cachePath,
		Offline:    true,
		CacheTTL:   72 * time.Hour,
	})
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.True(t, result.ModelFound, "T580 SKU should be found in catalog")
	assert.NotNil(t, result.ModelMetadata)

	// Check metadata was applied to root.
	assert.True(t, root.Metadata.ModelFound)
	assert.Equal(t, "Lenovo", root.Metadata.Manufacturer)
	assert.Contains(t, root.Metadata.ModelGenericName, "T580")
	assert.Equal(t, 2018, root.Metadata.YearOfRelease)
	assert.NotEmpty(t, root.Metadata.ScreenBrightnessNits)

	// WWAN capability should be mirrored.
	require.NotNil(t, root.WWAN.CapableChassisKnown)
	assert.True(t, *root.WWAN.CapableChassisKnown, "T580 should be marked WWAN-capable")
}

// TestEnrich_SKUNotFound_PSREFWarning verifies warning generation for unknown SKU.
func TestEnrich_SKUNotFound_PSREFWarning(t *testing.T) {
	catalogData := loadTestCatalog(t)
	cachePath := writeCatalogToDir(t, catalogData)

	root := makeUnknownRoot()
	result, err := enrichment.Enrich(root, enrichment.EnrichOptions{
		CachePath: cachePath,
		Offline:   true,
		CacheTTL:  72 * time.Hour,
	})
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.False(t, result.ModelFound, "unknown SKU should not be found")

	// Should have SKU_NOT_FOUND warning.
	var foundWarn bool
	for _, w := range result.Warnings {
		if w.Code == enrichment.WarnSKUNotFound {
			foundWarn = true
			break
		}
	}
	assert.True(t, foundWarn, "SKU_NOT_FOUND warning should be present")
	assert.False(t, root.Metadata.ModelFound)
}

// TestEnrich_OfflineMode_CacheExists verifies offline mode uses local cache successfully.
func TestEnrich_OfflineMode_CacheExists(t *testing.T) {
	catalogData := loadTestCatalog(t)
	cachePath := writeCatalogToDir(t, catalogData)

	root := makeT580Root()
	result, err := enrichment.Enrich(root, enrichment.EnrichOptions{
		CachePath:   cachePath,
		Offline:     true,
		CacheTTL:    72 * time.Hour,
		CatalogURL:  "http://127.0.0.1:0/should-not-be-called", // unreachable
	})
	require.NoError(t, err)
	assert.True(t, result.CacheUsed)
	assert.True(t, result.ModelFound)
}

// TestEnrich_OfflineMode_NoCacheFails verifies offline mode with no cache returns error.
func TestEnrich_OfflineMode_NoCacheFails(t *testing.T) {
	dir := t.TempDir()
	nonExistentCache := filepath.Join(dir, "does_not_exist.json")

	root := makeT580Root()
	_, err := enrichment.Enrich(root, enrichment.EnrichOptions{
		CachePath: nonExistentCache,
		Offline:   true,
	})
	require.Error(t, err)
	assert.ErrorIs(t, err, enrichment.ErrOfflineMode, "should return ErrOfflineMode when no cache and offline mode")
}

// TestEnrich_WWANConflict verifies conflict detection when catalog says capable but no modem detected.
func TestEnrich_WWANConflict(t *testing.T) {
	catalogData := loadTestCatalog(t)
	cachePath := writeCatalogToDir(t, catalogData)

	root := makeT580Root()
	// Explicitly mark WWAN as absent (detection ran, nothing found).
	root.WWAN.ModemDetected = false
	root.WWAN.Confidence = schema.WWANAbsent

	result, err := enrichment.Enrich(root, enrichment.EnrichOptions{
		CachePath: cachePath,
		Offline:   true,
		CacheTTL:  72 * time.Hour,
	})
	require.NoError(t, err)

	// Should have a WWAN_CONFLICT warning.
	var foundConflict bool
	for _, w := range result.Warnings {
		if w.Code == enrichment.WarnWWANConflict {
			foundConflict = true
			break
		}
	}
	assert.True(t, foundConflict, "WWAN_CONFLICT warning should appear when catalog says capable but modem absent")
}

// TestEnrich_StaleCacheWarning verifies that a cache older than 7 days triggers a stale warning.
func TestEnrich_StaleCacheWarning(t *testing.T) {
	catalogData := loadTestCatalog(t)
	dir := t.TempDir()
	cachePath := filepath.Join(dir, "metadata.json")
	require.NoError(t, os.WriteFile(cachePath, catalogData, 0644))

	// Wind back the modification time to 10 days ago.
	oldTime := time.Now().Add(-10 * 24 * time.Hour)
	require.NoError(t, os.Chtimes(cachePath, oldTime, oldTime))

	root := makeT580Root()
	result, err := enrichment.Enrich(root, enrichment.EnrichOptions{
		CachePath:  cachePath,
		Offline:    true,
		CacheTTL:   30 * 24 * time.Hour, // large TTL so cache isn't rejected
	})
	require.NoError(t, err)

	var foundStale bool
	for _, w := range result.Warnings {
		if w.Code == enrichment.WarnMetadataStale {
			foundStale = true
			break
		}
	}
	assert.True(t, foundStale, "METADATA_STALE warning should appear for cache older than 7 days")
}

// TestCatalog_LoadFromFile_LegacyFormat verifies loading the legacy config.json format.
func TestCatalog_LoadFromFile_LegacyFormat(t *testing.T) {
	// Create a minimal legacy-format catalog (flat SKU map, no schemaVersion).
	legacyData := []byte(`{
		"20L9001MUS": {
			"manufacturer": "Lenovo",
			"modelGenericName": "T580 ThinkPad (type 20L9, 20LA)",
			"yearOfRelease": 2018,
			"wwanCapableChassisKnown": true
		}
	}`)

	catalog, err := enrichment.LoadFromFile(legacyData)
	require.NoError(t, err)
	require.NotNil(t, catalog)

	meta, found := catalog.LookupBySKU("20L9001MUS")
	assert.True(t, found, "T580 should be found in legacy catalog")
	require.NotNil(t, meta)
	assert.Equal(t, "Lenovo", meta.Manufacturer)
	assert.Equal(t, "20L9", meta.MachineType)
}

// TestCatalog_LookupByMachineType verifies 4-char machine type lookup.
func TestCatalog_LookupByMachineType(t *testing.T) {
	catalogData := loadTestCatalog(t)
	catalog, err := enrichment.LoadFromFile(catalogData)
	require.NoError(t, err)

	results, found := catalog.LookupByMachineType("20L9")
	assert.True(t, found, "machine type 20L9 should be found")
	assert.NotEmpty(t, results)
	assert.Equal(t, "20L9001MUS", results[0].SKU)
}

// TestFormatPSREFWarning verifies the PSREF warning message format.
func TestFormatPSREFWarning(t *testing.T) {
	root := makeUnknownRoot()
	warning := enrichment.FormatPSREFWarning(root, nil)

	assert.Contains(t, warning, "20ZZ999XAU")
	assert.Contains(t, warning, "PSREF")
	assert.Contains(t, warning, "wwanCapable")
	assert.Contains(t, warning, "UNKNOWN01")
}

// TestIsCatalogCompatible verifies schema version checking.
func TestIsCatalogCompatible(t *testing.T) {
	v1Data, _ := json.Marshal(map[string]interface{}{"schemaVersion": 1})
	assert.True(t, enrichment.IsCatalogCompatible(v1Data))

	// Legacy format (no schemaVersion) should also be compatible.
	legacyData := []byte(`{"20L9001MUS": {"manufacturer": "Lenovo"}}`)
	assert.True(t, enrichment.IsCatalogCompatible(legacyData))
}
