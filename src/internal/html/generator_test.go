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
