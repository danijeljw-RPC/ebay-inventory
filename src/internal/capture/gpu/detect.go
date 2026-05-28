// Package gpu implements GPU/video controller detection via Win32_VideoController.
package gpu

import (
	"math"
	"strings"

	"github.com/repasscloud/inventory/internal/capture/powershell"
	"github.com/repasscloud/inventory/internal/schema"
)

// filteredNames are adapter names that should be excluded from results.
var filteredNames = []string{
	"microsoft basic display",
	"remote desktop",
	"basic render",
	"microsoft remote display",
}

// discreteKeywords indicate a discrete (dedicated) GPU.
var discreteKeywords = []string{
	"nvidia",
	"geforce",
	"quadro",
	"rtx",
	"gtx",
	"radeon rx",
	"radeon pro",
	"radeon r9",
	"radeon r7",
	"radeon r5",
	"firepro",
	"arc", // Intel Arc discrete GPU line (e.g. Arc Pro 140T)
}

// integratedKeywords indicate an integrated GPU when a discrete is not also matched.
var integratedKeywords = []string{
	"intel",
	"iris",
	"uhd",
	"hd graphics",
	"internal dac",
}

// adapterRAMToMiB converts an AdapterRAM uint32 value (reported by WMI as float64) to MiB.
// WMI reports AdapterRAM as uint32 bytes. For integrated GPUs this is often dynamically
// shared memory (e.g. 1073741824 = 1 GiB). Discrete cards report their actual VRAM.
// NOTE: uint32 max is ~4 GiB; very large VRAM (>4 GiB) overflows to a small number.
// We handle that by treating values < 512 KiB as unreliable (return 0).
func adapterRAMToMiB(raw float64) int {
	if raw <= 0 {
		return 0
	}
	// If value appears truncated (uint32 overflow for >4GB VRAM), treat as unknown
	if raw < 524288 { // < 512 KiB is implausible even for integrated GPUs
		return 0
	}
	mib := raw / (1024 * 1024)
	return int(math.Round(mib))
}

// adapterRAMToGiB converts AdapterRAM bytes to GiB (2 decimal places).
func adapterRAMToGiB(raw float64) float64 {
	if raw <= 524288 {
		return 0
	}
	gib := raw / (1024 * 1024 * 1024)
	return math.Round(gib*100) / 100
}

// isFiltered returns true if the adapter name should be excluded.
func isFiltered(name string) bool {
	lower := strings.ToLower(name)
	for _, f := range filteredNames {
		if strings.Contains(lower, f) {
			return true
		}
	}
	return false
}

// classifyGPU determines whether a GPU is integrated or discrete.
func classifyGPU(name, dacType string) bool {
	nameLower := strings.ToLower(name)
	dacLower := strings.ToLower(dacType)

	// Check discrete keywords first — takes priority over AdapterDACType.
	// Intel Arc GPUs report "Internal DAC" but are discrete silicon.
	for _, kw := range discreteKeywords {
		if strings.Contains(nameLower, kw) {
			return false // discrete
		}
	}

	// If AdapterDACType says "Internal DAC" and no discrete keyword matched, it's integrated.
	if strings.Contains(dacLower, "internal") {
		return true
	}

	// Check for integrated keywords.
	for _, kw := range integratedKeywords {
		if strings.Contains(nameLower, kw) {
			return true
		}
	}

	// AMD without explicit discrete keyword — check for "vega" without model number.
	if strings.Contains(nameLower, "amd") || strings.Contains(nameLower, "radeon") {
		// Generic "Radeon Graphics" or "Vega" without a model number = integrated.
		if strings.Contains(nameLower, "radeon graphics") ||
			(strings.Contains(nameLower, "vega") && !strings.Contains(nameLower, "rx") && !strings.Contains(nameLower, "pro")) {
			return true
		}
		// Specific model numbers = discrete.
		return false
	}

	// Default: assume not integrated.
	return false
}

// extractVendor extracts a normalised vendor name from the GPU name string.
func extractVendor(name string) string {
	lower := strings.ToLower(name)
	switch {
	case strings.Contains(lower, "nvidia") || strings.Contains(lower, "geforce") || strings.Contains(lower, "quadro") || strings.Contains(lower, "rtx") || strings.Contains(lower, "gtx"):
		return "NVIDIA"
	case strings.Contains(lower, "intel") || strings.Contains(lower, "iris") || strings.Contains(lower, "uhd") || strings.Contains(lower, "hd graphics"):
		return "Intel"
	case strings.Contains(lower, "amd") || strings.Contains(lower, "radeon") || strings.Contains(lower, "firepro"):
		return "AMD"
	}
	return ""
}

// parseGPU builds a GPUInfo from a WMI row.
func parseGPU(row map[string]interface{}) schema.GPUInfo {
	name := strings.TrimSpace(powershell.StringField(row, "Name"))
	dacType := powershell.StringField(row, "AdapterDACType")
	adapterRAM := powershell.Float64Field(row, "AdapterRAM")
	driverVersion := powershell.StringField(row, "DriverVersion")

	return schema.GPUInfo{
		Name:          name,
		Vendor:        extractVendor(name),
		DriverVersion: driverVersion,
		VRAMGiB:       adapterRAMToGiB(adapterRAM),
		IsIntegrated:  classifyGPU(name, dacType),
	}
}

// Detect queries Win32_VideoController and returns GPU information.
// Returns all detected adapters after filtering. The slice may be empty.
// The caller should handle empty results gracefully (no GPU data available).
func Detect(runner powershell.PowerShellRunner) ([]schema.GPUInfo, error) {
	rows, err := runner.QueryWMI("Win32_VideoController",
		[]string{"Name", "AdapterRAM", "AdapterDACType", "DriverVersion", "Status", "PNPDeviceID", "VideoModeDescription"},
		"", "")
	if err != nil {
		// Graceful degradation: return empty slice, not error.
		return []schema.GPUInfo{}, nil
	}

	var gpus []schema.GPUInfo
	for _, row := range rows {
		name := strings.TrimSpace(powershell.StringField(row, "Name"))
		if name == "" || isFiltered(name) {
			continue
		}
		gpus = append(gpus, parseGPU(row))
	}

	if gpus == nil {
		gpus = []schema.GPUInfo{}
	}

	// Sort: discrete GPUs first (preferred for listing).
	sortGPUsDiscreteFirst(gpus)

	return gpus, nil
}

// sortGPUsDiscreteFirst reorders gpus so discrete GPUs appear before integrated.
func sortGPUsDiscreteFirst(gpus []schema.GPUInfo) {
	// Simple stable partition: move non-integrated to front.
	n := len(gpus)
	if n <= 1 {
		return
	}
	// Bubble discrete to front.
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			if gpus[j].IsIntegrated == false && gpus[i].IsIntegrated == true {
				gpus[i], gpus[j] = gpus[j], gpus[i]
			}
		}
	}
}
