// Package html implements eBay HTML listing generation from a ListingRoot.
//
// The HTML template is embedded at compile time via go:embed.
// Key design decisions (from architecture.md):
//   - Bug fix 1: subtitle is inserted VERBATIM (no HTML escaping) to preserve &bull; entities
//   - Bug fix 2: "VeryGood" → "Very Good" display label mapping
//   - Bug fix 3: busType enum drives storage label (NVMe SSD / SATA SSD / HDD)
package html

import (
	_ "embed"
	"fmt"
	"os"
	"strings"

	"github.com/repasscloud/inventory/internal/schema"
)

//go:embed templates/listing.html.tmpl
var defaultTemplate string

// GenerateOptions controls HTML generation behaviour.
type GenerateOptions struct {
	// TemplatePath overrides the embedded template with a file path.
	TemplatePath string
}

// Generate produces an eBay HTML listing from a ListingRoot.
// Returns the HTML string.
func Generate(root *schema.ListingRoot, opts GenerateOptions) (string, error) {
	if root == nil {
		return "", fmt.Errorf("root is nil")
	}

	tmpl := defaultTemplate
	if opts.TemplatePath != "" {
		data, err := os.ReadFile(opts.TemplatePath)
		if err != nil {
			return "", fmt.Errorf("load template %q: %w", opts.TemplatePath, err)
		}
		tmpl = string(data)
	}

	// Build token map
	tokens := buildTokens(root)

	// Apply token substitution
	result := applyTokens(tmpl, tokens)

	return result, nil
}

// buildTokens creates a map of template tokens to their replacement values.
func buildTokens(root *schema.ListingRoot) map[string]string {
	tokens := map[string]string{
		"{{TITLE}}":              root.Listing.Title,
		"{{SUBTITLE_RAW}}":       root.Listing.Subtitle, // Raw — do NOT escape
		"{{MANUFACTURER}}":       htmlEscape(root.Machine.Manufacturer),
		"{{MODEL}}":              htmlEscape(root.Machine.Model),
		"{{SKU}}":                htmlEscape(root.Machine.SystemSKUNumber),
		"{{SERIAL}}":             htmlEscape(root.Machine.Serial),
		"{{CPU}}":                htmlEscape(root.Hardware.CPU.Name),
		"{{CPU_CORES}}":          fmt.Sprintf("%d", root.Hardware.CPU.Cores),
		"{{CPU_THREADS}}":        fmt.Sprintf("%d", root.Hardware.CPU.Threads),
		"{{RAM_GB}}":             fmt.Sprintf("%d", root.Hardware.RAM.ReadableGB),
		"{{STORAGE_GB}}":         buildStorageLabel(root.Hardware.Storage),
		"{{OS}}":                 htmlEscape(root.OS.ShortName),
		"{{OS_FULL}}":            htmlEscape(root.OS.Product),
		"{{CONDITION_GRADE}}":    conditionDisplayLabel(root.Condition.Grade), // Bug fix 2
		"{{CONDITION_GRADE_CLASS}}": conditionCSSClass(root.Condition.Grade),
		"{{WWAN_SECTION}}":             buildWWANSection(root),
		"{{SPEC_TABLE}}":               buildSpecTable(root),
		"{{FEATURE_HIGHLIGHTS}}":       buildFeatureHighlights(root),
		"{{FEATURE_HIGHLIGHTS_SECTION}}": buildFeatureHighlightsSection(root),
		"{{BATTERY_SECTION}}":          buildBatterySection(root),
		"{{PORTS_SECTION}}":            buildPortsSection(root),
		"{{CONDITION_SECTION}}":        buildConditionSection(root),
		"{{CONDITION_GUIDE}}":          buildConditionGuide(),
		"{{SELLER_NOTES}}":             buildSellerNotes(),
	}

	// Shipping
	shipping := schema.DefaultShipping()
	if root.Listing.Shipping != nil {
		shipping = *root.Listing.Shipping
	}
	tokens["{{FREE_POST}}"] = htmlEscape(shipping.FreePostLabel)
	tokens["{{EXPRESS_POST}}"] = htmlEscape(shipping.ExpressPostLabel)
	tokens["{{EXPRESS_FEE}}"] = fmt.Sprintf("%.2f", shipping.ExpressPostFeeAUD)
	tokens["{{PICKUP_LOCATION}}"] = htmlEscape(shipping.LocalPickupLocation)

	return tokens
}

// applyTokens replaces all tokens in the template with their values.
// IMPORTANT: {{SUBTITLE_RAW}} is inserted verbatim (not HTML-escaped) to preserve &bull; entities.
func applyTokens(tmpl string, tokens map[string]string) string {
	result := tmpl
	for token, value := range tokens {
		result = strings.ReplaceAll(result, token, value)
	}
	return result
}

// buildStorageLabel generates the storage label using busType (Bug fix 3).
// "NVMe" → "NVMe SSD", "SATA" → "SATA SSD", "HDD" → "HDD", "Unknown" → "SSD"
func buildStorageLabel(storage schema.StorageInfo) string {
	if len(storage.Disks) == 0 {
		return "SSD"
	}
	disk := storage.Disks[0] // Primary disk
	label := busTypeDisplayLabel(disk.BusType)
	return fmt.Sprintf("%dGB %s", disk.SizeGB, label)
}

// busTypeDisplayLabel maps a BusType to its display string.
func busTypeDisplayLabel(bt schema.BusType) string {
	switch bt {
	case schema.BusTypeNVMe:
		return "NVMe SSD"
	case schema.BusTypeSATA:
		return "SATA SSD"
	case schema.BusTypeHDD:
		return "HDD"
	case schema.BusTypeUSB:
		return "USB"
	default:
		return "SSD" // Safer default than "HDD"
	}
}

// conditionDisplayLabel maps a ConditionGrade to its human-readable display string.
// Bug fix 2: "VeryGood" → "Very Good" (with space).
func conditionDisplayLabel(g schema.ConditionGrade) string {
	switch g {
	case schema.ConditionGradeExcellent:
		return "Excellent"
	case schema.ConditionGradeVeryGood:
		return "Very Good" // Bug fix 2: space between "Very" and "Good"
	case schema.ConditionGradeGood:
		return "Good"
	case schema.ConditionGradeFair:
		return "Fair"
	case schema.ConditionGradeForParts:
		return "For Parts / Not Working"
	}
	return string(g)
}

// conditionCSSClass maps a ConditionGrade to its CSS class suffix.
func conditionCSSClass(g schema.ConditionGrade) string {
	switch g {
	case schema.ConditionGradeExcellent:
		return "excellent"
	case schema.ConditionGradeVeryGood:
		return "verygood"
	case schema.ConditionGradeGood:
		return "good"
	case schema.ConditionGradeFair:
		return "fair"
	case schema.ConditionGradeForParts:
		return "forparts"
	}
	return "good"
}

// buildSpecTable generates a complete specification table row by row.
func buildSpecTable(root *schema.ListingRoot) string {
	var rows []string

	addRow := func(label, value string) {
		if value != "" {
			rows = append(rows, fmt.Sprintf(`<tr><td>%s</td><td>%s</td></tr>`,
				htmlEscape(label), value)) // value may contain safe HTML markup
		}
	}

	// Processor
	if root.Hardware.CPU.Name != "" {
		cpuVal := htmlEscape(root.Hardware.CPU.Name)
		if root.Hardware.CPU.Cores > 0 {
			cpuVal += fmt.Sprintf(" (%d cores, %d threads", root.Hardware.CPU.Cores, root.Hardware.CPU.Threads)
			if root.Hardware.CPU.MaxClockMHz > 0 {
				cpuVal += fmt.Sprintf(", %.2f GHz base", float64(root.Hardware.CPU.MaxClockMHz)/1000.0)
			}
			cpuVal += ")"
		}
		addRow("Processor", cpuVal)
	}

	// Memory
	if root.Hardware.RAM.ReadableGB > 0 {
		ramVal := fmt.Sprintf("%d GB", root.Hardware.RAM.ReadableGB)
		if root.Hardware.RAM.ModuleCount > 0 {
			ramVal += fmt.Sprintf(" (%dx modules)", root.Hardware.RAM.ModuleCount)
		}
		if len(root.Hardware.RAM.Modules) > 0 && root.Hardware.RAM.Modules[0].MemoryType != "" {
			ramVal += " " + htmlEscape(root.Hardware.RAM.Modules[0].MemoryType)
		}
		addRow("Memory", ramVal)
	}

	// Storage — format as "512GB NVMe SSD" (no space between size and GB, matches legacy format)
	if len(root.Hardware.Storage.Disks) > 0 {
		disk := root.Hardware.Storage.Disks[0]
		storageVal := fmt.Sprintf("%dGB %s", disk.SizeGB, busTypeDisplayLabel(disk.BusType))
		if disk.Model != "" {
			storageVal += " (" + htmlEscape(disk.Model) + ")"
		}
		addRow("Storage", storageVal)
	}

	// Display
	if root.Hardware.Display.SizeInches > 0 || root.Hardware.Display.MaxResolution != "" {
		displayVal := ""
		if root.Hardware.Display.SizeInches > 0 {
			displayVal = fmt.Sprintf("%.1f&quot;", root.Hardware.Display.SizeInches)
		}
		if root.Hardware.Display.MaxResolution != "" {
			if displayVal != "" {
				displayVal += " "
			}
			displayVal += htmlEscape(root.Hardware.Display.MaxResolution)
		}
		if root.Hardware.Display.RefreshHz > 0 {
			displayVal += fmt.Sprintf(" @ %d Hz", root.Hardware.Display.RefreshHz)
		}
		addRow("Display", displayVal)
	}

	// Graphics
	if len(root.Hardware.GPUs) > 0 {
		var gpuParts []string
		for _, g := range root.Hardware.GPUs {
			gpuStr := htmlEscape(g.Name)
			if g.IsIntegrated {
				gpuStr += " (integrated)"
			} else {
				gpuStr += " (discrete)"
			}
			gpuParts = append(gpuParts, gpuStr)
		}
		addRow("Graphics", strings.Join(gpuParts, " + "))
	}

	// Operating System
	if root.OS.Product != "" {
		osVal := htmlEscape(root.OS.Product)
		if root.OS.DisplayVersion != "" {
			osVal += " (" + htmlEscape(root.OS.DisplayVersion) + ")"
		} else if root.OS.Build > 0 {
			osVal += fmt.Sprintf(" (Build %d)", root.OS.Build)
		}
		addRow("Operating System", osVal)
	}

	// Wireless
	if root.Hardware.WiFi.AdapterName != "" {
		wifiVal := ""
		if root.Hardware.WiFi.Generation != "" {
			wifiVal = htmlEscape(root.Hardware.WiFi.Generation)
		} else {
			wifiVal = htmlEscape(root.Hardware.WiFi.AdapterName)
		}
		if root.Hardware.Bluetooth.Present && root.Hardware.Bluetooth.AdapterName != "" {
			btName := root.Hardware.Bluetooth.AdapterName
			btVer := root.Hardware.Bluetooth.DriverVersion
			btStr := htmlEscape(btName)
			if btVer != "" {
				btStr = "Bluetooth " + htmlEscape(btVer)
			}
			wifiVal += " + " + btStr
		}
		addRow("Wireless", wifiVal)
	}

	// Ethernet
	if root.Hardware.Ethernet.Present && root.Hardware.Ethernet.AdapterName != "" {
		ethVal := htmlEscape(root.Hardware.Ethernet.AdapterName)
		if root.Hardware.Ethernet.SpeedMbps >= 1000 {
			ethVal += " (Gigabit)"
		} else if root.Hardware.Ethernet.SpeedMbps > 0 {
			ethVal += fmt.Sprintf(" (%d Mbps)", root.Hardware.Ethernet.SpeedMbps)
		}
		addRow("Ethernet", ethVal)
	}

	if len(rows) == 0 {
		return ""
	}

	return "<table>\n" + strings.Join(rows, "\n") + "\n</table>"
}

// buildFeatureHighlights generates a visual checklist of confirmed hardware features.
// Only detected/confirmed features are shown — absent features are omitted entirely.
func buildFeatureHighlights(root *schema.ListingRoot) string {
	var items []string

	addItem := func(label string) {
		items = append(items, fmt.Sprintf(`<li>&#10003; %s</li>`, htmlEscape(label)))
	}

	// Fingerprint reader
	if root.Hardware.Features.FingerprintReader {
		addItem("Fingerprint reader")
	}

	// Backlit keyboard (hardware detected — not just metadata)
	if root.Hardware.Features.BacklitKeyboard.Detected {
		addItem("Backlit keyboard")
	}

	// Webcam
	if root.Hardware.Webcam.Present {
		webcamLabel := "Webcam (integrated)"
		if root.Hardware.Webcam.DeviceName != "" {
			webcamLabel = htmlEscape(root.Hardware.Webcam.DeviceName)
		}
		items = append(items, fmt.Sprintf(`<li>&#10003; %s</li>`, webcamLabel))
	} else if root.Hardware.Features.Webcam.Detected {
		webcamLabel := "Webcam (integrated)"
		if root.Hardware.Features.Webcam.Name != "" {
			webcamLabel = htmlEscape(root.Hardware.Features.Webcam.Name)
		}
		items = append(items, fmt.Sprintf(`<li>&#10003; %s</li>`, webcamLabel))
	}

	// Bluetooth
	if root.Hardware.Bluetooth.Present {
		btLabel := "Bluetooth"
		if root.Hardware.Bluetooth.DriverVersion != "" {
			btLabel = "Bluetooth " + root.Hardware.Bluetooth.DriverVersion
		}
		addItem(btLabel)
	}

	// Touchscreen — only say touchscreen if touchscreenDetected = true
	if root.Hardware.Display.TouchscreenDetected || root.Hardware.Features.Touchscreen.Detected {
		addItem("Touchscreen")
	}

	// NFC
	if root.Hardware.Features.NFCReader {
		addItem("NFC reader")
	}

	// Smart card reader
	if root.Hardware.Features.SmartCardReader {
		addItem("Smart card reader")
	}

	// WWAN modem — only confirmed or likely
	if root.WWAN.ModemDetected && (root.WWAN.Confidence == schema.WWANConfirmed || root.WWAN.Confidence == schema.WWANLikely) {
		wwanLabel := "WWAN / LTE modem"
		if len(root.WWAN.Devices) > 0 && root.WWAN.Devices[0].Name != "" {
			wwanLabel = htmlEscape(root.WWAN.Devices[0].Name)
		}
		addItem(wwanLabel)
	}

	if len(items) == 0 {
		return ""
	}

	return `<ul class="feature-list">` + "\n" + strings.Join(items, "\n") + "\n</ul>"
}

// buildFeatureHighlightsSection wraps feature highlights in a section div.
// Returns empty string if no features are detected.
func buildFeatureHighlightsSection(root *schema.ListingRoot) string {
	highlights := buildFeatureHighlights(root)
	if highlights == "" {
		return ""
	}
	return `<div class="spec-section">
<h2>Feature Highlights</h2>
` + highlights + `
</div>`
}

// formatMWh formats an mWh integer with a thousands separator (e.g. 49120 → "49,120").
// Handles values up to 999,999 mWh, covering all practical laptop battery capacities.
func formatMWh(mWh int) string {
	s := fmt.Sprintf("%d", mWh)
	if len(s) > 3 {
		pos := len(s) - 3
		return s[:pos] + "," + s[pos:]
	}
	return s
}

// buildBatterySection generates the battery section HTML.
// Returns empty string for desktops (battery not present).
func buildBatterySection(root *schema.ListingRoot) string {
	b := root.Hardware.Battery
	if !b.Present {
		return ""
	}

	var rows []string
	addRow := func(label, value string) {
		if value != "" {
			rows = append(rows, fmt.Sprintf(`<tr><td>%s</td><td>%s</td></tr>`,
				htmlEscape(label), htmlEscape(value)))
		}
	}

	if b.FullChargeCapacitymWh > 0 {
		addRow("Full charge capacity", fmt.Sprintf("%s mWh", formatMWh(b.FullChargeCapacitymWh)))
	}
	if b.DesignCapacitymWh > 0 {
		addRow("Design capacity", fmt.Sprintf("%s mWh", formatMWh(b.DesignCapacitymWh)))
	}
	if b.HealthPct > 0 {
		addRow("Battery health", fmt.Sprintf("%.1f%% of design capacity", b.HealthPct))
	}
	if b.CycleCount > 0 {
		addRow("Cycle count", fmt.Sprintf("~%d", b.CycleCount))
	}
	if b.Chemistry != "" {
		addRow("Chemistry", b.Chemistry)
	}

	tableHTML := ""
	if len(rows) > 0 {
		tableHTML = "<table>\n" + strings.Join(rows, "\n") + "\n</table>\n"
	}

	// Warnings
	var notes []string
	notes = append(notes, "Battery health is estimated from reported charge capacity. Performance may vary.")
	if b.HealthPct > 0 && b.HealthPct < 50 {
		notes = append(notes, "Battery replacement strongly recommended.")
	} else if b.HealthPct > 0 && b.HealthPct < 75 {
		notes = append(notes, "Battery replacement may improve runtime.")
	}

	notesHTML := ""
	for _, n := range notes {
		notesHTML += fmt.Sprintf(`<p class="note">%s</p>`+"\n", htmlEscape(n))
	}

	return fmt.Sprintf(`<div class="spec-section">
<h2>Battery</h2>
%s%s</div>`, tableHTML, notesHTML)
}

// buildPortsSection generates the ports and connectivity section HTML.
// Returns empty string when no enabled ports are available from catalog metadata.
func buildPortsSection(root *schema.ListingRoot) string {
	ports := root.Metadata.Ports
	if len(ports) == 0 {
		return ""
	}

	var rows []string
	for _, p := range ports {
		if !p.Enabled {
			continue
		}
		countStr := ""
		if p.Count >= 1 {
			countStr = fmt.Sprintf("&times;%d", p.Count)
		}
		nameVal := htmlEscape(p.Name)
		if p.Notes != "" {
			nameVal += fmt.Sprintf(` <em>(%s)</em>`, htmlEscape(p.Notes))
		}
		rows = append(rows, fmt.Sprintf(`<tr><td>%s</td><td>%s</td></tr>`, nameVal, countStr))
	}

	if len(rows) == 0 {
		return ""
	}

	return `<div class="spec-section">
<h2>Ports &amp; Connectivity</h2>
<table>
` + strings.Join(rows, "\n") + `
</table>
</div>`
}

// buildConditionSection generates the condition section with grade badge and per-part table.
// All condition parts are always rendered when part data is present.
func buildConditionSection(root *schema.ListingRoot) string {
	c := root.Condition
	grade := conditionDisplayLabel(c.Grade)
	cssClass := conditionCSSClass(c.Grade)

	badge := fmt.Sprintf(`<span class="condition-badge grade-%s">%s</span>`,
		htmlEscape(cssClass), htmlEscape(grade))

	var out strings.Builder
	out.WriteString(fmt.Sprintf(`<div class="spec-section">`+"\n"))
	out.WriteString("<h2>Condition</h2>\n")
	out.WriteString(fmt.Sprintf("<p>Overall condition: %s</p>\n", badge))

	// Per-part table — always rendered when part data is present
	if c.Parts.Lid != "" {
		out.WriteString("<table>\n")
		writePartRow := func(label string, g schema.ConditionGrade) {
			out.WriteString(fmt.Sprintf(`<tr><td>%s</td><td>%s</td></tr>`+"\n",
				htmlEscape(label), htmlEscape(conditionDisplayLabel(g))))
		}
		writePartRow("Lid", c.Parts.Lid)
		writePartRow("Bottom cover", c.Parts.Back)
		writePartRow("Sides / edges", c.Parts.Sides)
		writePartRow("Keyboard", c.Parts.Keyboard)
		writePartRow("Trackpad", c.Parts.Trackpad)
		writePartRow("Screen", c.Parts.Screen)
		out.WriteString("</table>\n")
	}

	if c.Note != "" {
		out.WriteString(fmt.Sprintf(`<p class="note">Operator note: %s</p>`+"\n",
			htmlEscape(c.Note)))
	}

	out.WriteString(`<p class="note">Condition is assessed by a trained operator. Photos form part of the description.</p>`)
	out.WriteString("\n</div>")

	return out.String()
}

// buildConditionGuide returns the static condition guide HTML section.
func buildConditionGuide() string {
	return `<div class="spec-section">
<h2>Condition Guide</h2>
<p>I use these terms consistently across my listings, based on cosmetic condition only (not performance), unless stated otherwise.</p>
<table>
<tr><td><strong>Excellent</strong></td><td>Looks near-new. No obvious marks; at most tiny hairline signs of handling.</td></tr>
<tr><td><strong>Very Good</strong></td><td>Clean overall. If any wear exists, it&#39;s minor and hard to notice at normal viewing distance.</td></tr>
<tr><td><strong>Good</strong></td><td>Visible wear such as light scratches/scuffs, small nicks, or minor shine on touch areas. For example, small paint chips or marks around logos, depending on severity.</td></tr>
<tr><td><strong>Fair</strong></td><td>Obvious cosmetic wear: heavier scratches, multiple chips, dents, or noticeable paint loss. Fully functional but clearly used.</td></tr>
<tr><td><strong>For Parts / Not Working</strong></td><td>Sold as-is for parts or repair. Not fully functional, incomplete, or untested. Cosmetic condition may vary significantly. No returns.</td></tr>
</table>
</div>`
}

// buildSellerNotes returns the static seller notes HTML section.
func buildSellerNotes() string {
	return `<div class="spec-section">
<h2>Notes</h2>
<ul class="included">
<li>Windows is activated with an OEM license. Changes to Windows activation status depend on your Microsoft account/licensing and are not guaranteed.</li>
<li>Photos form part of the description.</li>
</ul>
</div>`
}

// buildWWANSection generates the WWAN HTML section.
// Uses 4-path rendering (A: confirmed, B: capable+absent, C: not detected, D: unknown/legacy).
func buildWWANSection(root *schema.ListingRoot) string {
	w := root.WWAN
	capableKnown := w.CapableChassisKnown != nil && *w.CapableChassisKnown

	// Path A: Modem confirmed (or likely with a device name)
	if w.ModemDetected && (w.Confidence == schema.WWANConfirmed || w.Confidence == schema.WWANLikely) {
		deviceName := "Mobile Broadband Modem"
		if len(w.Devices) > 0 {
			deviceName = w.Devices[0].Name
		}
		confidenceNote := ""
		if w.Confidence == schema.WWANLikely {
			confidenceNote = ` <em>(likely — detection confidence: partial)</em>`
		}
		return fmt.Sprintf(`<div class="spec-section wwan-confirmed">
<h4>Mobile Data (LTE/WWAN)</h4>
<table>
<tr><td>WWAN modem</td><td>%s%s</td></tr>
<tr><td>SIM slot</td><td>%s</td></tr>
</table>
<p class="note">This unit has a WWAN modem installed and is LTE-capable. A compatible Nano-SIM is required for mobile data. Installed modem: %s.</p>
</div>`, htmlEscape(deviceName), confidenceNote, simSlotLabel(w.SimSlotPresent), htmlEscape(deviceName))
	}

	// Path B: Chassis capable, no modem
	if !w.ModemDetected && capableKnown {
		return `<div class="spec-section wwan-capable">
<h4>Mobile Data (WWAN)</h4>
<table>
<tr><td>WWAN modem</td><td>Not installed</td></tr>
<tr><td>Chassis support</td><td>This model series supports WWAN (PSREF confirmed)</td></tr>
</table>
<p class="note">This model supports WWAN/LTE (PSREF confirmed). No WWAN modem is installed in this unit. A WWAN modem, antennas, and SIM tray may be required. WWAN / SIM support is model-dependent.</p>
</div>`
	}

	// Path D: Legacy import — unknown status
	if w.Confidence == schema.WWANUnknown {
		return `<div class="spec-section wwan-unknown">
<h4>Mobile Data</h4>
<table>
<tr><td>WWAN</td><td>Unknown (legacy import — detection not performed)</td></tr>
</table>
<p class="note">WWAN status was not determined during capture. Run 'inventory enrich' on the active unit to detect.</p>
</div>`
	}

	// Path C: Not detected, metadata inconclusive — omit section entirely
	if w.Confidence == schema.WWANAbsent && !capableKnown {
		return ""
	}

	// Default: not detected but something was partially ambiguous
	return `<div class="spec-section wwan-absent">
<h4>Mobile Data</h4>
<table>
<tr><td>WWAN</td><td>Not detected</td></tr>
</table>
<p class="note">No mobile broadband hardware was detected on this unit.</p>
</div>`
}

// simSlotLabel returns a display string for SIM slot presence.
func simSlotLabel(present bool) string {
	if present {
		return "Present"
	}
	return "Not detected"
}

// htmlEscape escapes HTML special characters in user-supplied data.
func htmlEscape(s string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
		"'", "&#39;",
	)
	return replacer.Replace(s)
}
