package machine_test

import (
	"testing"

	"github.com/repasscloud/inventory/internal/capture/machine"
	"github.com/repasscloud/inventory/internal/capture/powershell"
	"github.com/repasscloud/inventory/internal/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// t580ComputerSystemJSON is a typical Win32_ComputerSystem response for a ThinkPad T580.
const t580ComputerSystemJSON = `{
  "Manufacturer": "LENOVO",
  "Model": "20L9001MUS",
  "SystemSKUNumber": "20L9001MUS",
  "DNSHostName": "DESKTOP-T580",
  "Name": "DESKTOP-T580"
}`

// t580BIOSJSON is a Win32_BIOS response for the T580.
const t580BIOSJSON = `{
  "SerialNumber": "PF26X6RQ",
  "Manufacturer": "LENOVO",
  "Version": "LENOVO - 1",
  "SMBIOSBIOSVersion": "N17ET66W (1.43 )"
}`

// oemPlaceholderCSJSON has OEM placeholder values that should be normalized to empty.
const oemPlaceholderCSJSON = `{
  "Manufacturer": "To Be Filled By O.E.M.",
  "Model": "System Product Name",
  "SystemSKUNumber": "Default string",
  "DNSHostName": "DESKTOP-TEST"
}`

// cspFallbackJSON is a Win32_ComputerSystemProduct that provides IdentifyingNumber.
const cspFallbackJSON = `{
  "IdentifyingNumber": "20NQS05A00",
  "Version": "ThinkPad X390 Yoga",
  "Vendor": "LENOVO",
  "Name": "X390 Yoga"
}`

// baseBoardFallbackJSON provides Product as last-resort SKU.
const baseBoardFallbackJSON = `{
  "Manufacturer": "LENOVO",
  "Product": "20L9",
  "SerialNumber": "PF26X6RQ"
}`

func TestDetect_T580PrimarySource(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_ComputerSystem", t580ComputerSystemJSON)
	runner.AddResponse("Win32_BIOS", t580BIOSJSON)
	runner.SetDefault(`[]`)

	info, err := machine.Detect(runner)
	require.NoError(t, err)
	require.NotNil(t, info)

	assert.Equal(t, "20L9001MUS", info.SystemSKUNumber)
	assert.Equal(t, schema.SKUSourceComputerSystem, info.SKUSource)
	assert.Equal(t, "Lenovo", info.Manufacturer)
	assert.Equal(t, "PF26X6RQ", info.Serial)
	assert.Equal(t, "DESKTOP-T580", info.Hostname)
}

func TestDetect_MachineTypeExtraction(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_ComputerSystem", t580ComputerSystemJSON)
	runner.AddResponse("Win32_BIOS", t580BIOSJSON)
	runner.SetDefault(`[]`)

	info, err := machine.Detect(runner)
	require.NoError(t, err)

	// MachineType = first 4 chars of SystemSKUNumber
	assert.Equal(t, "20L9", info.MachineType)
}

func TestDetect_FamilyDetection(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_ComputerSystem", `{
    "Manufacturer": "LENOVO",
    "Model": "ThinkPad T580",
    "SystemSKUNumber": "20L9001MUS",
    "DNSHostName": "HOST"
  }`)
	runner.AddResponse("Win32_BIOS", t580BIOSJSON)
	runner.SetDefault(`[]`)

	info, err := machine.Detect(runner)
	require.NoError(t, err)

	assert.Equal(t, "ThinkPad", info.Family)
}

func TestDetect_OEMPlaceholderNormalization(t *testing.T) {
	runner := powershell.NewMockRunner()
	// First call: Win32_ComputerSystem with OEM placeholders
	runner.AddResponse("Win32_ComputerSystem", oemPlaceholderCSJSON)
	// Second call: Win32_ComputerSystemProduct with real values
	runner.AddResponse("Win32_ComputerSystemProduct", cspFallbackJSON)
	runner.AddResponse("Win32_BIOS", t580BIOSJSON)
	runner.SetDefault(`[]`)

	info, err := machine.Detect(runner)
	require.NoError(t, err)

	// SKU should have fallen through to ComputerSystemProduct
	assert.NotEmpty(t, info.SystemSKUNumber, "SKU should be populated from fallback")
	assert.Equal(t, schema.SKUSourceComputerSystemProduct, info.SKUSource)
	assert.Equal(t, "20NQS05A00", info.SystemSKUNumber)
}

func TestDetect_BaseBoardFallback(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_ComputerSystem", oemPlaceholderCSJSON)
	runner.AddResponse("Win32_ComputerSystemProduct", `{}`) // empty
	runner.AddResponse("Win32_BaseBoard", baseBoardFallbackJSON)
	runner.AddResponse("Win32_BIOS", t580BIOSJSON)
	runner.SetDefault(`[]`)

	info, err := machine.Detect(runner)
	require.NoError(t, err)

	assert.Equal(t, "20L9", info.SystemSKUNumber)
	assert.Equal(t, schema.SKUSourceBaseBoard, info.SKUSource)
}

func TestDetect_FourCharSKU(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_ComputerSystem", `{
    "Manufacturer": "LENOVO",
    "Model": "ThinkBook 15 G2 ITL",
    "SystemSKUNumber": "20VE",
    "DNSHostName": "HOST"
  }`)
	runner.AddResponse("Win32_BIOS", `{"SerialNumber": "R90XXXXX"}`)
	runner.SetDefault(`[]`)

	info, err := machine.Detect(runner)
	require.NoError(t, err)

	// 4-char SKU — machineType should equal the full SKU
	assert.Equal(t, "20VE", info.SystemSKUNumber)
	assert.Equal(t, "20VE", info.MachineType, "4-char SKU: machineType == systemSKUNumber")
}

func TestDetect_ManufacturerNormalization(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"LENOVO", "Lenovo"},
		{"DELL INC.", "Dell"},
		{"HP", "HP"},
		{"APPLE INC.", "Apple"},
		{"To Be Filled By O.E.M.", ""},
	}

	for _, tt := range tests {
		runner := powershell.NewMockRunner()
		runner.AddResponse("Win32_ComputerSystem", `{
      "Manufacturer": "`+tt.input+`",
      "Model": "TestModel",
      "SystemSKUNumber": "TEST001",
      "DNSHostName": "HOST"
    }`)
		runner.AddResponse("Win32_BIOS", `{"SerialNumber": "SN001"}`)
		runner.SetDefault(`[]`)

		info, err := machine.Detect(runner)
		require.NoError(t, err, "input: %q", tt.input)
		assert.Equal(t, tt.expected, info.Manufacturer, "input: %q", tt.input)
	}
}

func TestDetectOS_Windows10Pro(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_OperatingSystem", `{
    "Caption": "Microsoft Windows 10 Pro",
    "Version": "10.0.19045",
    "BuildNumber": "19045",
    "OSArchitecture": "64-bit"
  }`)

	osInfo, err := machine.DetectOS(runner)
	require.NoError(t, err)
	require.NotNil(t, osInfo)

	assert.Equal(t, "Microsoft Windows 10 Pro", osInfo.Product)
	assert.Equal(t, "Win10 Pro", osInfo.ShortName)
}

func TestDetectOS_Windows11Pro(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_OperatingSystem", `{
    "Caption": "Microsoft Windows 11 Pro",
    "Version": "10.0.22631",
    "BuildNumber": "22631",
    "OSArchitecture": "64-bit"
  }`)

	osInfo, err := machine.DetectOS(runner)
	require.NoError(t, err)
	assert.Equal(t, "Win11 Pro", osInfo.ShortName)
}
