// Package enrichment - psref_warning.go formats the PSREF lookup warning message.
package enrichment

import (
	"fmt"
	"strings"

	"github.com/repasscloud/inventory/internal/schema"
)

// PSREFRequiredFields are the fields that must be added when contributing a new model.
var PSREFRequiredFields = []string{
	"wwanCapable (critical)",
	"displaySizes",
	"displayResolutions",
	"ports (for listing generation)",
	"maxRamGB, ramType",
	"screenBrightnessNits",
	"dimensions",
	"weight",
	"releasedYear",
}

// FormatPSREFWarning generates the human-readable PSREF warning message for a ListingRoot
// whose metadata could not be found in the catalog.
// missingFields is an optional list of specific missing fields to highlight.
func FormatPSREFWarning(root *schema.ListingRoot, missingFields []string) string {
	sku := root.Machine.SystemSKUNumber
	if sku == "" {
		sku = "(unknown SKU)"
	}

	model := root.Machine.Model
	if model == "" {
		model = "(unknown model)"
	}

	machineType := root.Machine.MachineType
	if machineType == "" && len(sku) >= 4 {
		machineType = sku[:4]
	}

	serial := root.Machine.Serial
	if serial == "" {
		serial = "(unknown serial)"
	}

	// Build PSREF URL hint from model family.
	psrefURL := buildPSREFURL(model, machineType)

	fields := missingFields
	if len(fields) == 0 {
		fields = PSREFRequiredFields
	}

	var sb strings.Builder
	sb.WriteString("WARNING: No metadata found for SKU \"")
	sb.WriteString(sku)
	sb.WriteString("\"\n\n")
	sb.WriteString("Machine detected as: ")
	sb.WriteString(model)
	if machineType != "" {
		sb.WriteString(fmt.Sprintf(" (type %s)", machineType))
	}
	sb.WriteString("\n\n")
	sb.WriteString("To add metadata, retrieve specifications from Lenovo PSREF:\n")
	sb.WriteString("  ")
	sb.WriteString(psrefURL)
	sb.WriteString("\n\n")
	sb.WriteString("Then add an entry to the metadata catalog and run:\n")
	sb.WriteString("  inventory sync-metadata\n\n")
	sb.WriteString("Fields required:\n")
	for _, f := range fields {
		sb.WriteString(fmt.Sprintf("  - %s\n", f))
	}
	sb.WriteString("\nDetected:\n")
	sb.WriteString(fmt.Sprintf("  Model:        %s\n", model))
	if machineType != "" {
		sb.WriteString(fmt.Sprintf("  Machine type: %s\n", machineType))
	}
	sb.WriteString(fmt.Sprintf("  Serial:       %s\n", serial))

	return sb.String()
}

// buildPSREFURL constructs a best-guess Lenovo PSREF URL from the machine model.
// This is heuristic — the actual URL may differ.
func buildPSREFURL(model, machineType string) string {
	// Strip common ThinkPad prefix patterns.
	family := model
	family = strings.ReplaceAll(family, "Lenovo ", "")
	family = strings.TrimSpace(family)

	// ThinkPad family → PSREF search URL.
	if strings.Contains(family, "ThinkPad") {
		// Normalise: "ThinkPad T580" → "ThinkPad_T580"
		urlFriendly := strings.ReplaceAll(family, " ", "_")
		return fmt.Sprintf("https://psref.lenovo.com/Search/Lenovo/%s", urlFriendly)
	}

	// Fallback: search by machine type.
	if machineType != "" {
		return fmt.Sprintf("https://psref.lenovo.com/Search/Lenovo/?q=%s", machineType)
	}

	return "https://psref.lenovo.com"
}
