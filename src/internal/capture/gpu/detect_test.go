package gpu_test

import (
	"testing"

	"github.com/repasscloud/inventory/internal/capture/gpu"
	"github.com/repasscloud/inventory/internal/capture/powershell"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// intelUHD620JSON is a single integrated Intel GPU adapter.
const intelUHD620JSON = `{
  "AdapterCompatibility": "Intel Corporation",
  "AdapterDACType": "Internal DAC",
  "AdapterRAM": 1073741824,
  "Caption": "Intel(R) UHD Graphics 620",
  "DriverVersion": "31.0.101.4146",
  "Name": "Intel(R) UHD Graphics 620",
  "PNPDeviceID": "PCI\\VEN_8086&DEV_5917&SUBSYS_505817AA&REV_07\\3&11583659&0&10",
  "Status": "OK",
  "VideoModeDescription": "1920 x 1080 x 4294967296 colors"
}`

// nvidiaPlusIntelJSON has NVIDIA T500 (discrete) + Intel UHD 630 (integrated).
const nvidiaPlusIntelJSON = `[
  {
    "AdapterCompatibility": "NVIDIA",
    "AdapterDACType": "Integrated RAMDAC",
    "AdapterRAM": 4294967295,
    "DriverVersion": "31.0.15.3625",
    "Name": "NVIDIA T500",
    "PNPDeviceID": "PCI\\VEN_10DE&DEV_1FB8&SUBSYS_22A217AA&REV_A1\\4&ABC&0&0",
    "Status": "OK",
    "VideoModeDescription": "1920 x 1080 x 4294967296 colors"
  },
  {
    "AdapterCompatibility": "Intel Corporation",
    "AdapterDACType": "Internal DAC",
    "AdapterRAM": 1073741824,
    "DriverVersion": "27.20.100.8681",
    "Name": "Intel(R) UHD Graphics 630",
    "PNPDeviceID": "PCI\\VEN_8086&DEV_3E9B&SUBSYS_22A217AA&REV_02\\3&11583659&0&02",
    "Status": "OK",
    "VideoModeDescription": "1920 x 1080 x 4294967296 colors"
  }
]`

// microsoftBasicAdapterJSON is the adapter that should always be filtered out.
const microsoftBasicAdapterJSON = `{
  "AdapterCompatibility": "Microsoft",
  "AdapterDACType": "",
  "AdapterRAM": 0,
  "DriverVersion": "10.0.19041.1",
  "Name": "Microsoft Basic Display Adapter",
  "PNPDeviceID": "ROOT\\BASICDISPLAY\\0000",
  "Status": "OK",
  "VideoModeDescription": "640 x 480 x 16 colors"
}`

// microsoftBasicPlusIntelJSON has a filtered adapter + a real one.
const microsoftBasicPlusIntelJSON = `[
  {
    "AdapterCompatibility": "Microsoft",
    "AdapterDACType": "",
    "AdapterRAM": 0,
    "DriverVersion": "10.0.19041.1",
    "Name": "Microsoft Basic Display Adapter",
    "PNPDeviceID": "ROOT\\BASICDISPLAY\\0000",
    "Status": "OK",
    "VideoModeDescription": "640 x 480 x 16 colors"
  },
  {
    "AdapterCompatibility": "Intel Corporation",
    "AdapterDACType": "Internal DAC",
    "AdapterRAM": 1073741824,
    "DriverVersion": "31.0.101.4146",
    "Name": "Intel(R) UHD Graphics 620",
    "PNPDeviceID": "PCI\\VEN_8086&DEV_5917&SUBSYS_505817AA&REV_07\\3&11583659&0&10",
    "Status": "OK",
    "VideoModeDescription": "1920 x 1080 x 4294967296 colors"
  }
]`

func TestDetect_IntegratedOnly(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_VideoController", intelUHD620JSON)
	runner.SetDefault("[]")

	gpus, err := gpu.Detect(runner)
	require.NoError(t, err)
	require.Len(t, gpus, 1)

	g := gpus[0]
	assert.Equal(t, "Intel(R) UHD Graphics 620", g.Name)
	assert.Equal(t, "Intel", g.Vendor)
	assert.True(t, g.IsIntegrated)
	assert.Equal(t, "31.0.101.4146", g.DriverVersion)
}

func TestDetect_DiscretePresent(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_VideoController", nvidiaPlusIntelJSON)
	runner.SetDefault("[]")

	gpus, err := gpu.Detect(runner)
	require.NoError(t, err)
	require.Len(t, gpus, 2, "both adapters should be returned")

	// Discrete should come first after sorting.
	assert.Equal(t, "NVIDIA T500", gpus[0].Name)
	assert.False(t, gpus[0].IsIntegrated, "NVIDIA T500 should be discrete")
	assert.Equal(t, "NVIDIA", gpus[0].Vendor)

	assert.Equal(t, "Intel(R) UHD Graphics 630", gpus[1].Name)
	assert.True(t, gpus[1].IsIntegrated, "Intel UHD 630 should be integrated")
}

func TestDetect_FiltersMicrosoftBasicAdapter(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_VideoController", microsoftBasicAdapterJSON)
	runner.SetDefault("[]")

	gpus, err := gpu.Detect(runner)
	require.NoError(t, err)
	assert.Empty(t, gpus, "Microsoft Basic Display Adapter should be filtered out")
}

func TestDetect_FiltersMicrosoftBasicAdapter_ReturnsReal(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_VideoController", microsoftBasicPlusIntelJSON)
	runner.SetDefault("[]")

	gpus, err := gpu.Detect(runner)
	require.NoError(t, err)
	require.Len(t, gpus, 1, "only the real Intel GPU should remain")
	assert.Equal(t, "Intel(R) UHD Graphics 620", gpus[0].Name)
}

func TestDetect_VRAMConversion(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_VideoController", intelUHD620JSON)
	runner.SetDefault("[]")

	gpus, err := gpu.Detect(runner)
	require.NoError(t, err)
	require.Len(t, gpus, 1)

	// 1073741824 bytes = 1 GiB exactly
	assert.InDelta(t, 1.0, gpus[0].VRAMGiB, 0.01, "1 GiB AdapterRAM should convert correctly")
}

func TestDetect_EmptyResult_NoError(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.SetDefault("[]")

	gpus, err := gpu.Detect(runner)
	require.NoError(t, err)
	assert.Empty(t, gpus, "no adapters should return empty slice gracefully")
}

func TestDetect_WMIError_GracefulDegradation(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddError("Win32_VideoController", assert.AnError)

	gpus, err := gpu.Detect(runner)
	require.NoError(t, err, "WMI error should be handled gracefully")
	assert.Empty(t, gpus)
}
