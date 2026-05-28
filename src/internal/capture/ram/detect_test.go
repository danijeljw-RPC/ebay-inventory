package ram_test

import (
	"testing"

	"github.com/repasscloud/inventory/internal/capture/powershell"
	"github.com/repasscloud/inventory/internal/capture/ram"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const twoModules16GBJSON = `[
  {
    "BankLabel": "BANK 0",
    "Capacity": 8589934592,
    "ConfiguredClockSpeed": 2400,
    "DeviceLocator": "ChannelA-DIMM0",
    "Manufacturer": "Samsung",
    "PartNumber": "M471A1K43CB1-CTD",
    "SMBIOSMemoryType": 26,
    "Speed": 2400
  },
  {
    "BankLabel": "BANK 2",
    "Capacity": 8589934592,
    "ConfiguredClockSpeed": 2400,
    "DeviceLocator": "ChannelB-DIMM0",
    "Manufacturer": "SK Hynix",
    "PartNumber": "HMA81GS6AFR8N-UH",
    "SMBIOSMemoryType": 26,
    "Speed": 2400
  }
]`

func TestDetect_16GB_TwoModules(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_PhysicalMemory", twoModules16GBJSON)

	info, err := ram.Detect(runner)
	require.NoError(t, err)
	require.NotNil(t, info)

	assert.Equal(t, 2, info.ModuleCount)
	assert.Equal(t, 16, info.ReadableGB)
	assert.InDelta(t, 16.0, info.TotalGiB, 0.1)
}

func TestNormalizeRAMGB(t *testing.T) {
	tests := []struct {
		gib      float64
		expected int
	}{
		{7.95, 8},
		{15.89, 16},
		{31.84, 32},
		{3.96, 4},
	}
	for _, tt := range tests {
		result := ram.NormalizeRAMGB(tt.gib)
		assert.Equal(t, tt.expected, result, "GiB: %f", tt.gib)
	}
}
