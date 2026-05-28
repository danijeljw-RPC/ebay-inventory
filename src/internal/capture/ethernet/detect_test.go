package ethernet_test

import (
	"testing"

	"github.com/repasscloud/inventory/internal/capture/ethernet"
	"github.com/repasscloud/inventory/internal/capture/powershell"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const intelI219JSON = `{
  "Name": "Intel(R) Ethernet Connection (4) I219-LM",
  "Description": "Intel(R) Ethernet Connection (4) I219-LM",
  "AdapterType": "Ethernet 802.3",
  "AdapterTypeId": 0,
  "PNPDeviceID": "PCI\\VEN_8086&DEV_15D7&SUBSYS_225017AA&REV_21\\3&11583659&0&FE",
  "MaxSpeed": 1000000000
}`

// realtek2p5GJSON simulates a 2.5GbE Realtek adapter.
const realtek2p5GJSON = `{
  "Name": "Realtek Gaming 2.5GbE Family Controller",
  "Description": "Realtek Gaming 2.5GbE Family Controller",
  "AdapterType": "Ethernet 802.3",
  "AdapterTypeId": 0,
  "PNPDeviceID": "PCI\\VEN_10EC&DEV_3000&SUBSYS_E00017AA&REV_00\\4&ABCDEF&0&00E2",
  "MaxSpeed": 2500000000
}`

const virtualAdaptersJSON = `[
  {
    "Name": "Hyper-V Virtual Ethernet Adapter",
    "Description": "Hyper-V Virtual Ethernet Adapter",
    "AdapterType": "Ethernet 802.3",
    "AdapterTypeId": 0,
    "PNPDeviceID": "ROOT\\VMBUSVIDEO\\0001",
    "MaxSpeed": 10000000000
  },
  {
    "Name": "VMware Virtual Ethernet Adapter for VMnet1",
    "Description": "VMware Virtual Ethernet Adapter for VMnet1",
    "AdapterType": "Ethernet 802.3",
    "AdapterTypeId": 0,
    "PNPDeviceID": "ROOT\\VMNET\\0001",
    "MaxSpeed": 1000000000
  },
  {
    "Name": "Intel(R) Ethernet Connection (4) I219-LM",
    "Description": "Intel(R) Ethernet Connection (4) I219-LM",
    "AdapterType": "Ethernet 802.3",
    "AdapterTypeId": 0,
    "PNPDeviceID": "PCI\\VEN_8086&DEV_15D7&SUBSYS_225017AA&REV_21\\3&11583659&0&FE",
    "MaxSpeed": 1000000000
  }
]`

const noEthernetJSON = `[]`

func TestDetect_GigabitEthernet(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_NetworkAdapter", intelI219JSON)
	runner.SetDefault("[]")

	info, err := ethernet.Detect(runner)
	require.NoError(t, err)
	require.NotNil(t, info)
	assert.True(t, info.Present)
	assert.Equal(t, "Intel(R) Ethernet Connection (4) I219-LM", info.AdapterName)
	assert.Equal(t, 1000, info.SpeedMbps)
}

func TestDetect_2p5GbEAdapter(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_NetworkAdapter", realtek2p5GJSON)
	runner.SetDefault("[]")

	info, err := ethernet.Detect(runner)
	require.NoError(t, err)
	assert.True(t, info.Present)
	assert.Equal(t, 2500, info.SpeedMbps)
}

func TestDetect_ExcludesVirtualAdapters(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_NetworkAdapter", virtualAdaptersJSON)
	runner.SetDefault("[]")

	info, err := ethernet.Detect(runner)
	require.NoError(t, err)
	assert.True(t, info.Present, "real Intel adapter should be found despite virtual adapters")
	assert.Contains(t, info.AdapterName, "Intel")
	assert.NotContains(t, info.AdapterName, "Hyper-V")
	assert.NotContains(t, info.AdapterName, "VMware")
}

func TestDetect_NoEthernet(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.SetDefault("[]")

	info, err := ethernet.Detect(runner)
	require.NoError(t, err)
	assert.False(t, info.Present)
}

func TestDetect_WMIError_GracefulDegradation(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddError("Win32_NetworkAdapter", assert.AnError)

	info, err := ethernet.Detect(runner)
	require.NoError(t, err, "WMI error should not propagate")
	assert.False(t, info.Present)
}
