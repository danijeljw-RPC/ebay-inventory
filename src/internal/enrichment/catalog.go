// Package enrichment - catalog.go implements the in-memory metadata catalog.
package enrichment

import (
	"encoding/json"
	"fmt"
	"strings"
)

// CurrentCatalogSchemaVersion is the expected schema version for catalog JSON.
const CurrentCatalogSchemaVersion = 1

// ModelMetadata holds PSREF-derived metadata for a specific machine SKU.
type ModelMetadata struct {
	SKU                string    `json:"sku"`
	MachineType        string    `json:"machineType"` // first 4 chars of SKU
	Family             string    `json:"family"`
	Series             string    `json:"series,omitempty"`
	Generation         int       `json:"generation,omitempty"`
	ReleasedYear       int       `json:"releasedYear,omitempty"`
	CPU                string    `json:"cpu,omitempty"`
	MaxRAMSlots        int       `json:"maxRamSlots,omitempty"`
	MaxRAMGB           int       `json:"maxRamGB,omitempty"`
	RAMType            string    `json:"ramType,omitempty"`
	StorageSlots       int       `json:"storageSlots,omitempty"`
	HasODD             bool      `json:"hasODD,omitempty"`
	DisplaySizes       []float64 `json:"displaySizes,omitempty"`
	DisplayResolutions []string  `json:"displayResolutions,omitempty"`
	WWANCapable        bool      `json:"wwanCapable"`
	WWANSlotType       string    `json:"wwanSlotType,omitempty"` // e.g. "M.2 2242"
	Ports              []string  `json:"ports,omitempty"`
	WeightKg           float64   `json:"weightKg,omitempty"`
	DimensionsMM       string    `json:"dimensionsMM,omitempty"`
	BrightnessNit      int       `json:"brightnessNit,omitempty"`
	MetadataVersion    string    `json:"metadataVersion,omitempty"`
	PSREFSource        string    `json:"psrefSource,omitempty"` // URL or "manual"
	LastUpdated        string    `json:"lastUpdated,omitempty"` // RFC3339

	// Legacy fields from config.json preserved for compatibility.
	Manufacturer         string        `json:"manufacturer,omitempty"`
	ModelGenericName     string        `json:"modelGenericName,omitempty"`
	YearOfRelease        int           `json:"yearOfRelease,omitempty"`
	ScreenBrightnessNits string        `json:"screenBrightnessNits,omitempty"`
	SimSlotPotential     bool          `json:"simSlotPotential,omitempty"`
	TouchscreenPotential bool          `json:"touchscreenPotential,omitempty"`
	LegacyPorts          []LegacyPort  `json:"legacyPorts,omitempty"`
	Dimensions           *CatalogDims  `json:"dimensions,omitempty"`
	Weight               *CatalogWeight `json:"weight,omitempty"`
	WWANCapableChassisKnown bool        `json:"wwanCapableChassisKnown,omitempty"`
}

// LegacyPort preserves the config.json port format.
type LegacyPort struct {
	Enabled bool   `json:"enabled"`
	Name    string `json:"name"`
	Count   int    `json:"count,omitempty"`
	Notes   string `json:"notes,omitempty"`
}

// CatalogDims holds physical dimensions from the catalog.
type CatalogDims struct {
	WidthCm  float64 `json:"widthCm,omitempty"`
	DepthCm  float64 `json:"depthCm,omitempty"`
	HeightCm float64 `json:"heightCm,omitempty"`
	WidthIn  float64 `json:"widthIn,omitempty"`
	DepthIn  float64 `json:"depthIn,omitempty"`
	HeightIn float64 `json:"heightIn,omitempty"`
}

// CatalogWeight holds weight data from the catalog.
type CatalogWeight struct {
	Kg    float64 `json:"kg,omitempty"`
	Lbs   float64 `json:"lbs,omitempty"`
	Notes string  `json:"notes,omitempty"`
}

// Catalog is the full in-memory metadata database.
type Catalog struct {
	SchemaVersion int                       `json:"schemaVersion"`
	GeneratedAt   string                    `json:"generatedAt,omitempty"`
	// Models keyed by full SKU (e.g. "20L9001MUS").
	// Also supports config.json format (direct SKU → ModelMetadata map).
	Models       map[string]ModelMetadata  `json:"models,omitempty"`
	MachineTypes map[string][]string       `json:"machineTypes,omitempty"` // "20L9" → ["20L9001MUS", ...]
}

// LoadFromFile loads and parses a catalog JSON file.
// Supports both the new Catalog format and the legacy config.json format
// (direct map of SKU → model fields without a wrapper).
func LoadFromFile(data []byte) (*Catalog, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("catalog data is empty")
	}

	// Try to unmarshal as new Catalog format first.
	var catalog Catalog
	if err := json.Unmarshal(data, &catalog); err != nil {
		return nil, fmt.Errorf("unmarshal catalog: %w", err)
	}

	// If Models is nil, try to interpret as legacy config.json (flat SKU map).
	if catalog.Models == nil {
		catalog.Models = make(map[string]ModelMetadata)

		// Legacy format: top-level keys are SKUs, values are model objects.
		var rawMap map[string]json.RawMessage
		if err := json.Unmarshal(data, &rawMap); err != nil {
			return nil, fmt.Errorf("unmarshal legacy catalog: %w", err)
		}

		for key, val := range rawMap {
			// Skip meta-keys that aren't model entries.
			if key == "schemaVersion" || key == "generatedAt" || key == "models" || key == "machineTypes" || key == "MODEL_ID_HERE" {
				continue
			}
			var m ModelMetadata
			if err := json.Unmarshal(val, &m); err != nil {
				// Skip unparseable entries gracefully.
				continue
			}
			// Populate SKU and MachineType from the key.
			if m.SKU == "" {
				m.SKU = key
			}
			if m.MachineType == "" && len(key) >= 4 {
				m.MachineType = key[:4]
			}
			// Map legacy fields to new fields.
			if !m.WWANCapable && m.WWANCapableChassisKnown {
				m.WWANCapable = m.WWANCapableChassisKnown
			}
			if m.ReleasedYear == 0 && m.YearOfRelease > 0 {
				m.ReleasedYear = m.YearOfRelease
			}
			catalog.Models[key] = m
		}

		// Set schema version if not present.
		if catalog.SchemaVersion == 0 {
			catalog.SchemaVersion = 1
		}
	}

	// Build MachineTypes index.
	if catalog.MachineTypes == nil {
		catalog.MachineTypes = make(map[string][]string)
	}
	for sku, m := range catalog.Models {
		mt := m.MachineType
		if mt == "" && len(sku) >= 4 {
			mt = sku[:4]
		}
		if mt != "" {
			catalog.MachineTypes[mt] = appendUnique(catalog.MachineTypes[mt], sku)
		}
	}

	return &catalog, nil
}

// appendUnique appends s to slice if not already present.
func appendUnique(slice []string, s string) []string {
	for _, v := range slice {
		if v == s {
			return slice
		}
	}
	return append(slice, s)
}

// LookupBySKU returns the ModelMetadata for an exact SKU match.
func (c *Catalog) LookupBySKU(sku string) (*ModelMetadata, bool) {
	if c == nil || c.Models == nil {
		return nil, false
	}
	m, ok := c.Models[sku]
	if !ok {
		return nil, false
	}
	return &m, true
}

// LookupByMachineType returns all ModelMetadata entries for a 4-char machine type.
func (c *Catalog) LookupByMachineType(machineType string) ([]*ModelMetadata, bool) {
	if c == nil || c.Models == nil {
		return nil, false
	}
	var results []*ModelMetadata
	for sku, m := range c.Models {
		mt := m.MachineType
		if mt == "" && len(sku) >= 4 {
			mt = sku[:4]
		}
		if strings.EqualFold(mt, machineType) {
			copy := m
			results = append(results, &copy)
		}
	}
	if len(results) == 0 {
		return nil, false
	}
	return results, true
}

// Validate returns a list of validation warnings about the catalog.
func (c *Catalog) Validate() []string {
	var warnings []string
	if c == nil {
		return []string{"catalog is nil"}
	}
	if c.SchemaVersion == 0 {
		warnings = append(warnings, "catalog schemaVersion is 0 or missing")
	}
	if len(c.Models) == 0 {
		warnings = append(warnings, "catalog has no model entries")
	}
	for sku, m := range c.Models {
		if m.Manufacturer == "" && m.Family == "" {
			warnings = append(warnings, fmt.Sprintf("model %q has no manufacturer or family", sku))
		}
		if m.ModelGenericName == "" && m.Family == "" {
			warnings = append(warnings, fmt.Sprintf("model %q has no modelGenericName or family", sku))
		}
	}
	return warnings
}
