package wwan_test

import (
	"testing"

	"github.com/repasscloud/inventory/internal/capture/powershell"
	"github.com/repasscloud/inventory/internal/capture/wwan"
	"github.com/repasscloud/inventory/internal/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestDetect_WithRealFixtures_WWANPresent uses real WMI fixture files.
// Tests the full detection pipeline with realistic input data.
func TestDetect_WithRealFixtures_WWANPresent(t *testing.T) {
	pnpJSON := loadFixture(t, "pnpentity_wwan_present.json")
	netAdapterJSON := loadFixture(t, "networkadapter_wwan.json")

	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_PnPEntity", pnpJSON)
	runner.AddResponse("Get-NetAdapter", netAdapterJSON)
	runner.AddResponse("Win32_NetworkAdapter", `[]`)
	runner.SetDefault(`[]`)

	result, err := wwan.Detect(runner)
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.True(t, result.ModemDetected, "Sierra Wireless EM7455 should be detected")
	assert.NotEmpty(t, result.Devices)

	// Verify vendor ID extracted from real DeviceID
	assert.Equal(t, "1199", result.Devices[0].VendorID,
		"vendor ID should be extracted from real DeviceID string")
}

// TestDetect_WithRealFixtures_NoWWAN uses fixture with no WWAN device.
func TestDetect_WithRealFixtures_NoWWAN(t *testing.T) {
	pnpJSON := loadFixture(t, "pnpentity_no_wwan.json")
	netAdapterJSON := loadFixture(t, "networkadapter_no_wwan.json")

	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_PnPEntity", pnpJSON)
	runner.AddResponse("Get-NetAdapter", netAdapterJSON)
	runner.AddResponse("Win32_NetworkAdapter", `[]`)
	runner.SetDefault(`[]`)

	result, err := wwan.Detect(runner)
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.False(t, result.ModemDetected,
		"should not detect WWAN when only WiFi+Ethernet+Bluetooth are present")
	assert.Empty(t, result.Devices, "no WWAN devices should be in list")
	assert.Equal(t, schema.WWANAbsent, result.Confidence)
}

// TestDetect_WithRealFixtures_WWANDisabled uses fixture with device in disabled state.
func TestDetect_WithRealFixtures_WWANDisabled(t *testing.T) {
	pnpJSON := loadFixture(t, "pnpentity_wwan_disabled.json")

	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_PnPEntity", pnpJSON)
	runner.SetDefault(`[]`)

	result, err := wwan.Detect(runner)
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.True(t, result.ModemDetected, "disabled device should still be detected as present")
	assert.Equal(t, schema.WWANPossible, result.Confidence,
		"disabled device (ConfigManagerErrorCode=22) should be 'possible' not 'confirmed'")
}
