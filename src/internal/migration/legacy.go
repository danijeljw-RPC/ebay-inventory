// Package migration implements importing legacy JSON/TXT files to the new schema.
package migration

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/repasscloud/inventory/internal/schema"
)

// LegacyRoot represents the top-level structure of the old eBayListingGenerator JSON format.
// Used for reading legacy files during migration.
type LegacyRoot struct {
	MachineType    string          `json:"MachineType"`
	SerialNumber   string          `json:"SerialNumber"`
	Manufacturer   string          `json:"Manufacturer"`
	Model          string          `json:"Model"`
	CPU            json.RawMessage `json:"CPU"`
	RAM            json.RawMessage `json:"RAM"`
	Storage        json.RawMessage `json:"Storage"`
	OS             json.RawMessage `json:"OS"`
	ConditionGrade string          `json:"ConditionGrade"`
}

// ImportLegacyJSON reads a legacy eBayListingGenerator JSON file and converts it
// to the new ListingRoot format.
//
// The imported result will have:
//   - wwan.wwanConfidence = "unknown"
//   - wwan.wwanNotes = "Imported from legacy format. Run 'inventory enrich' to detect WWAN."
//   - tool.capturedBy = "migrate-legacy"
//   - machine.skuSource = "legacy-txt-parse"
func ImportLegacyJSON(path string) (*schema.ListingRoot, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read legacy file %q: %w", path, err)
	}

	// Try to decode as a map first to inspect the structure
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parse legacy JSON %q: %w", path, err)
	}

	root := &schema.ListingRoot{
		SchemaVersion: schema.CurrentSchemaVersion,
		CapturedAt:    time.Now().UTC().Format(time.RFC3339),
		Tool: schema.ToolInfo{
			Name:       schema.ToolName,
			Version:    schema.ToolVersion,
			Platform:   "windows/amd64",
			CapturedBy: "migrate-legacy",
		},
		Machine: schema.MachineInfo{
			SKUSource: schema.SKUSourceLegacyTXTParse,
		},
		WWAN: schema.WWANInfo{
			Devices:    []schema.WWANDevice{},
			Confidence: schema.WWANUnknown,
			Notes:      "Imported via migrate-legacy from legacy format. WWAN detection was not performed during original capture. Run 'inventory enrich' on an active Windows session to detect WWAN hardware.",
		},
		Condition: schema.Condition{
			Grade: schema.ConditionGradeGood,
			Parts: schema.ConditionParts{
				Lid:      schema.ConditionGradeGood,
				Back:     schema.ConditionGradeGood,
				Sides:    schema.ConditionGradeGood,
				Keyboard: schema.ConditionGradeGood,
				Trackpad: schema.ConditionGradeGood,
				Screen:   schema.ConditionGradeGood,
			},
		},
	}

	// Extract known fields from the raw map
	if v, ok := raw["MachineType"].(string); ok {
		root.Machine.SystemSKUNumber = v
		if len(v) >= 4 {
			root.Machine.MachineType = v[:4]
		}
	}
	if v, ok := raw["SerialNumber"].(string); ok {
		root.Machine.Serial = v
	}
	if v, ok := raw["Manufacturer"].(string); ok {
		root.Machine.Manufacturer = v
	}
	if v, ok := raw["Model"].(string); ok {
		root.Machine.Model = v
	}

	// Extract OS info if available
	if osRaw, ok := raw["OS"].(map[string]interface{}); ok {
		if product, ok := osRaw["Product"].(string); ok {
			root.OS = schema.OSInfo{Product: product}
		}
	}

	// Extract condition grade if available
	if grade, ok := raw["ConditionGrade"].(string); ok {
		root.Condition.Grade = schema.ConditionGrade(grade)
	}

	return root, nil
}
