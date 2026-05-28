package bluetooth_test

import (
	"testing"

	"github.com/repasscloud/inventory/internal/capture/bluetooth"
	"github.com/repasscloud/inventory/internal/capture/powershell"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const intelBTJSON = `[
  {
    "Name": "Intel(R) Wireless Bluetooth(R)",
    "Description": "Intel(R) Wireless Bluetooth(R)",
    "DeviceID": "USB\\VID_8087&PID_0026\\5&3781D1F4&0&14",
    "ClassGuid": "{e0cbf06c-cd8b-4647-bb8a-263b43f0f974}",
    "Manufacturer": "Intel Corporation"
  }
]`

const bt52JSON = `[
  {
    "Name": "Intel(R) Wireless Bluetooth(R) 5.2",
    "Description": "Intel(R) Wireless Bluetooth(R) 5.2",
    "DeviceID": "USB\\VID_8087&PID_0033\\5&ABCDEF&0&14",
    "ClassGuid": "{e0cbf06c-cd8b-4647-bb8a-263b43f0f974}",
    "Manufacturer": "Intel Corporation"
  }
]`

const noBTJSON = `[]`

func TestDetect_IntelBluetooth(t *testing.T) {
	runner := powershell.NewMockRunner()
	// The bluetooth package uses RunAndParseJSON with a script containing "Win32_PnPEntity"
	runner.AddResponse("Win32_PnPEntity", intelBTJSON)
	runner.SetDefault("[]")

	info, err := bluetooth.Detect(runner)
	require.NoError(t, err)
	require.NotNil(t, info)
	assert.True(t, info.Present)
	assert.Equal(t, "Intel(R) Wireless Bluetooth(R)", info.AdapterName)
}

func TestDetect_IntelBluetooth5_2_VersionExtracted(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_PnPEntity", bt52JSON)
	runner.SetDefault("[]")

	info, err := bluetooth.Detect(runner)
	require.NoError(t, err)
	assert.True(t, info.Present)
	assert.Equal(t, "5.2", info.DriverVersion, "version 5.2 should be extracted from name")
}

func TestDetect_NoBluetooth(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.SetDefault("[]")

	info, err := bluetooth.Detect(runner)
	require.NoError(t, err)
	assert.False(t, info.Present)
	assert.Empty(t, info.AdapterName)
}
