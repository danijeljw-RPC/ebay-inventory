package html_test

import (
	"strings"
	"testing"

	"github.com/repasscloud/inventory/internal/html"
	"github.com/repasscloud/inventory/internal/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// buildTestRoot creates a minimal valid ListingRoot for HTML generation tests.
func buildTestRoot() *schema.ListingRoot {
	trueVal := true
	return &schema.ListingRoot{
		SchemaVersion: schema.CurrentSchemaVersion,
		Machine: schema.MachineInfo{
			Manufacturer:    "Lenovo",
			Model:           "ThinkPad T580",
			SystemSKUNumber: "20L9001MUS",
			Serial:          "PF26X6RQ",
		},
		Hardware: schema.Hardware{
			CPU: schema.CPUInfo{Name: "Intel Core i7-8550U", Cores: 4, Threads: 8},
			RAM: schema.RAMInfo{ReadableGB: 16},
			Storage: schema.StorageInfo{
				Disks: []schema.DiskInfo{
					{Index: 0, SizeGB: 512, BusType: schema.BusTypeNVMe},
				},
			},
		},
		OS: schema.OSInfo{Product: "Windows 10 Pro", ShortName: "Win10 Pro"},
		WWAN: schema.WWANInfo{
			CapableChassisKnown: &trueVal,
			ModemDetected:       false,
			Confidence:          schema.WWANAbsent,
			Devices:             []schema.WWANDevice{},
		},
		Condition: schema.Condition{
			Grade: schema.ConditionGradeGood,
		},
		Listing: schema.Listing{
			Title:    "Lenovo ThinkPad T580 - Core i7-8550U / 16GB RAM / 512GB NVMe SSD / Win10 Pro",
			Subtitle: "15.6&quot; display &bull; max 1920x1080 &bull; Windows 10 Pro",
		},
	}
}

func TestGenerate_BasicHTML(t *testing.T) {
	root := buildTestRoot()
	out, err := html.Generate(root, html.GenerateOptions{})
	require.NoError(t, err)
	assert.NotEmpty(t, out)
	assert.Contains(t, out, "<!DOCTYPE html>")
	assert.Contains(t, out, "ThinkPad T580")
}

func TestGenerate_NilRoot(t *testing.T) {
	_, err := html.Generate(nil, html.GenerateOptions{})
	assert.Error(t, err)
}

// TestGenerate_SubtitleNotEscaped verifies Bug Fix 1:
// The subtitle field must be inserted verbatim — &bull; must NOT become &amp;bull;
func TestGenerate_SubtitleNotEscaped(t *testing.T) {
	root := buildTestRoot()
	root.Listing.Subtitle = "15.6&quot; display &bull; max 1920x1080"

	out, err := html.Generate(root, html.GenerateOptions{})
	require.NoError(t, err)

	// The subtitle must contain &bull; exactly, NOT &amp;bull;
	assert.Contains(t, out, "&bull;",
		"subtitle &bull; must be preserved verbatim (Bug Fix 1)")
	assert.NotContains(t, out, "&amp;bull;",
		"subtitle must NOT double-escape &bull; to &amp;bull; (Bug Fix 1)")
}

// TestGenerate_VeryGoodGrade verifies Bug Fix 2:
// "VeryGood" in JSON must render as "Very Good" (with space) in HTML.
func TestGenerate_VeryGoodGrade(t *testing.T) {
	root := buildTestRoot()
	root.Condition.Grade = schema.ConditionGradeVeryGood

	out, err := html.Generate(root, html.GenerateOptions{})
	require.NoError(t, err)

	// Must contain "Very Good" (with space)
	assert.Contains(t, out, "Very Good",
		"VeryGood grade must render as 'Very Good' with space (Bug Fix 2)")
	// Must NOT contain "VeryGood" (without space) in user-facing text
	// Note: it may appear in CSS class names which is fine
	lines := strings.Split(out, "\n")
	for _, line := range lines {
		if strings.Contains(line, "VeryGood") && !strings.Contains(line, "grade-") {
			t.Errorf("Found 'VeryGood' without space in non-CSS line (Bug Fix 2): %s", strings.TrimSpace(line))
		}
	}
}

// TestGenerate_NVMeStorageLabel verifies Bug Fix 3:
// NVMe drive must show "NVMe SSD" not "HDD".
func TestGenerate_NVMeStorageLabel(t *testing.T) {
	root := buildTestRoot()
	root.Hardware.Storage.Disks[0].BusType = schema.BusTypeNVMe
	root.Hardware.Storage.Disks[0].SizeGB = 512

	out, err := html.Generate(root, html.GenerateOptions{})
	require.NoError(t, err)

	assert.Contains(t, out, "NVMe SSD",
		"NVMe drive must show 'NVMe SSD' (Bug Fix 3)")
	assert.NotContains(t, out, "512GB HDD",
		"NVMe drive must NOT be labeled as HDD (Bug Fix 3 regression)")
}

// TestGenerate_SATAStorageLabel verifies SATA SSD label.
func TestGenerate_SATAStorageLabel(t *testing.T) {
	root := buildTestRoot()
	root.Hardware.Storage.Disks[0].BusType = schema.BusTypeSATA
	root.Hardware.Storage.Disks[0].SizeGB = 256

	out, err := html.Generate(root, html.GenerateOptions{})
	require.NoError(t, err)

	assert.Contains(t, out, "SATA SSD")
}

// TestGenerate_HDDLabel verifies HDD is labeled correctly.
func TestGenerate_HDDLabel(t *testing.T) {
	root := buildTestRoot()
	root.Hardware.Storage.Disks[0].BusType = schema.BusTypeHDD
	root.Hardware.Storage.Disks[0].SizeGB = 1024

	out, err := html.Generate(root, html.GenerateOptions{})
	require.NoError(t, err)

	assert.Contains(t, out, "1024GB HDD")
}

// TestGenerate_WWANConfirmedSection verifies WWAN Path A rendering.
func TestGenerate_WWANConfirmedSection(t *testing.T) {
	root := buildTestRoot()
	trueVal := true
	root.WWAN = schema.WWANInfo{
		CapableChassisKnown: &trueVal,
		ModemDetected:       true,
		SimSlotPresent:      true,
		Confidence:          schema.WWANConfirmed,
		Devices: []schema.WWANDevice{
			{
				DeviceID:        "USB\\VID_1199&PID_9091",
				Name:            "Sierra Wireless EM7455 LTE-A",
				ConfidenceLevel: schema.WWANConfirmed,
				DetectionMethod: "Win32_PnPEntity",
			},
		},
	}

	out, err := html.Generate(root, html.GenerateOptions{})
	require.NoError(t, err)

	assert.Contains(t, out, "Sierra Wireless EM7455 LTE-A")
	assert.Contains(t, out, "confirmed")
	assert.Contains(t, out, "LTE-capable")
}

// TestGenerate_WWANUnknownSection verifies WWAN Path D (legacy import).
func TestGenerate_WWANUnknownSection(t *testing.T) {
	root := buildTestRoot()
	root.WWAN = schema.WWANInfo{
		ModemDetected: false,
		Confidence:    schema.WWANUnknown,
		Devices:       []schema.WWANDevice{},
	}

	out, err := html.Generate(root, html.GenerateOptions{})
	require.NoError(t, err)

	assert.Contains(t, out, "Unknown")
	assert.Contains(t, out, "legacy import")
}

// TestGenerate_XSSEscape verifies that user data is HTML-escaped.
func TestGenerate_XSSEscape(t *testing.T) {
	root := buildTestRoot()
	root.Machine.Model = "<script>alert('xss')</script>"

	out, err := html.Generate(root, html.GenerateOptions{})
	require.NoError(t, err)

	assert.NotContains(t, out, "<script>", "user data must be HTML-escaped")
	assert.Contains(t, out, "&lt;script&gt;", "script tag must be escaped")
}

// TestGenerate_BatteryCapacityFields verifies that full charge and design capacity
// are included in HTML when present in the data model.
func TestGenerate_BatteryCapacityFields(t *testing.T) {
	root := buildTestRoot()
	root.Hardware.Battery = schema.BatteryInfo{
		Present:               true,
		DesignCapacitymWh:     52500,
		FullChargeCapacitymWh: 49120,
		HealthPct:             93.6,
		CycleCount:            55,
		Chemistry:             "LIon",
	}

	out, err := html.Generate(root, html.GenerateOptions{})
	require.NoError(t, err)

	assert.Contains(t, out, "49,120 mWh", "full charge capacity must appear formatted")
	assert.Contains(t, out, "52,500 mWh", "design capacity must appear formatted")
	assert.Contains(t, out, "93.6%", "health percentage must appear")
	assert.Contains(t, out, "of design capacity", "health label must reference design capacity")
}

// TestGenerate_BatteryHealthCalculation verifies the health percentage display formula.
func TestGenerate_BatteryHealthCalculation(t *testing.T) {
	root := buildTestRoot()
	root.Hardware.Battery = schema.BatteryInfo{
		Present:               true,
		DesignCapacitymWh:     24000,
		FullChargeCapacitymWh: 20400,
		HealthPct:             85.0,
	}

	out, err := html.Generate(root, html.GenerateOptions{})
	require.NoError(t, err)

	assert.Contains(t, out, "85.0%", "health must render with one decimal place")
	assert.Contains(t, out, "20,400 mWh", "full charge capacity must appear")
	assert.Contains(t, out, "24,000 mWh", "design capacity must appear")
}

// TestGenerate_BatteryNullCapacity verifies that missing capacity values do not
// produce a misleading display (no invented mWh values).
func TestGenerate_BatteryNullCapacity(t *testing.T) {
	root := buildTestRoot()
	root.Hardware.Battery = schema.BatteryInfo{
		Present:  true,
		HealthPct: 0,
		CycleCount: 0,
	}

	out, err := html.Generate(root, html.GenerateOptions{})
	require.NoError(t, err)

	assert.NotContains(t, out, "mWh", "no mWh value should appear when capacity is zero")
}

// TestGenerate_PortsFromCatalog verifies that enabled ports from catalog metadata
// are included in the generated HTML.
func TestGenerate_PortsFromCatalog(t *testing.T) {
	root := buildTestRoot()
	root.Metadata.Ports = []schema.PortOption{
		{Enabled: true, Name: "USB-C Thunderbolt 3", Count: 1, Notes: "Supports data transfer and DisplayPort"},
		{Enabled: true, Name: "USB-A 3.2 Gen 1", Count: 2},
		{Enabled: false, Name: "SD Card Reader"},
	}

	out, err := html.Generate(root, html.GenerateOptions{})
	require.NoError(t, err)

	assert.Contains(t, out, "USB-C Thunderbolt 3", "enabled port must appear")
	assert.Contains(t, out, "USB-A 3.2 Gen 1", "enabled port must appear")
	assert.Contains(t, out, "Ports &amp; Connectivity", "ports section heading must appear")
	assert.NotContains(t, out, "SD Card Reader", "disabled port must not appear in ports section")
}

// TestGenerate_NoPortsSection verifies that when no ports are available, the ports
// section is omitted entirely.
func TestGenerate_NoPortsSection(t *testing.T) {
	root := buildTestRoot()
	root.Metadata.Ports = nil

	out, err := html.Generate(root, html.GenerateOptions{})
	require.NoError(t, err)

	assert.NotContains(t, out, "Ports &amp; Connectivity", "ports section must not appear when no ports")
}

// TestGenerate_PortCountRendered verifies port count (×N) is rendered.
func TestGenerate_PortCountRendered(t *testing.T) {
	root := buildTestRoot()
	root.Metadata.Ports = []schema.PortOption{
		{Enabled: true, Name: "USB-A 3.2 Gen 1", Count: 2},
	}

	out, err := html.Generate(root, html.GenerateOptions{})
	require.NoError(t, err)

	assert.Contains(t, out, "&times;2", "port count must render as ×2")
}

// TestGenerate_SellerNotesPresent verifies that automatic seller notes appear in HTML.
func TestGenerate_SellerNotesPresent(t *testing.T) {
	root := buildTestRoot()
	out, err := html.Generate(root, html.GenerateOptions{})
	require.NoError(t, err)

	assert.Contains(t, out, "Windows is activated with an OEM license",
		"OEM license note must appear automatically")
	assert.Contains(t, out, "Photos form part of the description",
		"photos note must appear automatically")
	assert.Contains(t, out, "Microsoft account/licensing",
		"Microsoft account note must appear with correct spelling")
}

// TestGenerate_ShippingExpressTen verifies that Australia Post Express shipping is $10.
func TestGenerate_ShippingExpressTen(t *testing.T) {
	root := buildTestRoot()
	out, err := html.Generate(root, html.GenerateOptions{})
	require.NoError(t, err)

	assert.Contains(t, out, "10.00", "express shipping must be $10.00")
	assert.NotContains(t, out, "23.00", "express shipping must not be $23.00")
}

// TestGenerate_DefaultShippingExpressTen verifies the default shipping constant is $10.
func TestGenerate_DefaultShippingExpressTen(t *testing.T) {
	shipping := schema.DefaultShipping()
	assert.Equal(t, 10.00, shipping.ExpressPostFeeAUD, "default express post fee must be $10.00")
}

// TestGenerate_AllConditionPartsRendered verifies that every condition part appears in
// the condition box even when all parts are rated Excellent (identical to overall grade).
func TestGenerate_AllConditionPartsRendered(t *testing.T) {
	root := buildTestRoot()
	root.Condition = schema.Condition{
		Grade: schema.ConditionGradeExcellent,
		Parts: schema.ConditionParts{
			Lid:      schema.ConditionGradeExcellent,
			Back:     schema.ConditionGradeExcellent,
			Sides:    schema.ConditionGradeExcellent,
			Keyboard: schema.ConditionGradeExcellent,
			Trackpad: schema.ConditionGradeExcellent,
			Screen:   schema.ConditionGradeExcellent,
		},
	}

	out, err := html.Generate(root, html.GenerateOptions{})
	require.NoError(t, err)

	// All six parts must appear even though all are Excellent
	assert.Contains(t, out, "Lid", "Lid must appear in condition box")
	assert.Contains(t, out, "Bottom cover", "Bottom cover must appear in condition box")
	assert.Contains(t, out, "Sides / edges", "Sides must appear in condition box")
	assert.Contains(t, out, "Keyboard", "Keyboard must appear in condition box")
	assert.Contains(t, out, "Trackpad", "Trackpad must appear in condition box")
	assert.Contains(t, out, "Screen", "Screen must appear in condition box")
}

// TestGenerate_ConditionGuidePresent verifies that the condition guide section appears in HTML.
func TestGenerate_ConditionGuidePresent(t *testing.T) {
	root := buildTestRoot()
	out, err := html.Generate(root, html.GenerateOptions{})
	require.NoError(t, err)

	assert.Contains(t, out, "Condition Guide", "condition guide heading must appear")
	assert.Contains(t, out, "Excellent", "Excellent grade must be defined")
	assert.Contains(t, out, "Very Good", "Very Good grade must be defined")
	assert.Contains(t, out, "For Parts / Not Working", "For Parts grade must be defined")
	assert.Contains(t, out, "cosmetic condition only", "condition guide explanation must appear")
}
