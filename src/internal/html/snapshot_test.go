package html_test

// Snapshot tests for HTML generation.
//
// Run with -update flag to regenerate all snapshots:
//
//	go test ./internal/html/... -run TestSnapshot -v -update
//
// Snapshots are stored in ../../testdata/snapshots/*.html
// They are committed to source control.

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/repasscloud/inventory/internal/html"
	"github.com/repasscloud/inventory/internal/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var updateSnapshots = flag.Bool("update", false, "regenerate HTML snapshot files")

// snapshotDir returns the path to the snapshots directory.
func snapshotDir(t *testing.T) string {
	t.Helper()
	// internal/html → testdata/snapshots
	dir := filepath.Join("..", "..", "testdata", "snapshots")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("cannot create snapshot dir: %v", err)
	}
	return dir
}

// assertSnapshot generates HTML from root and compares to the stored snapshot.
// If -update is set, it writes the snapshot instead.
func assertSnapshot(t *testing.T, name string, root *schema.ListingRoot) {
	t.Helper()
	out, err := html.Generate(root, html.GenerateOptions{})
	require.NoError(t, err, "Generate must succeed for %s", name)

	snapshotPath := filepath.Join(snapshotDir(t), name)

	if *updateSnapshots {
		err := os.WriteFile(snapshotPath, []byte(out), 0644)
		require.NoError(t, err, "write snapshot %s", snapshotPath)
		t.Logf("snapshot updated: %s", snapshotPath)
		return
	}

	// Read existing snapshot.
	expected, err := os.ReadFile(snapshotPath)
	if os.IsNotExist(err) {
		// First run: write snapshot automatically.
		writeErr := os.WriteFile(snapshotPath, []byte(out), 0644)
		require.NoError(t, writeErr)
		t.Logf("snapshot created (first run): %s", snapshotPath)
		return
	}
	require.NoError(t, err, "read snapshot %s", snapshotPath)

	assert.Equal(t, string(expected), out,
		"HTML output for %s differs from snapshot.\nRun with -update to regenerate.", name)
}

// buildT580WWANConfirmed builds a T580 fixture with confirmed WWAN, VeryGood condition.
func buildT580WWANConfirmed() *schema.ListingRoot {
	trueVal := true
	return &schema.ListingRoot{
		SchemaVersion: schema.CurrentSchemaVersion,
		CapturedAt:    "2026-05-28T09:00:00Z",
		Tool:          schema.ToolInfo{Name: "inventory", Version: "0.1.0", Platform: "windows/amd64"},
		Machine: schema.MachineInfo{
			Manufacturer:    "Lenovo",
			Model:           "ThinkPad T580",
			SystemSKUNumber: "20L9001MUS",
			MachineType:     "20L9",
			Serial:          "SANITIZED-001",
			Family:          "ThinkPad",
			SKUSource:       schema.SKUSourceComputerSystem,
		},
		Hardware: schema.Hardware{
			CPU:  schema.CPUInfo{Name: "Intel Core i7-8550U", Cores: 4, Threads: 8, MaxClockMHz: 1800},
			RAM:  schema.RAMInfo{TotalGiB: 15.89, ReadableGB: 16, ModuleCount: 2, Modules: []schema.RAMModule{{MemoryType: "DDR4"}}},
			GPUs: []schema.GPUInfo{{Name: "Intel UHD Graphics 620", Vendor: "Intel", IsIntegrated: true}},
			Storage: schema.StorageInfo{
				Disks: []schema.DiskInfo{{Index: 0, Model: "Samsung MZNLN512HAJQ", SizeGB: 512, BusType: schema.BusTypeNVMe, IsSystem: true}},
			},
			Display:   schema.DisplayInfo{SizeInches: 15.6, MaxResolution: "1920x1080", RefreshHz: 60},
			WiFi:      schema.WiFiInfo{AdapterName: "Intel Wireless-AC 8265", Generation: "Wi-Fi 5"},
			Bluetooth: schema.BTInfo{Present: true, AdapterName: "Intel Wireless Bluetooth"},
			Ethernet:  schema.EthernetInfo{Present: true, AdapterName: "Intel I219-V", SpeedMbps: 1000},
			Battery:   schema.BatteryInfo{Present: true, HealthPct: 89.0, CycleCount: 142, Chemistry: "LIon", DesignCapacitymWh: 24000, FullChargeCapacitymWh: 21450},
			Webcam:    schema.WebcamInfo{Present: true, DeviceName: "Integrated Camera"},
			Features: schema.FeaturesInfo{
				KeyboardBacklight: true, FingerprintReader: true,
				BacklitKeyboard:   schema.FeatureState{Detected: true, Name: "Lenovo Keyboard Backlight"},
				FingerprintDetail: schema.FeatureState{Detected: true, Name: "Synaptics WBDI"},
			},
		},
		OS: schema.OSInfo{Product: "Windows 10 Pro", DisplayVersion: "22H2", Build: 19045, ShortName: "Win10 Pro"},
		WWAN: schema.WWANInfo{
			CapableChassisKnown: &trueVal,
			ModemDetected:       true,
			SimSlotPresent:      true,
			Confidence:          schema.WWANConfirmed,
			Devices: []schema.WWANDevice{
				{DeviceID: "USB\\VID_1199&PID_9091", Name: "Sierra Wireless EM7455", ConfidenceLevel: schema.WWANConfirmed, DetectionMethod: "Win32_PnPEntity"},
			},
		},
		Condition: schema.Condition{
			Grade: schema.ConditionGradeVeryGood,
			Parts: schema.ConditionParts{Lid: schema.ConditionGradeGood, Back: schema.ConditionGradeVeryGood, Sides: schema.ConditionGradeVeryGood, Keyboard: schema.ConditionGradeExcellent, Trackpad: schema.ConditionGradeExcellent, Screen: schema.ConditionGradeExcellent},
			Note:  "Minor scuff on lid near hinge.",
		},
		Listing: schema.Listing{
			Title:    "Lenovo ThinkPad T580 - Core i7-8550U / 16GB DDR4 / 512GB NVMe SSD / Win10 Pro",
			Subtitle: "15.6&quot; 1920x1080 &bull; Intel UHD 620 &bull; WWAN LTE &bull; Windows 10 Pro 22H2",
		},
	}
}

// buildT580NoWWAN builds a T580 fixture without WWAN, Excellent condition.
func buildT580NoWWAN() *schema.ListingRoot {
	trueVal := true
	falseVal := false
	return &schema.ListingRoot{
		SchemaVersion: schema.CurrentSchemaVersion,
		CapturedAt:    "2026-05-28T09:00:00Z",
		Tool:          schema.ToolInfo{Name: "inventory", Version: "0.1.0", Platform: "windows/amd64"},
		Machine: schema.MachineInfo{
			Manufacturer: "Lenovo", Model: "ThinkPad T580", SystemSKUNumber: "20L9001MUS",
			Serial: "SANITIZED-002", SKUSource: schema.SKUSourceComputerSystem,
		},
		Hardware: schema.Hardware{
			CPU:     schema.CPUInfo{Name: "Intel Core i5-8250U", Cores: 4, Threads: 8, MaxClockMHz: 1600},
			RAM:     schema.RAMInfo{TotalGiB: 7.94, ReadableGB: 8, ModuleCount: 1},
			Storage: schema.StorageInfo{Disks: []schema.DiskInfo{{SizeGB: 256, BusType: schema.BusTypeNVMe, IsSystem: true}}},
			Display: schema.DisplayInfo{SizeInches: 15.6, MaxResolution: "1920x1080"},
			Battery: schema.BatteryInfo{Present: true, HealthPct: 97.0, CycleCount: 22},
			Webcam:  schema.WebcamInfo{Present: true, DeviceName: "Integrated Camera"},
			Features: schema.FeaturesInfo{
				FingerprintReader: true,
				FingerprintDetail: schema.FeatureState{Detected: true},
			},
		},
		OS: schema.OSInfo{Product: "Windows 11 Pro", DisplayVersion: "23H2", ShortName: "Win11 Pro"},
		WWAN: schema.WWANInfo{
			CapableChassisKnown: &trueVal,
			AntennasDetected:    &falseVal,
			ModemDetected:       false,
			Confidence:          schema.WWANAbsent,
			Devices:             []schema.WWANDevice{},
		},
		Condition: schema.Condition{
			Grade: schema.ConditionGradeExcellent,
			Parts: schema.ConditionParts{Lid: schema.ConditionGradeExcellent, Back: schema.ConditionGradeExcellent, Sides: schema.ConditionGradeExcellent, Keyboard: schema.ConditionGradeExcellent, Trackpad: schema.ConditionGradeExcellent, Screen: schema.ConditionGradeExcellent},
		},
		Listing: schema.Listing{
			Title:    "Lenovo ThinkPad T580 - Core i5-8250U / 8GB / 256GB NVMe SSD / Win11 Pro",
			Subtitle: "15.6&quot; 1920x1080 &bull; Windows 11 Pro 23H2",
		},
	}
}

// buildT480ChassisCapable builds a T480 with WWAN-capable chassis but no modem, Good condition.
func buildT480ChassisCapable() *schema.ListingRoot {
	trueVal := true
	return &schema.ListingRoot{
		SchemaVersion: schema.CurrentSchemaVersion,
		CapturedAt:    "2026-05-28T09:00:00Z",
		Tool:          schema.ToolInfo{Name: "inventory", Version: "0.1.0", Platform: "windows/amd64"},
		Machine: schema.MachineInfo{
			Manufacturer: "Lenovo", Model: "ThinkPad T480", SystemSKUNumber: "20L50005AU",
			Serial: "SANITIZED-003", SKUSource: schema.SKUSourceComputerSystem,
		},
		Hardware: schema.Hardware{
			CPU:     schema.CPUInfo{Name: "Intel Core i7-8650U", Cores: 4, Threads: 8, MaxClockMHz: 1900},
			RAM:     schema.RAMInfo{ReadableGB: 16, ModuleCount: 2},
			Storage: schema.StorageInfo{Disks: []schema.DiskInfo{{SizeGB: 512, BusType: schema.BusTypeNVMe, IsSystem: true}}},
			Display: schema.DisplayInfo{SizeInches: 14.0, MaxResolution: "1920x1080"},
			Battery: schema.BatteryInfo{Present: true, HealthPct: 74.0, CycleCount: 310},
			Webcam:  schema.WebcamInfo{Present: true, DeviceName: "Integrated Camera"},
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
			Parts: schema.ConditionParts{Lid: schema.ConditionGradeGood, Back: schema.ConditionGradeGood, Sides: schema.ConditionGradeGood, Keyboard: schema.ConditionGradeGood, Trackpad: schema.ConditionGradeVeryGood, Screen: schema.ConditionGradeGood},
		},
		Listing: schema.Listing{
			Title:    "Lenovo ThinkPad T480 - Core i7-8650U / 16GB / 512GB NVMe SSD / Win10 Pro",
			Subtitle: "14&quot; 1920x1080 &bull; Windows 10 Pro",
		},
	}
}

// buildBatteryDegraded builds a fixture with battery health < 50%.
func buildBatteryDegraded() *schema.ListingRoot {
	falseVal := false
	return &schema.ListingRoot{
		SchemaVersion: schema.CurrentSchemaVersion,
		CapturedAt:    "2026-05-28T09:00:00Z",
		Tool:          schema.ToolInfo{Name: "inventory", Version: "0.1.0", Platform: "windows/amd64"},
		Machine: schema.MachineInfo{
			Manufacturer: "Lenovo", Model: "ThinkPad T580", SystemSKUNumber: "20L9003AAU",
			Serial: "SANITIZED-004", SKUSource: schema.SKUSourceComputerSystem,
		},
		Hardware: schema.Hardware{
			CPU:     schema.CPUInfo{Name: "Intel Core i5-8250U", Cores: 4, Threads: 8},
			RAM:     schema.RAMInfo{ReadableGB: 8},
			Storage: schema.StorageInfo{Disks: []schema.DiskInfo{{SizeGB: 256, BusType: schema.BusTypeSATA, IsSystem: true}}},
			Battery: schema.BatteryInfo{Present: true, HealthPct: 48.0, CycleCount: 680},
		},
		OS: schema.OSInfo{Product: "Windows 10 Pro", ShortName: "Win10 Pro"},
		WWAN: schema.WWANInfo{
			CapableChassisKnown: &falseVal,
			ModemDetected:       false,
			Confidence:          schema.WWANAbsent,
			Devices:             []schema.WWANDevice{},
		},
		Condition: schema.Condition{
			Grade: schema.ConditionGradeFair,
			Parts: schema.ConditionParts{Lid: schema.ConditionGradeFair, Back: schema.ConditionGradeGood, Sides: schema.ConditionGradeGood, Keyboard: schema.ConditionGradeGood, Trackpad: schema.ConditionGradeGood, Screen: schema.ConditionGradeGood},
			Note:  "Battery degraded. Keyboard has some key wear.",
		},
		Listing: schema.Listing{
			Title:    "Lenovo ThinkPad T580 - Core i5-8250U / 8GB / 256GB SATA SSD / Win10 Pro",
			Subtitle: "15.6&quot; 1920x1080 &bull; Windows 10 Pro",
		},
	}
}

// ---- Snapshot Tests ----

func TestSnapshot_T580WWANConfirmed(t *testing.T) {
	root := buildT580WWANConfirmed()
	assertSnapshot(t, "t580_wwan_confirmed.html", root)

	// Verify key content
	out, _ := html.Generate(root, html.GenerateOptions{})
	assert.Contains(t, out, "Sierra Wireless EM7455", "WWAN device name")
	assert.Contains(t, out, "LTE-capable", "WWAN confirmed text")
	assert.Contains(t, out, "Very Good", "VeryGood renders with space")
	assert.Contains(t, out, "NVMe SSD", "storage type")
}

func TestSnapshot_T580NoWWAN(t *testing.T) {
	root := buildT580NoWWAN()
	assertSnapshot(t, "t580_no_wwan.html", root)

	out, _ := html.Generate(root, html.GenerateOptions{})
	assert.Contains(t, out, "Excellent", "Excellent condition")
	assert.Contains(t, out, "Not installed", "WWAN not installed")
	assert.Contains(t, out, "PSREF confirmed", "WWAN chassis confirmed")
}

func TestSnapshot_T480ChassisCapable(t *testing.T) {
	root := buildT480ChassisCapable()
	assertSnapshot(t, "t480_chassis_capable.html", root)

	out, _ := html.Generate(root, html.GenerateOptions{})
	assert.Contains(t, out, "NVMe SSD")
	assert.Contains(t, out, "PSREF confirmed")
}

func TestSnapshot_GradeExcellent(t *testing.T) {
	root := buildT580NoWWAN() // already Excellent
	root.Condition.Grade = schema.ConditionGradeExcellent
	assertSnapshot(t, "grade_excellent.html", root)

	out, _ := html.Generate(root, html.GenerateOptions{})
	assert.Contains(t, out, "Excellent")
	assert.Contains(t, out, "grade-excellent")
}

func TestSnapshot_GradeVeryGood(t *testing.T) {
	root := buildT580WWANConfirmed()
	root.Condition.Grade = schema.ConditionGradeVeryGood
	// Normalise all parts to VeryGood so no per-part table
	root.Condition.Parts = schema.ConditionParts{
		Lid: schema.ConditionGradeVeryGood, Back: schema.ConditionGradeVeryGood,
		Sides: schema.ConditionGradeVeryGood, Keyboard: schema.ConditionGradeVeryGood,
		Trackpad: schema.ConditionGradeVeryGood, Screen: schema.ConditionGradeVeryGood,
	}
	assertSnapshot(t, "grade_verygood.html", root)

	out, _ := html.Generate(root, html.GenerateOptions{})
	// Bug Fix 2: VeryGood renders as "Very Good" (with space)
	assert.Contains(t, out, "Very Good", "must render as 'Very Good' with space")
	assert.NotContains(t, out, ">VeryGood<", "must not render VeryGood without space in display text")
}

func TestSnapshot_GradeFair(t *testing.T) {
	root := buildBatteryDegraded()
	root.Condition.Grade = schema.ConditionGradeFair
	assertSnapshot(t, "grade_fair.html", root)

	out, _ := html.Generate(root, html.GenerateOptions{})
	assert.Contains(t, out, "Fair")
	assert.Contains(t, out, "grade-fair")
	// Operator note should appear
	assert.Contains(t, out, "Battery degraded")
}

func TestSnapshot_BatteryDegraded(t *testing.T) {
	root := buildBatteryDegraded()
	assertSnapshot(t, "battery_degraded.html", root)

	out, _ := html.Generate(root, html.GenerateOptions{})
	// Battery health < 50% — should show replacement warning
	assert.Contains(t, out, "Battery replacement strongly recommended")
	assert.Contains(t, out, "48.0%")
}

func TestSnapshot_StorageNVMe(t *testing.T) {
	root := buildT580NoWWAN()
	root.Hardware.Storage.Disks[0].BusType = schema.BusTypeNVMe
	root.Hardware.Storage.Disks[0].SizeGB = 512
	assertSnapshot(t, "storage_nvme.html", root)

	out, _ := html.Generate(root, html.GenerateOptions{})
	assert.Contains(t, out, "NVMe SSD", "Bug Fix 3: NVMe label")
	assert.NotContains(t, out, "512GB HDD", "Bug Fix 3: must not say HDD")
	// Title check — title contains NVMe SSD (set in buildT580NoWWAN)
	assert.Contains(t, out, "NVMe SSD")
}

func TestSnapshot_StorageHDD(t *testing.T) {
	root := buildBatteryDegraded()
	root.Hardware.Storage.Disks[0].BusType = schema.BusTypeHDD
	root.Hardware.Storage.Disks[0].SizeGB = 500
	root.Listing.Title = strings.ReplaceAll(root.Listing.Title, "SATA SSD", "HDD")
	assertSnapshot(t, "storage_hdd.html", root)

	out, _ := html.Generate(root, html.GenerateOptions{})
	assert.Contains(t, out, "HDD", "must say HDD")
	assert.NotContains(t, out, "500GB SSD", "should not say SSD for HDD")
}
