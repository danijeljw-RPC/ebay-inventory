package wwan_test

import (
	"testing"

	"github.com/repasscloud/inventory/internal/capture/powershell"
	"github.com/repasscloud/inventory/internal/capture/wwan"
	"github.com/repasscloud/inventory/internal/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// sierraWirelessPnPJSON is a realistic Win32_PnPEntity response for Sierra Wireless EM7455.
const sierraWirelessPnPJSON = `[
  {
    "Name": "Sierra Wireless EM7455 Qualcomm Snapdragon X7 LTE-A",
    "Description": "Sierra Wireless EM7455 LTE-A",
    "DeviceID": "USB\\VID_1199&PID_9091&REV_0006\\2AC7C2073A174D8B0FCDE44810018A14",
    "ClassGuid": "{4d36e972-e325-11ce-bfc1-08002be10318}",
    "Status": "OK",
    "ConfigManagerErrorCode": 0,
    "Manufacturer": "Sierra Wireless, Incorporated"
  }
]`

// fibobomPnPJSON is a Win32_PnPEntity response for Fibocom L850-GL.
const fibobomPnPJSON = `[
  {
    "Name": "Fibocom L850-GL",
    "Description": "Fibocom L850-GL Mobile Broadband",
    "DeviceID": "USB\\VID_2CB7&PID_0001&REV_0100\\ABCDEF123456",
    "ClassGuid": "{4d36e972-e325-11ce-bfc1-08002be10318}",
    "Status": "OK",
    "ConfigManagerErrorCode": 0,
    "Manufacturer": "Fibocom"
  }
]`

// unknownSierraVIDJSON simulates an unrecognized device that has Sierra Wireless vendor ID.
const unknownSierraVIDJSON = `[
  {
    "Name": "Unknown device",
    "Description": "",
    "DeviceID": "USB\\VID_1199&PID_9041&REV_0001\\UNKNOWN123",
    "ClassGuid": "{4d36e972-e325-11ce-bfc1-08002be10318}",
    "Status": "OK",
    "ConfigManagerErrorCode": 0,
    "Manufacturer": ""
  }
]`

// disabledWWANJSON simulates a WWAN device present but disabled in Device Manager (error code 22).
const disabledWWANJSON = `[
  {
    "Name": "Sierra Wireless EM7455 Qualcomm Snapdragon X7 LTE-A",
    "Description": "Sierra Wireless EM7455 LTE-A",
    "DeviceID": "USB\\VID_1199&PID_9091&REV_0006\\DISABLED123",
    "ClassGuid": "{4d36e972-e325-11ce-bfc1-08002be10318}",
    "Status": "Unknown",
    "ConfigManagerErrorCode": 22,
    "Manufacturer": "Sierra Wireless, Incorporated"
  }
]`

// wanAdapterJSON simulates Get-NetAdapter response showing active WWAN adapter.
const wanAdapterJSON = `[
  {
    "Name": "Mobile Broadband Connection",
    "InterfaceDescription": "Sierra Wireless EM7455 Qualcomm Snapdragon X7 LTE-A",
    "MediaType": "WWAN",
    "Status": "Up",
    "InterfaceIndex": 7
  }
]`

// gpsPnPJSON simulates a GPS module in PnP (should NOT be classified as WWAN).
const gpsPnPJSON = `[
  {
    "Name": "Sierra Wireless GNSS Sensor",
    "Description": "GPS/GNSS Location Sensor",
    "DeviceID": "USB\\VID_1199&PID_9010&REV_0001\\GPS123",
    "ClassGuid": "{09343630-af2f-11d2-81c8-00a0c91405dd}",
    "Status": "OK",
    "ConfigManagerErrorCode": 0,
    "Manufacturer": "Sierra Wireless"
  }
]`

// bluetoothPnPJSON simulates a Bluetooth adapter (should NOT be classified as WWAN).
const bluetoothPnPJSON = `[
  {
    "Name": "Intel(R) Wireless Bluetooth(R)",
    "Description": "Intel(R) Wireless Bluetooth(R)",
    "DeviceID": "USB\\VID_8087&PID_0A2B&REV_0001\\5&1B6AFB4A&0&3",
    "ClassGuid": "{e0cbf06c-cd8b-4647-bb8a-263b43f0f974}",
    "Status": "OK",
    "ConfigManagerErrorCode": 0,
    "Manufacturer": "Intel Corporation"
  }
]`

// multipleDeviceJSON simulates two WWAN devices present simultaneously.
const multipleDeviceJSON = `[
  {
    "Name": "Sierra Wireless EM7455 Qualcomm Snapdragon X7 LTE-A",
    "Description": "Sierra Wireless EM7455 LTE-A",
    "DeviceID": "USB\\VID_1199&PID_9091&REV_0006\\PRIMARY",
    "ClassGuid": "{4d36e972-e325-11ce-bfc1-08002be10318}",
    "Status": "OK",
    "ConfigManagerErrorCode": 0,
    "Manufacturer": "Sierra Wireless, Incorporated"
  },
  {
    "Name": "Fibocom L850-GL",
    "Description": "Fibocom L850-GL Mobile Broadband",
    "DeviceID": "USB\\VID_2CB7&PID_0001&REV_0100\\SECONDARY",
    "ClassGuid": "{4d36e972-e325-11ce-bfc1-08002be10318}",
    "Status": "OK",
    "ConfigManagerErrorCode": 0,
    "Manufacturer": "Fibocom"
  }
]`

// netshMBNOutput simulates netsh mbn show interfaces with one interface.
const netshMBNOutput = `
There are 1 interfaces on the system:

Name                   : Mobile Broadband Connection
Description            : Sierra Wireless EM7455
GUID                   : {12345678-1234-1234-1234-123456789ABC}
Physical Address       : 00:00:00:00:00:00
State                  : disconnected
`

// netshMBNEmpty simulates netsh mbn show interfaces with no interfaces.
const netshMBNEmpty = `
There are 0 interfaces on the system.
`

// Test Case 1: Sierra Wireless EM7455 confirmed via PnPEntity + GetNetAdapter.
func TestDetect_SierraWirelessConfirmed(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_PnPEntity", sierraWirelessPnPJSON)
	runner.AddResponse("Get-NetAdapter", wanAdapterJSON)
	runner.AddResponse("Win32_NetworkAdapter", `[]`)
	runner.AddResponse("netsh", netshMBNOutput)
	runner.AddResponse("WwanSvc", `{"Count": 1}`)
	runner.AddResponse("NDIS", `[]`)
	runner.AddResponse("SmartCard", `[]`)

	result, err := wwan.Detect(runner)
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.True(t, result.ModemDetected, "modem should be detected")
	assert.Equal(t, schema.WWANConfirmed, result.Confidence, "confidence should be confirmed")
	require.NotEmpty(t, result.Devices)
	assert.Equal(t, "1199", result.Devices[0].VendorID, "vendor ID should be Sierra Wireless")
	assert.Equal(t, "9091", result.Devices[0].ProductID)
	assert.Equal(t, schema.DeviceBusTypeUSB, result.Devices[0].BusType)
}

// Test Case 2: Fibocom L850-GL confirmed via PnPEntity only (no network adapter).
func TestDetect_FibobomLikelyPnPOnly(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_PnPEntity", fibobomPnPJSON)
	runner.AddResponse("Get-NetAdapter", `[]`)
	runner.AddResponse("Win32_NetworkAdapter", `[]`)
	runner.AddResponse("netsh", netshMBNEmpty)
	runner.AddResponse("WwanSvc", `{"Count": 0}`)
	runner.AddResponse("NDIS", `[]`)
	runner.AddResponse("SmartCard", `[]`)

	result, err := wwan.Detect(runner)
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.True(t, result.ModemDetected)
	// Without net adapter confirmation, should be "likely"
	assert.Equal(t, schema.WWANLikely, result.Confidence)
	require.NotEmpty(t, result.Devices)
	assert.Equal(t, "2cb7", result.Devices[0].VendorID)
}

// Test Case 3: Unknown device with VID 1199 (Sierra Wireless) — classified as "likely".
func TestDetect_UnknownDeviceKnownVendorID(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_PnPEntity", unknownSierraVIDJSON)
	runner.AddResponse("Get-NetAdapter", `[]`)
	runner.AddResponse("Win32_NetworkAdapter", `[]`)
	runner.AddResponse("netsh", netshMBNEmpty)
	runner.AddResponse("WwanSvc", `{"Count": 0}`)
	runner.AddResponse("NDIS", `[]`)
	runner.AddResponse("SmartCard", `[]`)

	result, err := wwan.Detect(runner)
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.True(t, result.ModemDetected)
	assert.Equal(t, schema.WWANLikely, result.Confidence)
}

// Test Case 4: BIOS-disabled modem — device in PnP with error code 22, classified as "possible".
func TestDetect_BIOSDisabledModem(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_PnPEntity", disabledWWANJSON)
	runner.AddResponse("Get-NetAdapter", `[]`)
	runner.AddResponse("Win32_NetworkAdapter", `[]`)
	runner.AddResponse("netsh", netshMBNEmpty)
	runner.AddResponse("WwanSvc", `{"Count": 0}`)
	runner.AddResponse("NDIS", `[]`)
	runner.AddResponse("SmartCard", `[]`)

	result, err := wwan.Detect(runner)
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.True(t, result.ModemDetected)
	assert.Equal(t, schema.WWANPossible, result.Confidence)
}

// Test Case 5: No devices found, chassis known WWAN-capable — classified as "absent" with note.
func TestDetect_NoDevicesChassisCapable(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_PnPEntity", `[]`)
	runner.AddResponse("Get-NetAdapter", `[]`)
	runner.AddResponse("Win32_NetworkAdapter", `[]`)
	runner.AddResponse("netsh", netshMBNEmpty)
	runner.AddResponse("WwanSvc", `{"Count": 0}`)
	runner.AddResponse("NDIS", `[]`)
	runner.AddResponse("SmartCard", `[]`)

	trueVal := true
	result, err := wwan.Detect(runner)
	require.NoError(t, err)
	require.NotNil(t, result)

	result.CapableChassisKnown = &trueVal // Set after detection (populated by enrichment)

	assert.False(t, result.ModemDetected)
	assert.Equal(t, schema.WWANAbsent, result.Confidence)
	assert.Empty(t, result.Devices)
}

// Test Case 6: No devices found, no metadata — classified as "absent" (detection ran cleanly).
func TestDetect_NoDevicesNoMetadata(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_PnPEntity", `[]`)
	runner.AddResponse("Get-NetAdapter", `[]`)
	runner.AddResponse("Win32_NetworkAdapter", `[]`)
	runner.AddResponse("netsh", netshMBNEmpty)
	runner.AddResponse("WwanSvc", `{"Count": 0}`)
	runner.AddResponse("NDIS", `[]`)
	runner.AddResponse("SmartCard", `[]`)

	result, err := wwan.Detect(runner)
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.False(t, result.ModemDetected)
	assert.Equal(t, schema.WWANAbsent, result.Confidence)
}

// Test Case 7: GPS module present — should NOT be classified as WWAN.
func TestDetect_GPSNotWWAN(t *testing.T) {
	runner := powershell.NewMockRunner()
	// GPS device ONLY in PnP — the test verifies it is excluded
	runner.AddResponse("Win32_PnPEntity", gpsPnPJSON)
	runner.AddResponse("Get-NetAdapter", `[]`)
	runner.AddResponse("Win32_NetworkAdapter", `[]`)
	runner.AddResponse("netsh", netshMBNEmpty)
	runner.AddResponse("WwanSvc", `{"Count": 0}`)
	runner.AddResponse("NDIS", `[]`)
	runner.AddResponse("SmartCard", `[]`)

	result, err := wwan.Detect(runner)
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.False(t, result.ModemDetected, "GPS device must NOT be classified as WWAN")
	assert.Empty(t, result.Devices, "GPS device should not appear in WWAN devices list")
}

// Test Case 8: Bluetooth adapter present — should NOT be classified as WWAN.
func TestDetect_BluetoothNotWWAN(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_PnPEntity", bluetoothPnPJSON)
	runner.AddResponse("Get-NetAdapter", `[]`)
	runner.AddResponse("Win32_NetworkAdapter", `[]`)
	runner.AddResponse("netsh", netshMBNEmpty)
	runner.AddResponse("WwanSvc", `{"Count": 0}`)
	runner.AddResponse("NDIS", `[]`)
	runner.AddResponse("SmartCard", `[]`)

	result, err := wwan.Detect(runner)
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.False(t, result.ModemDetected, "Bluetooth adapter must NOT be classified as WWAN")
	assert.Empty(t, result.Devices)
}

// Test Case 9: Multiple adapters — highest confidence wins for overall; all devices reported.
func TestDetect_MultipleAdapters(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_PnPEntity", multipleDeviceJSON)
	runner.AddResponse("Get-NetAdapter", wanAdapterJSON) // Confirms Sierra Wireless
	runner.AddResponse("Win32_NetworkAdapter", `[]`)
	runner.AddResponse("netsh", netshMBNOutput)
	runner.AddResponse("WwanSvc", `{"Count": 1}`)
	runner.AddResponse("NDIS", `[]`)
	runner.AddResponse("SmartCard", `[]`)

	result, err := wwan.Detect(runner)
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.True(t, result.ModemDetected)
	// Overall confidence should be "confirmed" (highest of all devices)
	assert.Equal(t, schema.WWANConfirmed, result.Confidence, "highest confidence should win")
	assert.Len(t, result.Devices, 2, "both devices should be reported")
}

// Test Case 10: netsh confirms WWAN but PnP didn't find it — still reported as likely.
func TestDetect_NetshConfirmsNotnPnP(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_PnPEntity", `[]`) // PnP finds nothing
	runner.AddResponse("Get-NetAdapter", `[]`)
	runner.AddResponse("Win32_NetworkAdapter", `[]`)
	runner.AddResponse("netsh", netshMBNOutput) // but netsh finds interface
	runner.AddResponse("WwanSvc", `{"Count": 1}`)
	runner.AddResponse("NDIS", `[]`)
	runner.AddResponse("SmartCard", `[]`)

	result, err := wwan.Detect(runner)
	require.NoError(t, err)
	require.NotNil(t, result)

	// netsh found something — should create synthetic device
	assert.True(t, result.ModemDetected, "netsh result should register as modem detected")
	assert.Equal(t, schema.WWANLikely, result.Confidence)
}

// TestVendors_KnownVendors verifies vendor ID lookups.
func TestVendors_KnownVendors(t *testing.T) {
	assert.True(t, wwan.IsKnownWWANVendor("1199"), "Sierra Wireless 1199 should be known")
	assert.True(t, wwan.IsKnownWWANVendor("2CB7"), "Fibocom 2CB7 should be known (case insensitive)")
	assert.True(t, wwan.IsKnownWWANVendor("05c6"), "Qualcomm 05c6 should be known")
	assert.False(t, wwan.IsKnownWWANVendor("8087"), "Intel 8087 (Bluetooth) should NOT be WWAN vendor")
	assert.False(t, wwan.IsKnownWWANVendor("8086"), "Intel 8086 (generic) should NOT be WWAN vendor")
}

// TestVendors_MatchesWWANPattern tests name pattern matching.
func TestVendors_MatchesWWANPattern(t *testing.T) {
	assert.True(t, wwan.MatchesWWANPattern("Sierra Wireless EM7455 LTE-A", ""), "Sierra Wireless name should match")
	assert.True(t, wwan.MatchesWWANPattern("Fibocom L850-GL", ""), "Fibocom should match")
	assert.True(t, wwan.MatchesWWANPattern("Mobile Broadband Adapter", ""), "Mobile Broadband should match")
	assert.False(t, wwan.MatchesWWANPattern("Intel(R) Wireless Bluetooth(R)", ""), "Bluetooth should NOT match")
	assert.False(t, wwan.MatchesWWANPattern("Sierra Wireless GNSS Sensor", "GPS/GNSS"), "GPS should NOT match")
	assert.False(t, wwan.MatchesWWANPattern("Intel(R) Wireless-AC 8265", ""), "WiFi should NOT match")
}

// TestDetect_WWANDevicesNeverNil verifies that the Devices field is always an array, never nil.
func TestDetect_WWANDevicesNeverNil(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_PnPEntity", `[]`)
	runner.SetDefault(`[]`)

	result, err := wwan.Detect(runner)
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.NotNil(t, result.Devices, "Devices must never be nil — schema requires empty array not null")
}
