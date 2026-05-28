package battery_test

import (
	"testing"

	"github.com/repasscloud/inventory/internal/capture/battery"
	"github.com/repasscloud/inventory/internal/capture/powershell"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// win32BatteryHealthy simulates a healthy laptop battery (85% health, 150 cycles).
const win32BatteryHealthy = `{
  "Name": "ThinkPad Battery 0",
  "EstimatedChargeRemaining": 78,
  "BatteryStatus": 1,
  "Chemistry": 6
}`

// win32BatteryDegraded simulates a degraded laptop battery (62% health, 800 cycles).
const win32BatteryDegraded = `{
  "Name": "ThinkPad Battery 0",
  "EstimatedChargeRemaining": 45,
  "BatteryStatus": 2,
  "Chemistry": 6
}`

// batteryStaticHealthy simulates BatteryStaticData for a 24000 mWh design capacity.
const batteryStaticHealthy = `{"DesignedCapacity": 24000, "DeviceName": "01AV467"}`

// batteryFullHealthy simulates BatteryFullChargedCapacity at 85% health.
const batteryFullHealthy = `{"FullChargedCapacity": 20400}`

// batteryFullDegraded simulates BatteryFullChargedCapacity at 62% health.
const batteryFullDegraded = `{"FullChargedCapacity": 14880}`

// batteryFullOverDesign simulates capacity > design (should clamp to 100%).
const batteryFullOverDesign = `{"FullChargedCapacity": 25000}`

// batteryCycleHealthy simulates 150 cycles.
const batteryCycleHealthy = `{"CycleCount": 150}`

// batteryCycleDegraded simulates 800 cycles.
const batteryCycleDegraded = `{"CycleCount": 800}`

// batteryStaticScript identifies the BatteryStaticData query.
const batteryStaticScript = "BatteryStaticData"

// batteryFullScript identifies the BatteryFullChargedCapacity query.
const batteryFullScript = "BatteryFullChargedCapacity"

// batteryCycleScript identifies the BatteryCycleCount query.
const batteryCycleScript = "BatteryCycleCount"

func TestDetect_HealthyBattery(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_Battery", win32BatteryHealthy)
	runner.AddResponse(batteryStaticScript, batteryStaticHealthy)
	runner.AddResponse(batteryFullScript, batteryFullHealthy)
	runner.AddResponse(batteryCycleScript, batteryCycleHealthy)
	runner.SetDefault("{}")

	info, err := battery.Detect(runner)
	require.NoError(t, err)
	require.NotNil(t, info)

	assert.True(t, info.Present)
	assert.Equal(t, 24000, info.DesignCapacitymWh)
	assert.Equal(t, 20400, info.FullChargeCapacitymWh)
	assert.InDelta(t, 85.0, info.HealthPct, 0.1)
	assert.Equal(t, 150, info.CycleCount)
	assert.Equal(t, 78, info.CurrentChargePercent)
	assert.False(t, info.IsCharging)
	assert.Equal(t, "LIon", info.Chemistry)
}

func TestDetect_DegradedBattery(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_Battery", win32BatteryDegraded)
	runner.AddResponse(batteryStaticScript, batteryStaticHealthy)
	runner.AddResponse(batteryFullScript, batteryFullDegraded)
	runner.AddResponse(batteryCycleScript, batteryCycleDegraded)
	runner.SetDefault("{}")

	info, err := battery.Detect(runner)
	require.NoError(t, err)

	assert.True(t, info.Present)
	assert.InDelta(t, 62.0, info.HealthPct, 0.1)
	assert.Equal(t, 800, info.CycleCount)
	assert.True(t, info.IsCharging, "BatteryStatus=2 means charging")
}

func TestDetect_NoBattery_Desktop(t *testing.T) {
	runner := powershell.NewMockRunner()
	// Desktop: Win32_Battery returns empty.
	runner.SetDefault("[]")

	info, err := battery.Detect(runner)
	require.NoError(t, err)
	assert.False(t, info.Present)
	assert.Equal(t, 0, info.DesignCapacitymWh)
	assert.Equal(t, 0, info.CycleCount)
}

func TestDetect_HealthClamped100(t *testing.T) {
	// FullChargeCapacity > DesignCapacity — should clamp to 100%.
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_Battery", win32BatteryHealthy)
	runner.AddResponse(batteryStaticScript, batteryStaticHealthy)
	runner.AddResponse(batteryFullScript, batteryFullOverDesign)
	runner.AddResponse(batteryCycleScript, batteryCycleHealthy)
	runner.SetDefault("{}")

	info, err := battery.Detect(runner)
	require.NoError(t, err)
	assert.True(t, info.Present)
	assert.LessOrEqual(t, info.HealthPct, 100.0,
		"health percent must not exceed 100% even if FullCharge > Design")
	assert.Equal(t, 100.0, info.HealthPct)
}

func TestDetect_RootWMIFails_GracefulDegradation(t *testing.T) {
	// root\WMI queries fail (no admin rights) but Win32_Battery succeeds.
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_Battery", win32BatteryHealthy)
	// root\WMI scripts return empty.
	runner.SetDefault("{}")

	info, err := battery.Detect(runner)
	require.NoError(t, err)
	assert.True(t, info.Present, "battery should be detected even if root\\WMI fails")
	assert.Equal(t, 0, info.DesignCapacitymWh, "design capacity should be 0 if root\\WMI unavailable")
	assert.Equal(t, 0.0, info.HealthPct, "health should be 0 if both capacities unknown")
}
