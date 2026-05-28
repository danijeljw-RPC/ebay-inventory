// Package ram implements RAM detection via Win32_PhysicalMemory.
package ram

import (
	"fmt"
	"math"
	"strings"

	"github.com/repasscloud/inventory/internal/capture/powershell"
	"github.com/repasscloud/inventory/internal/schema"
)

// ramGBTable maps GiB ranges to marketed GB values.
var ramGBTable = []struct {
	minGiB float64
	maxGiB float64
	gbVal  int
}{
	{3.5, 4.5, 4},
	{7.0, 8.5, 8},
	{14.0, 16.5, 16},
	{28.0, 33.0, 32},
	{56.0, 66.0, 64},
	{112.0, 130.0, 128},
}

// NormalizeRAMGB converts exact GiB to marketed GB.
func NormalizeRAMGB(gib float64) int {
	for _, entry := range ramGBTable {
		if gib >= entry.minGiB && gib <= entry.maxGiB {
			return entry.gbVal
		}
	}
	// Fallback: round to nearest power of 2
	gb := gib * 1.073741824
	pow := 1
	for pow < int(gb) {
		pow *= 2
	}
	if math.Abs(float64(pow)-gb) < math.Abs(float64(pow/2)-gb) {
		return pow
	}
	return pow / 2
}

// bytesToGiB converts bytes to GiB.
func bytesToGiB(bytes int64) float64 {
	return math.Round(float64(bytes)/1073741824*100) / 100
}

// memoryTypeCode maps SMBIOSMemoryType codes to strings.
func memoryTypeCode(code int) string {
	switch code {
	case 24:
		return "DDR3"
	case 26:
		return "DDR4"
	case 34:
		return "DDR5"
	case 18:
		return "DDR2"
	case 20:
		return "DDR"
	case 0, 2:
		return "" // Unknown/Other
	}
	return ""
}

// Detect queries Win32_PhysicalMemory and returns RAM information.
func Detect(runner powershell.PowerShellRunner) (*schema.RAMInfo, error) {
	rows, err := runner.QueryWMI("Win32_PhysicalMemory",
		[]string{"BankLabel", "Capacity", "ConfiguredClockSpeed", "DeviceLocator",
			"Manufacturer", "PartNumber", "SerialNumber", "Speed", "SMBIOSMemoryType"},
		"", "")
	if err != nil {
		return nil, fmt.Errorf("Win32_PhysicalMemory query: %w", err)
	}

	info := &schema.RAMInfo{
		Modules: []schema.RAMModule{},
	}

	var totalBytes int64
	for i, row := range rows {
		capBytes := powershell.Int64Field(row, "Capacity")
		totalBytes += capBytes

		memType := memoryTypeCode(powershell.IntField(row, "SMBIOSMemoryType"))
		pn := strings.TrimSpace(powershell.StringField(row, "PartNumber"))

		mod := schema.RAMModule{
			Slot:               i,
			CapacityGiB:        bytesToGiB(capBytes),
			Manufacturer:       powershell.StringField(row, "Manufacturer"),
			PartNumber:         pn,
			SpeedMHz:           powershell.IntField(row, "Speed"),
			ConfiguredSpeedMHz: powershell.IntField(row, "ConfiguredClockSpeed"),
			DeviceLocator:      powershell.StringField(row, "DeviceLocator"),
			BankLabel:          powershell.StringField(row, "BankLabel"),
			MemoryType:         memType,
		}
		info.Modules = append(info.Modules, mod)
	}

	totalGiB := bytesToGiB(totalBytes)
	info.TotalGiB = totalGiB
	info.ReadableGB = NormalizeRAMGB(totalGiB)
	info.ModuleCount = len(rows)

	return info, nil
}
