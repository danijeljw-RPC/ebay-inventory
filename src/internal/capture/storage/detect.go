// Package storage implements disk drive detection via WMI.
// Key requirement: correctly determine BusType (NVMe/SATA/HDD/USB/Unknown).
// This FIXES the legacy bug where "HDD" was hardcoded regardless of actual drive type.
package storage

import (
	"fmt"
	"math"
	"strings"

	"github.com/repasscloud/inventory/internal/capture/powershell"
	"github.com/repasscloud/inventory/internal/schema"
)

// sizeGBTable maps GiB ranges to marketed GB values.
// Preserved from eBayListingGenerator business logic.
var sizeGBTable = []struct {
	minGiB float64
	maxGiB float64
	gbVal  int
}{
	{230, 245, 256},
	{450, 490, 512},
	{900, 990, 1024},
	{1800, 1980, 2048},
	{3600, 3960, 4096},
	{7200, 7920, 8192},
	{14400, 15840, 16384},
}

// NormalizeStorageGB converts an exact GiB value to the marketed GB value.
// Returns 0 if not in the table (caller should handle gracefully).
func NormalizeStorageGB(gib float64) int {
	for _, entry := range sizeGBTable {
		if gib >= entry.minGiB && gib <= entry.maxGiB {
			return entry.gbVal
		}
	}
	// Fallback: round to nearest common value
	// Small drives (< 200 GiB): return exact GB
	if gib <= 200 {
		return int(math.Round(gib * 1.073741824)) // GiB to GB
	}
	// Large drives outside table: best-effort round
	gb := gib * 1.073741824
	return roundToCommonGB(gb)
}

// roundToCommonGB rounds to a recognizable marketed GB value.
func roundToCommonGB(gb float64) int {
	common := []int{32, 64, 120, 128, 240, 256, 480, 500, 512, 960, 1000, 1024, 2000, 2048, 4000, 4096}
	best := 0
	bestDist := math.MaxFloat64
	for _, c := range common {
		dist := math.Abs(gb - float64(c))
		if dist < bestDist {
			bestDist = dist
			best = c
		}
	}
	return best
}

// bytesToGiB converts a byte count to GiB (rounded to 2 decimal places).
func bytesToGiB(bytes int64) float64 {
	gib := float64(bytes) / (1024 * 1024 * 1024)
	return math.Round(gib*100) / 100
}

// determineBusType determines the BusType from disk model and PNPDeviceID.
// This is the core fix for the legacy "HDD" hardcoding bug.
func determineBusType(model, pnpDeviceID, interfaceType, mediaType string) schema.BusType {
	modelLower := strings.ToLower(model)
	pnpLower := strings.ToLower(pnpDeviceID)
	ifaceLower := strings.ToLower(interfaceType)
	mediaLower := strings.ToLower(mediaType)

	// NVMe detection (most specific — check first)
	if strings.Contains(pnpLower, "nvme") ||
		strings.Contains(modelLower, "nvme") ||
		strings.Contains(pnpLower, "\\nvme\\") ||
		strings.Contains(pnpLower, "&prod_nvme") ||
		strings.Contains(pnpLower, "ven_nvme") {
		return schema.BusTypeNVMe
	}

	// USB detection
	if strings.HasPrefix(pnpLower, "usbstor\\") ||
		strings.Contains(pnpLower, "usbstor") ||
		ifaceLower == "usb" {
		return schema.BusTypeUSB
	}

	// IDE interface = classic HDD (or very old SATA in IDE compatibility mode)
	if strings.Contains(pnpLower, "ide\\") || ifaceLower == "ide" {
		// Check if it's actually an SSD in IDE mode (unusual but possible)
		if isKnownSSDModel(modelLower) {
			return schema.BusTypeSATA
		}
		return schema.BusTypeHDD
	}

	// SCSI interface: most modern SATA SSDs present as SCSI via AHCI driver.
	// Distinguish SSD vs HDD by model name.
	if ifaceLower == "scsi" || ifaceLower == "ata" {
		if isKnownSSDModel(modelLower) || mediaLower == "ssd" || mediaLower == "solid state drive" {
			return schema.BusTypeSATA
		}
		// SCSI + not recognizably SSD = HDD
		return schema.BusTypeHDD
	}

	// If MediaType explicitly says SSD
	if strings.Contains(mediaLower, "ssd") || strings.Contains(mediaLower, "solid state") {
		return schema.BusTypeSATA
	}

	// If model clearly indicates HDD
	if strings.Contains(modelLower, "hdd") ||
		strings.Contains(modelLower, "hard disk") ||
		isKnownHDDModel(modelLower) {
		return schema.BusTypeHDD
	}

	return schema.BusTypeUnknown
}

// isKnownSSDModel returns true for model strings that are recognizable SSDs.
func isKnownSSDModel(modelLower string) bool {
	ssdPatterns := []string{
		"ssd", "solid state",
		// Samsung SSDs
		"mznln", "mznlf", "mz7", "mz-", "pm", "sm",
		// SK Hynix
		"pc711", "hfs",
		// WD
		"wds", "sn",
		// Kingston
		"sa400", "sa2000",
		// Crucial
		"ct", "mx",
		// Intel
		"ssdpe", "ssdsc",
	}
	for _, p := range ssdPatterns {
		if strings.Contains(modelLower, p) {
			return true
		}
	}
	return false
}

// isKnownHDDModel returns true for model strings that are recognizable HDDs.
func isKnownHDDModel(modelLower string) bool {
	hddPatterns := []string{
		// Seagate
		"st500", "st1000", "st2000", "st750", "barracuda", "momentus",
		// Western Digital
		"wd", "hgst", "toshiba mq", "toshiba mg",
	}
	for _, p := range hddPatterns {
		if strings.Contains(modelLower, p) {
			return true
		}
	}
	return false
}

// Detect captures all disk drives from Win32_DiskDrive.
func Detect(runner powershell.PowerShellRunner) (*schema.StorageInfo, error) {
	rows, err := runner.QueryWMI("Win32_DiskDrive",
		[]string{"Index", "Model", "Size", "MediaType", "InterfaceType", "PNPDeviceID", "SerialNumber"},
		"", "")
	if err != nil {
		return nil, fmt.Errorf("Win32_DiskDrive query: %w", err)
	}

	info := &schema.StorageInfo{
		Disks: []schema.DiskInfo{},
	}

	for _, row := range rows {
		idx := powershell.IntField(row, "Index")
		model := strings.TrimSpace(powershell.StringField(row, "Model"))
		sizeBytes := powershell.Int64Field(row, "Size")
		mediaType := powershell.StringField(row, "MediaType")
		interfaceType := powershell.StringField(row, "InterfaceType")
		pnpDeviceID := powershell.StringField(row, "PNPDeviceID")

		sizeGiB := bytesToGiB(sizeBytes)
		sizeGB := NormalizeStorageGB(sizeGiB)
		busType := determineBusType(model, pnpDeviceID, interfaceType, mediaType)

		// Infer media type from busType if not provided
		normalizedMediaType := normalizeMediaType(mediaType, busType)

		disk := schema.DiskInfo{
			Index:     idx,
			Model:     model,
			SizeGiB:   sizeGiB,
			SizeGB:    sizeGB,
			BusType:   busType,
			MediaType: normalizedMediaType,
			IsSystem:  false, // Will be set below
		}

		info.Disks = append(info.Disks, disk)
	}

	// Mark disk 0 as the system disk (simplistic — proper detection requires C: partition lookup)
	if len(info.Disks) > 0 {
		info.Disks[0].IsSystem = true
	}

	// Query system drive info via Win32_LogicalDisk
	sysDrive, err := detectSystemDrive(runner)
	if err == nil && sysDrive != nil {
		info.SystemDrive = sysDrive
	}

	return info, nil
}

// detectSystemDrive queries Win32_LogicalDisk for the C: drive.
func detectSystemDrive(runner powershell.PowerShellRunner) (*schema.DriveInfo, error) {
	rows, err := runner.QueryWMI("Win32_LogicalDisk",
		[]string{"DeviceID", "FileSystem", "Size", "FreeSpace"},
		"DeviceID='C:'", "")
	if err != nil || len(rows) == 0 {
		return nil, nil
	}

	row := rows[0]
	sizeBytes := powershell.Int64Field(row, "Size")
	freeBytes := powershell.Int64Field(row, "FreeSpace")

	return &schema.DriveInfo{
		Drive:      "C:",
		FileSystem: powershell.StringField(row, "FileSystem"),
		SizeGiB:    bytesToGiB(sizeBytes),
		FreeGiB:    bytesToGiB(freeBytes),
	}, nil
}

// normalizeMediaType returns a normalized media type string based on available info.
func normalizeMediaType(wmiMediaType string, busType schema.BusType) string {
	lower := strings.ToLower(wmiMediaType)
	if strings.Contains(lower, "ssd") || strings.Contains(lower, "solid state") {
		return "SSD"
	}
	if strings.Contains(lower, "fixed hard disk") {
		// Can't tell from WMI alone — use busType
		switch busType {
		case schema.BusTypeNVMe, schema.BusTypeSATA:
			return "SSD"
		case schema.BusTypeHDD:
			return "HDD"
		}
	}
	switch busType {
	case schema.BusTypeNVMe, schema.BusTypeSATA:
		return "SSD"
	case schema.BusTypeHDD:
		return "HDD"
	}
	return ""
}
