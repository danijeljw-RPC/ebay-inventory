package storage_test

import (
	"testing"

	"github.com/repasscloud/inventory/internal/capture/powershell"
	"github.com/repasscloud/inventory/internal/capture/storage"
	"github.com/repasscloud/inventory/internal/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// nvmeDiskJSON simulates Win32_DiskDrive for a Samsung NVMe SSD.
const nvmeDiskJSON = `{
  "Index": 0,
  "Model": "Samsung MZNLN512HAJQ-000H1",
  "Size": 512105932800,
  "MediaType": "Fixed hard disk media",
  "InterfaceType": "SCSI",
  "PNPDeviceID": "SCSI\\DISK&VEN_NVME&PROD_SAMSUNG_MZNLN512H\\4&2A90C92A&0&000000",
  "SerialNumber": "S3EVNX0K123456"
}`

// sataSSDJSON simulates a SATA SSD (Intel SSD).
const sataSSDJSON = `{
  "Index": 0,
  "Model": "INTEL SSDSC2KW256G8",
  "Size": 256060514304,
  "MediaType": "Fixed hard disk media",
  "InterfaceType": "SCSI",
  "PNPDeviceID": "SCSI\\DISK&VEN_INTEL&PROD_SSDSC2KW256G8\\4&ABC&0&000",
  "SerialNumber": "BTPY83000MQT256D"
}`

// hddJSON simulates a classic Seagate HDD.
const hddJSON = `{
  "Index": 0,
  "Model": "ST1000LM035-1RK172",
  "Size": 1000202273280,
  "MediaType": "Fixed hard disk media",
  "InterfaceType": "SCSI",
  "PNPDeviceID": "IDE\\DiskST1000LM035-1RK172____SDM3____\\5&2B1E50F8&0&0.0.0",
  "SerialNumber": "WCC7K12345678"
}`

// usbDriveJSON simulates a USB thumb drive.
const usbDriveJSON = `{
  "Index": 1,
  "Model": "SanDisk USB 3.2Gen1 USB Device",
  "Size": 32080166912,
  "MediaType": "Removable Media",
  "InterfaceType": "USB",
  "PNPDeviceID": "USBSTOR\\DISK&VEN_SANDISK&PROD_USB_3.2GEN1&REV_1.00\\04018D2DF2BDB2C0&0",
  "SerialNumber": "04018D2D"
}`

// multiDiskJSON simulates two disks (NVMe primary + HDD secondary).
const multiDiskJSON = `[
  {
    "Index": 0,
    "Model": "Samsung MZNLN512HAJQ-000H1",
    "Size": 512105932800,
    "MediaType": "Fixed hard disk media",
    "InterfaceType": "SCSI",
    "PNPDeviceID": "SCSI\\DISK&VEN_NVME&PROD_SAMSUNG_MZNLN512H\\4&2A90&0&000",
    "SerialNumber": "SN001"
  },
  {
    "Index": 1,
    "Model": "ST1000LM035-1RK172",
    "Size": 1000202273280,
    "MediaType": "Fixed hard disk media",
    "InterfaceType": "SCSI",
    "PNPDeviceID": "IDE\\DiskST1000LM035\\5&ABC&0&0",
    "SerialNumber": "SN002"
  }
]`

func TestDetect_NVMeDisk(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_DiskDrive", nvmeDiskJSON)
	runner.SetDefault(`[]`)

	info, err := storage.Detect(runner)
	require.NoError(t, err)
	require.NotNil(t, info)
	require.Len(t, info.Disks, 1)

	disk := info.Disks[0]
	assert.Equal(t, schema.BusTypeNVMe, disk.BusType, "NVMe disk should be detected as NVMe, not HDD")
	assert.Equal(t, "SSD", disk.MediaType)
	assert.Equal(t, 512, disk.SizeGB)
}

func TestDetect_SATASSDDisk(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_DiskDrive", sataSSDJSON)
	runner.SetDefault(`[]`)

	info, err := storage.Detect(runner)
	require.NoError(t, err)
	require.Len(t, info.Disks, 1)

	disk := info.Disks[0]
	assert.Equal(t, schema.BusTypeSATA, disk.BusType, "SATA SSD should be SATA, not HDD")
	assert.Equal(t, "SSD", disk.MediaType)
	assert.Equal(t, 256, disk.SizeGB)
}

func TestDetect_HDDDisk(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_DiskDrive", hddJSON)
	runner.SetDefault(`[]`)

	info, err := storage.Detect(runner)
	require.NoError(t, err)
	require.Len(t, info.Disks, 1)

	disk := info.Disks[0]
	assert.Equal(t, schema.BusTypeHDD, disk.BusType, "Seagate HDD should be HDD")
	assert.Equal(t, "HDD", disk.MediaType)
	assert.Equal(t, 1024, disk.SizeGB)
}

func TestDetect_USBDrive(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_DiskDrive", usbDriveJSON)
	runner.SetDefault(`[]`)

	info, err := storage.Detect(runner)
	require.NoError(t, err)
	require.Len(t, info.Disks, 1)

	disk := info.Disks[0]
	assert.Equal(t, schema.BusTypeUSB, disk.BusType, "USB drive should be USB")
}

func TestDetect_MultiDisk(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_DiskDrive", multiDiskJSON)
	runner.SetDefault(`[]`)

	info, err := storage.Detect(runner)
	require.NoError(t, err)
	require.Len(t, info.Disks, 2)

	assert.Equal(t, schema.BusTypeNVMe, info.Disks[0].BusType)
	assert.Equal(t, schema.BusTypeHDD, info.Disks[1].BusType)

	// Disk 0 should be marked as system disk
	assert.True(t, info.Disks[0].IsSystem)
	assert.False(t, info.Disks[1].IsSystem)
}

func TestNormalizeStorageGB(t *testing.T) {
	tests := []struct {
		gib      float64
		expected int
	}{
		{238.47, 256},
		{476.94, 512},
		{931.51, 1024},
		{1863.02, 2048},
	}
	for _, tt := range tests {
		result := storage.NormalizeStorageGB(tt.gib)
		assert.Equal(t, tt.expected, result, "GiB: %f", tt.gib)
	}
}

// TestDetect_LegacyBugFixed verifies the legacy HDD hardcoding bug is fixed.
// The legacy system always emitted "HDD" regardless of actual type.
// This test explicitly verifies that an NVMe drive is NOT labeled as "HDD".
func TestDetect_LegacyBugFixed_NVMeNotHDD(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_DiskDrive", nvmeDiskJSON)
	runner.SetDefault(`[]`)

	info, err := storage.Detect(runner)
	require.NoError(t, err)
	require.Len(t, info.Disks, 1)

	disk := info.Disks[0]
	assert.NotEqual(t, schema.BusTypeHDD, disk.BusType,
		"REGRESSION: NVMe drive must NOT be labeled HDD (legacy bug)")
	assert.Equal(t, schema.BusTypeNVMe, disk.BusType)
}
