package wifi_test

import (
	"testing"

	"github.com/repasscloud/inventory/internal/capture/powershell"
	"github.com/repasscloud/inventory/internal/capture/wifi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const ax201AdapterJSON = `{
  "Name": "Intel(R) Wi-Fi 6 AX201 160MHz",
  "Description": "Intel(R) Wi-Fi 6 AX201 160MHz",
  "AdapterType": "Wireless",
  "AdapterTypeId": 9,
  "MACAddress": "00:11:22:33:44:55",
  "PNPDeviceID": "PCI\\VEN_8086&DEV_02F0&SUBSYS_00848086&REV_29\\4&ABC123&0&00E0"
}`

const ax210AdapterJSON = `{
  "Name": "Intel(R) Wi-Fi 6E AX210 160MHz",
  "Description": "Intel(R) Wi-Fi 6E AX210 160MHz",
  "AdapterType": "Wireless",
  "AdapterTypeId": 9,
  "MACAddress": "AA:BB:CC:DD:EE:FF",
  "PNPDeviceID": "PCI\\VEN_8086&DEV_2725&SUBSYS_00248086&REV_1A\\4&DEF456&0&00E0"
}`

const be200AdapterJSON = `{
  "Name": "Intel(R) Wi-Fi 7 BE200 160MHz",
  "Description": "Intel(R) Wi-Fi 7 BE200 160MHz",
  "AdapterType": "Wireless",
  "AdapterTypeId": 9,
  "MACAddress": "11:22:33:44:55:66",
  "PNPDeviceID": "PCI\\VEN_8086&DEV_7E40&SUBSYS_00408086&REV_20\\4&GHI789&0&00E0"
}`

const ac8265AdapterJSON = `{
  "Name": "Intel(R) Wireless-AC 8265",
  "Description": "Intel(R) Wireless-AC 8265",
  "AdapterType": "Wireless",
  "AdapterTypeId": 9,
  "MACAddress": "AA:11:BB:22:CC:33",
  "PNPDeviceID": "PCI\\VEN_8086&DEV_24FD&SUBSYS_00108086&REV_78\\4&JKL012&0&00E0"
}`

const bluetoothAdapterJSON = `{
  "Name": "Intel(R) Wireless Bluetooth(R)",
  "Description": "Intel(R) Wireless Bluetooth(R)",
  "AdapterType": "Wireless",
  "AdapterTypeId": 9,
  "MACAddress": "AA:BB:CC:11:22:33",
  "PNPDeviceID": "USB\\VID_8087&PID_0026\\5&ABC&0&14"
}`

const mixedAdaptersJSON = `[
  {
    "Name": "Intel(R) Wireless Bluetooth(R)",
    "Description": "Intel(R) Wireless Bluetooth(R)",
    "AdapterType": "Wireless",
    "AdapterTypeId": 9,
    "MACAddress": "AA:BB:CC:11:22:33",
    "PNPDeviceID": "USB\\VID_8087&PID_0026\\5&ABC&0&14"
  },
  {
    "Name": "Intel(R) Wi-Fi 6 AX201 160MHz",
    "Description": "Intel(R) Wi-Fi 6 AX201 160MHz",
    "AdapterType": "Wireless",
    "AdapterTypeId": 9,
    "MACAddress": "00:11:22:33:44:55",
    "PNPDeviceID": "PCI\\VEN_8086&DEV_02F0&SUBSYS_00848086&REV_29\\4&ABC123&0&00E0"
  }
]`

func TestDetect_IntelAX201_WiFi6(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_NetworkAdapter", ax201AdapterJSON)
	runner.SetDefault("[]")

	info, err := wifi.Detect(runner)
	require.NoError(t, err)
	require.NotNil(t, info)
	assert.Equal(t, "Intel(R) Wi-Fi 6 AX201 160MHz", info.AdapterName)
	assert.Equal(t, "Wi-Fi 6", info.Generation)
	assert.Equal(t, "Intel", info.DriverVendor)
}

func TestDetect_IntelAX210_WiFi6E(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_NetworkAdapter", ax210AdapterJSON)
	runner.SetDefault("[]")

	info, err := wifi.Detect(runner)
	require.NoError(t, err)
	assert.Equal(t, "Wi-Fi 6E", info.Generation)
	assert.Equal(t, "Intel", info.DriverVendor)
}

func TestDetect_IntelBE200_WiFi7(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_NetworkAdapter", be200AdapterJSON)
	runner.SetDefault("[]")

	info, err := wifi.Detect(runner)
	require.NoError(t, err)
	assert.Equal(t, "Wi-Fi 7", info.Generation)
}

func TestDetect_VendorExtraction(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_NetworkAdapter", ac8265AdapterJSON)
	runner.SetDefault("[]")

	info, err := wifi.Detect(runner)
	require.NoError(t, err)
	assert.Equal(t, "Intel", info.DriverVendor)
	assert.Equal(t, "Wi-Fi 5", info.Generation)
}

func TestDetect_GenerationInference(t *testing.T) {
	tests := []struct {
		name       string
		adapterJSON string
		expected   string
	}{
		{"AX201 = WiFi6", ax201AdapterJSON, "Wi-Fi 6"},
		{"AX210 = WiFi6E", ax210AdapterJSON, "Wi-Fi 6E"},
		{"BE200 = WiFi7", be200AdapterJSON, "Wi-Fi 7"},
		{"AC 8265 = WiFi5", ac8265AdapterJSON, "Wi-Fi 5"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runner := powershell.NewMockRunner()
			runner.AddResponse("Win32_NetworkAdapter", tt.adapterJSON)
			runner.SetDefault("[]")

			info, err := wifi.Detect(runner)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, info.Generation)
		})
	}
}

func TestDetect_ExcludesBluetooth(t *testing.T) {
	// Bluetooth-only entry should yield no Wi-Fi adapter.
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_NetworkAdapter", bluetoothAdapterJSON)
	runner.SetDefault("[]")

	info, err := wifi.Detect(runner)
	require.NoError(t, err)
	assert.Empty(t, info.AdapterName, "Bluetooth adapter should not be returned as Wi-Fi")
}

func TestDetect_BluetooothInList_ReturnsWiFiOnly(t *testing.T) {
	// List has Bluetooth + Wi-Fi; should return the Wi-Fi one.
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_NetworkAdapter", mixedAdaptersJSON)
	runner.SetDefault("[]")

	info, err := wifi.Detect(runner)
	require.NoError(t, err)
	assert.Equal(t, "Intel(R) Wi-Fi 6 AX201 160MHz", info.AdapterName)
	assert.NotContains(t, info.AdapterName, "Bluetooth")
}

func TestDetect_NoAdapter(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.SetDefault("[]")

	info, err := wifi.Detect(runner)
	require.NoError(t, err)
	assert.Empty(t, info.AdapterName, "no Wi-Fi adapter should return empty name")
}
