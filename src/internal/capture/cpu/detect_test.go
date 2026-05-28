package cpu_test

import (
	"testing"

	"github.com/repasscloud/inventory/internal/capture/cpu"
	"github.com/repasscloud/inventory/internal/capture/powershell"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalizeCPUName(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{
			input:    "Intel(R) Core(TM) i7-8550U CPU @ 1.80GHz",
			expected: "Intel Core i7-8550U",
		},
		{
			input:    "Intel(R) Core(TM) i5-1145G7 @ 2.60GHz",
			expected: "Intel Core i5-1145G7",
		},
		{
			input:    "AMD Ryzen 5 5600U with Radeon Graphics",
			expected: "AMD Ryzen 5 5600U with Radeon Graphics",
		},
		{
			input:    "Intel(R) Xeon(R) CPU E5-2640 @ 2.50GHz",
			expected: "Intel Xeon E5-2640",
		},
	}
	for _, tt := range tests {
		result := cpu.NormalizeCPUName(tt.input)
		assert.Equal(t, tt.expected, result, "input: %q", tt.input)
	}
}

func TestDetect_Intel_i7(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_Processor", `{
    "Name": "Intel(R) Core(TM) i7-8550U CPU @ 1.80GHz",
    "NumberOfCores": 4,
    "NumberOfLogicalProcessors": 8,
    "MaxClockSpeed": 1992,
    "SocketDesignation": "U3E1"
  }`)

	info, err := cpu.Detect(runner)
	require.NoError(t, err)
	require.NotNil(t, info)

	assert.Equal(t, "Intel Core i7-8550U", info.Name)
	assert.Equal(t, 4, info.Cores)
	assert.Equal(t, 8, info.Threads)
	assert.Equal(t, 1992, info.MaxClockMHz)
	assert.Equal(t, "U3E1", info.SocketDesignation)
}

func TestDetect_NoCPU(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.SetDefault(`[]`)

	_, err := cpu.Detect(runner)
	assert.Error(t, err, "should return error when no CPU found")
}
