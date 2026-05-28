// Package capture is the hardware capture orchestrator.
// It coordinates all sub-capture modules and assembles a complete ListingRoot.
//
// Capture flow (per architecture.md):
//
//	machine → os → cpu → ram → storage → display → gpu → wifi → bluetooth →
//	ethernet → battery → features → wwan → condition defaults
package capture

import (
	"fmt"
	"runtime"
	"time"

	"github.com/repasscloud/inventory/internal/capture/battery"
	"github.com/repasscloud/inventory/internal/capture/bluetooth"
	"github.com/repasscloud/inventory/internal/capture/cpu"
	"github.com/repasscloud/inventory/internal/capture/display"
	"github.com/repasscloud/inventory/internal/capture/ethernet"
	"github.com/repasscloud/inventory/internal/capture/features"
	"github.com/repasscloud/inventory/internal/capture/gpu"
	"github.com/repasscloud/inventory/internal/capture/machine"
	"github.com/repasscloud/inventory/internal/capture/powershell"
	"github.com/repasscloud/inventory/internal/capture/ram"
	"github.com/repasscloud/inventory/internal/capture/storage"
	"github.com/repasscloud/inventory/internal/capture/wifi"
	"github.com/repasscloud/inventory/internal/capture/wwan"
	"github.com/repasscloud/inventory/internal/schema"
)

// Options controls capture behaviour.
type Options struct {
	// SkipCondition skips interactive condition prompts if true.
	SkipCondition bool
	// NoEnrich disables metadata enrichment after capture.
	NoEnrich bool
	// Offline disables network access during enrichment.
	Offline bool
	// GenerateHTML generates an HTML listing after capture if true.
	GenerateHTML bool
	// OutputPath overrides the default output file path.
	OutputPath string
	// OperatorName is the username of the operator running the capture.
	OperatorName string
}

// CaptureError is a non-fatal capture error — capture continues but the error is recorded.
type CaptureError struct {
	Module  string
	Message string
	Err     error
}

func (e *CaptureError) Error() string {
	return fmt.Sprintf("[%s] %s: %v", e.Module, e.Message, e.Err)
}

// CaptureResult holds both the assembled ListingRoot and any non-fatal errors.
type CaptureResult struct {
	Root   *schema.ListingRoot
	Errors []*CaptureError
}

// Run executes the full capture flow using the provided PowerShellRunner.
// Non-fatal errors are collected and returned in CaptureResult.Errors.
// Only truly fatal errors (e.g., cannot query basic identity) return a non-nil error.
func Run(runner powershell.PowerShellRunner, opts Options) (*CaptureResult, error) {
	result := &CaptureResult{}
	root := &schema.ListingRoot{
		SchemaVersion: schema.CurrentSchemaVersion,
		CapturedAt:    time.Now().UTC().Format(time.RFC3339),
		Tool: schema.ToolInfo{
			Name:       schema.ToolName,
			Version:    schema.ToolVersion,
			Platform:   fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH),
			CapturedBy: opts.OperatorName,
		},
	}

	// --- Machine Identity (fatal if fails — serial is needed for output filename) ---
	machineInfo, err := machine.Detect(runner)
	if err != nil {
		return nil, fmt.Errorf("machine identity capture failed: %w", err)
	}
	root.Machine = *machineInfo

	// --- OS Info ---
	osInfo, err := machine.DetectOS(runner)
	if err != nil {
		result.Errors = append(result.Errors, &CaptureError{"os", "OS detection failed", err})
		root.OS = schema.OSInfo{Product: "Unknown"}
	} else if osInfo != nil {
		root.OS = *osInfo
	}

	// --- CPU ---
	cpuInfo, err := cpu.Detect(runner)
	if err != nil {
		result.Errors = append(result.Errors, &CaptureError{"cpu", "CPU detection failed", err})
	} else if cpuInfo != nil {
		root.Hardware.CPU = *cpuInfo
	}

	// --- RAM ---
	ramInfo, err := ram.Detect(runner)
	if err != nil {
		result.Errors = append(result.Errors, &CaptureError{"ram", "RAM detection failed", err})
	} else if ramInfo != nil {
		root.Hardware.RAM = *ramInfo
	}

	// --- Storage ---
	storageInfo, err := storage.Detect(runner)
	if err != nil {
		result.Errors = append(result.Errors, &CaptureError{"storage", "Storage detection failed", err})
	} else if storageInfo != nil {
		root.Hardware.Storage = *storageInfo
	}

	// --- Display ---
	displayInfo, err := display.Detect(runner)
	if err != nil {
		result.Errors = append(result.Errors, &CaptureError{"display", "Display detection failed", err})
	} else if displayInfo != nil {
		root.Hardware.Display = *displayInfo
	}

	// --- GPU ---
	gpuInfos, err := gpu.Detect(runner)
	if err != nil {
		result.Errors = append(result.Errors, &CaptureError{"gpu", "GPU detection failed", err})
		root.Hardware.GPUs = []schema.GPUInfo{}
	} else {
		root.Hardware.GPUs = gpuInfos
	}

	// --- WiFi ---
	wifiInfo, err := wifi.Detect(runner)
	if err != nil {
		result.Errors = append(result.Errors, &CaptureError{"wifi", "WiFi detection failed", err})
		root.Hardware.WiFi = schema.WiFiInfo{}
	} else if wifiInfo != nil {
		root.Hardware.WiFi = *wifiInfo
	}

	// --- Bluetooth ---
	btInfo, err := bluetooth.Detect(runner)
	if err != nil {
		result.Errors = append(result.Errors, &CaptureError{"bluetooth", "Bluetooth detection failed", err})
		root.Hardware.Bluetooth = schema.BTInfo{}
	} else if btInfo != nil {
		root.Hardware.Bluetooth = *btInfo
	}

	// --- Ethernet ---
	ethInfo, err := ethernet.Detect(runner)
	if err != nil {
		result.Errors = append(result.Errors, &CaptureError{"ethernet", "Ethernet detection failed", err})
		root.Hardware.Ethernet = schema.EthernetInfo{}
	} else if ethInfo != nil {
		root.Hardware.Ethernet = *ethInfo
	}

	// --- Battery ---
	batteryInfo, err := battery.Detect(runner)
	if err != nil {
		result.Errors = append(result.Errors, &CaptureError{"battery", "Battery detection failed", err})
		root.Hardware.Battery = schema.BatteryInfo{}
	} else if batteryInfo != nil {
		root.Hardware.Battery = *batteryInfo
	}

	// --- Features (webcam, fingerprint, touchscreen, backlight, NFC, smart card) ---
	detectedFeatures, err := features.Detect(runner)
	if err != nil {
		result.Errors = append(result.Errors, &CaptureError{"features", "Feature detection failed", err})
		root.Hardware.Features = schema.FeaturesInfo{}
		root.Hardware.Webcam = schema.WebcamInfo{}
	} else if detectedFeatures != nil {
		root.Hardware.Features = features.ToFeaturesInfo(detectedFeatures)
		// Populate the dedicated Webcam field from the rich FeatureState.
		if detectedFeatures.Webcam.Detected {
			root.Hardware.Webcam = schema.WebcamInfo{
				Present:    true,
				DeviceName: detectedFeatures.Webcam.Name,
			}
		}
	}

	// --- WWAN (last among hardware modules — benefits from seeing all network evidence) ---
	wwanInfo, err := wwan.Detect(runner)
	if err != nil {
		result.Errors = append(result.Errors, &CaptureError{"wwan", "WWAN detection failed", err})
		root.WWAN = schema.WWANInfo{
			Devices:    []schema.WWANDevice{},
			Confidence: schema.WWANUnknown,
			Notes:      "WWAN detection failed: " + err.Error(),
		}
	} else if wwanInfo != nil {
		root.WWAN = *wwanInfo
	}

	// --- Condition pre-prompt defaults ---
	// These defaults are overwritten by the interactive condition prompt in the CLI layer
	// unless SkipCondition is true.
	root.Condition = schema.Condition{
		Grade: schema.ConditionGradeGood,
		Parts: schema.ConditionParts{
			Lid:      schema.ConditionGradeGood,
			Back:     schema.ConditionGradeGood,
			Sides:    schema.ConditionGradeGood,
			Keyboard: schema.ConditionGradeGood,
			Trackpad: schema.ConditionGradeGood,
			Screen:   schema.ConditionGradeGood,
		},
	}

	result.Root = root
	return result, nil
}
