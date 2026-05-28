package display_test

import (
	"testing"

	"github.com/repasscloud/inventory/internal/capture/display"
	"github.com/repasscloud/inventory/internal/capture/powershell"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDetect_ResolutionAndRefresh(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_VideoController", `{
    "CurrentHorizontalResolution": 1920,
    "CurrentVerticalResolution": 1080,
    "CurrentRefreshRate": 60
  }`)
	runner.SetDefault(`[]`)

	info, err := display.Detect(runner)
	require.NoError(t, err)
	require.NotNil(t, info)

	assert.Equal(t, "1920x1080", info.MaxResolution)
	assert.Equal(t, 60, info.RefreshHz)
}

func TestDetect_NoDisplay(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.SetDefault(`[]`)

	info, err := display.Detect(runner)
	require.NoError(t, err)
	require.NotNil(t, info)
	// Should return empty struct, not error
	assert.Empty(t, info.MaxResolution)
}
