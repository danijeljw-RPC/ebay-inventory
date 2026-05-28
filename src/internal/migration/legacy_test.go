package migration_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/repasscloud/inventory/internal/migration"
	"github.com/repasscloud/inventory/internal/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const legacyJSONExample = `{
  "MachineType": "20L9001MUS",
  "SerialNumber": "PF26X6RQ",
  "Manufacturer": "Lenovo",
  "Model": "ThinkPad T580",
  "OS": {
    "Product": "Windows 10 Pro",
    "DisplayVersion": "22H2"
  },
  "ConditionGrade": "Good"
}`

func TestImportLegacyJSON_BasicFields(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "legacy.json")
	require.NoError(t, os.WriteFile(path, []byte(legacyJSONExample), 0644))

	root, err := migration.ImportLegacyJSON(path)
	require.NoError(t, err)
	require.NotNil(t, root)

	assert.Equal(t, schema.CurrentSchemaVersion, root.SchemaVersion)
	assert.Equal(t, "20L9001MUS", root.Machine.SystemSKUNumber)
	assert.Equal(t, "PF26X6RQ", root.Machine.Serial)
	assert.Equal(t, "Lenovo", root.Machine.Manufacturer)
	assert.Equal(t, "ThinkPad T580", root.Machine.Model)
	assert.Equal(t, schema.SKUSourceLegacyTXTParse, root.Machine.SKUSource)
}

func TestImportLegacyJSON_WWANAlwaysUnknown(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "legacy.json")
	require.NoError(t, os.WriteFile(path, []byte(legacyJSONExample), 0644))

	root, err := migration.ImportLegacyJSON(path)
	require.NoError(t, err)

	// WWAN must always be "unknown" for legacy imports — detection was never run
	assert.Equal(t, schema.WWANUnknown, root.WWAN.Confidence,
		"legacy imports must have wwanConfidence=unknown (detection was not run)")
	assert.NotNil(t, root.WWAN.Devices, "wwanDevices must not be nil")
	assert.Empty(t, root.WWAN.Devices, "wwanDevices must be empty array for legacy import")
	assert.Contains(t, root.WWAN.Notes, "migrate-legacy",
		"notes should mention migration")
}

func TestImportLegacyJSON_ToolFields(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "legacy.json")
	require.NoError(t, os.WriteFile(path, []byte(legacyJSONExample), 0644))

	root, err := migration.ImportLegacyJSON(path)
	require.NoError(t, err)

	assert.Equal(t, "migrate-legacy", root.Tool.CapturedBy)
	assert.Equal(t, "inventory", root.Tool.Name)
}

func TestImportLegacyJSON_OutputValidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "legacy.json")
	require.NoError(t, os.WriteFile(path, []byte(legacyJSONExample), 0644))

	root, err := migration.ImportLegacyJSON(path)
	require.NoError(t, err)

	// Verify we can round-trip to JSON
	data, err := json.Marshal(root)
	require.NoError(t, err)
	assert.NotEmpty(t, data)
}
