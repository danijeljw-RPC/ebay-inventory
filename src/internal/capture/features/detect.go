// Package features implements detection of optional hardware features via Win32_PnPEntity.
//
// Detects: webcam, IR camera, touchscreen, fingerprint reader, backlit keyboard,
// smart card reader, and NFC. All detections use name-pattern matching against
// the PnP device tree — no CGO or platform-specific APIs required.
package features

import (
	"strings"

	"github.com/repasscloud/inventory/internal/capture/powershell"
	"github.com/repasscloud/inventory/internal/schema"
)

// Class GUIDs for PnP device categories.
const (
	classGUIDImage      = "{ca3e7ab9-b4c3-4ae6-8251-579ef933890f}" // Image devices (cameras)
	classGUIDHID        = "{745a17a0-74d3-11d0-b6fe-00a0c90f57da}" // HID (Human Interface Device)
	classGUIDBiometric  = "{53d29ef7-377c-4d14-864b-eb3a85769359}" // Biometric devices
	classGUIDSmartCard  = "{50dd5230-ba8a-11d1-bf5d-0000f805f530}" // Smart card readers
	classGUIDProximity  = "{5d081b8c-7cde-4f21-9f7a-c7566e1d5fbb}" // Proximity (NFC)
)

// pnpAllScript queries all PnP entities for feature detection.
// Using a broad query and filtering in Go avoids multiple PS invocations.
const pnpAllScript = `
Get-WmiObject -Class Win32_PnPEntity -ErrorAction SilentlyContinue |
Where-Object {
  $_.ClassGuid -eq '{ca3e7ab9-b4c3-4ae6-8251-579ef933890f}' -or
  $_.ClassGuid -eq '{745a17a0-74d3-11d0-b6fe-00a0c90f57da}' -or
  $_.ClassGuid -eq '{53d29ef7-377c-4d14-864b-eb3a85769359}' -or
  $_.ClassGuid -eq '{50dd5230-ba8a-11d1-bf5d-0000f805f530}' -or
  $_.ClassGuid -eq '{5d081b8c-7cde-4f21-9f7a-c7566e1d5fbb}' -or
  $_.Name -match 'Camera|Webcam|Fingerprint|Biometric|Touch|NFC|Near Field|Backlit|Illuminated|Smart Card|SIM'
} |
Select-Object Name, Description, DeviceID, ClassGuid, Status |
ConvertTo-Json -Depth 2
`

// smartCardScript specifically queries Win32_SmartCardReader.
const smartCardScript = `
try {
  Get-WmiObject -Class Win32_SmartCardReader -ErrorAction SilentlyContinue |
  Select-Object Name, DeviceID |
  ConvertTo-Json -Depth 2
} catch { '[]' }
`

// lenovoBacklightScript checks Lenovo WMI for keyboard backlight support.
const lenovoBacklightScript = `
try {
  $light = Get-WmiObject -Namespace root\WMI -Class LENOVO_KEYBOARD_LIGHT -ErrorAction Stop
  if ($light) { 'FOUND' } else { 'NOT_FOUND' }
} catch { 'NOT_FOUND' }
`

// DetectedFeatures holds all feature detection results with provenance.
type DetectedFeatures struct {
	Webcam            schema.FeatureState
	IRCamera          schema.FeatureState
	Touchscreen       schema.FeatureState
	FingerprintReader schema.FeatureState
	BacklitKeyboard   schema.FeatureState
	SmartCardReader   schema.FeatureState
	NFC               schema.FeatureState
}

// webcamPatterns are name patterns that indicate a webcam (excluding IR camera).
var webcamPatterns = []string{
	"camera", "webcam", "integrated camera", "hd camera", "facetime",
	"front camera", "rgb camera",
}

// irCameraPatterns are name patterns that indicate an IR camera.
var irCameraPatterns = []string{
	"ir camera", "infrared camera", "windows hello", "face camera",
	"infrared", " ir ", "ir sensor",
}

// touchPatterns are name patterns that indicate a touchscreen.
var touchPatterns = []string{
	"hid-compliant touch screen", "touch screen", "touchscreen",
	"hid-compliant multi-touch", "multitouch", "elan touch",
	"goodix touch", "synaptics touch screen",
}

// fingerprintPatterns are name patterns for fingerprint readers.
var fingerprintPatterns = []string{
	"fingerprint", "biometric", "touchchip", "touchchip",
	"synaptics wbdi", "validity", "authen", "elan wbf",
	"fpc biometric", "goodix finger",
}

// backlitKeyboardPatterns are name patterns for keyboard backlight hardware.
var backlitKeyboardPatterns = []string{
	"backlit keyboard", "illuminated keyboard", "keyboard backlight",
	"hid keyboard with backlit", "backlight",
}

// smartCardPatterns are name patterns for smart card readers.
var smartCardPatterns = []string{
	"smart card", "smartcard", "ccid", "usbccid",
}

// nfcPatterns are name patterns for NFC devices.
var nfcPatterns = []string{
	"nfc", "near field", "proximity", "nxp nfc",
}

// matchesAny returns true if name (lowercased) contains any of the patterns.
func matchesAny(name string, patterns []string) bool {
	lower := strings.ToLower(name)
	for _, p := range patterns {
		if strings.Contains(lower, p) {
			return true
		}
	}
	return false
}

// isIRCamera returns true if the device name suggests an IR camera.
func isIRCamera(name string) bool {
	return matchesAny(name, irCameraPatterns)
}

// isWebcam returns true if the device name suggests a regular webcam (not IR).
func isWebcam(name string) bool {
	return matchesAny(name, webcamPatterns) && !isIRCamera(name)
}

// classifyPnPDevice classifies a single PnP device and updates DetectedFeatures.
func classifyPnPDevice(row map[string]interface{}, features *DetectedFeatures) {
	name := strings.TrimSpace(powershell.StringField(row, "Name"))
	classGUID := strings.ToLower(powershell.StringField(row, "ClassGuid"))
	deviceID := powershell.StringField(row, "DeviceID")

	if name == "" {
		return
	}

	// Image class — cameras.
	if strings.Contains(classGUID, strings.ToLower(classGUIDImage[1:len(classGUIDImage)-1])) {
		if isIRCamera(name) {
			if !features.IRCamera.Detected {
				features.IRCamera = schema.FeatureState{
					Detected: true,
					Source:   "Win32_PnPEntity[ImageClass]",
					Name:     name,
				}
			}
			return
		}
		if isWebcam(name) {
			if !features.Webcam.Detected {
				features.Webcam = schema.FeatureState{
					Detected: true,
					Source:   "Win32_PnPEntity[ImageClass]",
					Name:     name,
				}
			}
			return
		}
		// Generic camera — classify as webcam.
		if strings.Contains(strings.ToLower(name), "camera") {
			if !features.Webcam.Detected {
				features.Webcam = schema.FeatureState{
					Detected: true,
					Source:   "Win32_PnPEntity[ImageClass]",
					Name:     name,
				}
			}
		}
		return
	}

	// Biometric class — fingerprint readers.
	if strings.Contains(classGUID, strings.ToLower(classGUIDBiometric[1:len(classGUIDBiometric)-1])) ||
		matchesAny(name, fingerprintPatterns) {
		if !features.FingerprintReader.Detected {
			features.FingerprintReader = schema.FeatureState{
				Detected: true,
				Source:   "Win32_PnPEntity[BiometricClass]",
				Name:     name,
			}
		}
		return
	}

	// Smart card class — smart card readers.
	if strings.Contains(classGUID, strings.ToLower(classGUIDSmartCard[1:len(classGUIDSmartCard)-1])) ||
		matchesAny(name, smartCardPatterns) {
		if !features.SmartCardReader.Detected {
			features.SmartCardReader = schema.FeatureState{
				Detected: true,
				Source:   "Win32_PnPEntity[SmartCardClass]",
				Name:     name,
			}
		}
		return
	}

	// Proximity class — NFC.
	if strings.Contains(classGUID, strings.ToLower(classGUIDProximity[1:len(classGUIDProximity)-1])) ||
		matchesAny(name, nfcPatterns) {
		if !features.NFC.Detected {
			features.NFC = schema.FeatureState{
				Detected: true,
				Source:   "Win32_PnPEntity[ProximityClass]",
				Name:     name,
			}
		}
		return
	}

	// HID class — touchscreen, keyboard backlight.
	if strings.Contains(classGUID, strings.ToLower(classGUIDHID[1:len(classGUIDHID)-1])) {
		if matchesAny(name, touchPatterns) {
			if !features.Touchscreen.Detected {
				features.Touchscreen = schema.FeatureState{
					Detected: true,
					Source:   "Win32_PnPEntity[HIDClass]",
					Name:     name,
				}
			}
		}
		if matchesAny(name, backlitKeyboardPatterns) {
			if !features.BacklitKeyboard.Detected {
				features.BacklitKeyboard = schema.FeatureState{
					Detected: true,
					Source:   "Win32_PnPEntity[HIDClass]",
					Name:     name,
				}
			}
		}
		return
	}

	// Fallback: name-only matching (no class GUID match).
	_ = deviceID
	switch {
	case isIRCamera(name) && !features.IRCamera.Detected:
		features.IRCamera = schema.FeatureState{Detected: true, Source: "Win32_PnPEntity[NameMatch]", Name: name}
	case isWebcam(name) && !features.Webcam.Detected:
		features.Webcam = schema.FeatureState{Detected: true, Source: "Win32_PnPEntity[NameMatch]", Name: name}
	case matchesAny(name, touchPatterns) && !features.Touchscreen.Detected:
		features.Touchscreen = schema.FeatureState{Detected: true, Source: "Win32_PnPEntity[NameMatch]", Name: name}
	case matchesAny(name, fingerprintPatterns) && !features.FingerprintReader.Detected:
		features.FingerprintReader = schema.FeatureState{Detected: true, Source: "Win32_PnPEntity[NameMatch]", Name: name}
	case matchesAny(name, backlitKeyboardPatterns) && !features.BacklitKeyboard.Detected:
		features.BacklitKeyboard = schema.FeatureState{Detected: true, Source: "Win32_PnPEntity[NameMatch]", Name: name}
	case matchesAny(name, nfcPatterns) && !features.NFC.Detected:
		features.NFC = schema.FeatureState{Detected: true, Source: "Win32_PnPEntity[NameMatch]", Name: name}
	case matchesAny(name, smartCardPatterns) && !features.SmartCardReader.Detected:
		features.SmartCardReader = schema.FeatureState{Detected: true, Source: "Win32_PnPEntity[NameMatch]", Name: name}
	}
}

// Detect queries Win32_PnPEntity and Win32_SmartCardReader to detect optional hardware features.
// All detection failures are handled gracefully.
func Detect(runner powershell.PowerShellRunner) (*DetectedFeatures, error) {
	features := &DetectedFeatures{}

	// Primary sweep: broad PnP entity query.
	var pnpDevices []map[string]interface{}
	if err := runner.RunAndParseJSON(pnpAllScript, &pnpDevices); err == nil {
		for _, row := range pnpDevices {
			classifyPnPDevice(row, features)
		}
	}

	// Smart card reader explicit query.
	if !features.SmartCardReader.Detected {
		var scDevices []map[string]interface{}
		if err := runner.RunAndParseJSON(smartCardScript, &scDevices); err == nil && len(scDevices) > 0 {
			name := powershell.StringField(scDevices[0], "Name")
			if name == "" {
				name = "Smart Card Reader"
			}
			features.SmartCardReader = schema.FeatureState{
				Detected: true,
				Source:   "Win32_SmartCardReader",
				Name:     name,
			}
		}
	}

	// Lenovo keyboard backlight check via root\WMI.
	if !features.BacklitKeyboard.Detected {
		stdout, _, err := runner.Run(lenovoBacklightScript)
		if err == nil && strings.TrimSpace(stdout) == "FOUND" {
			features.BacklitKeyboard = schema.FeatureState{
				Detected: true,
				Source:   "LENOVO_KEYBOARD_LIGHT[WMI]",
				Name:     "Lenovo Keyboard Backlight",
			}
		} else if !features.BacklitKeyboard.Detected {
			// Cannot determine — set a note for operators.
			features.BacklitKeyboard = schema.FeatureState{
				Detected: false,
				Note:     "backlit keyboard detection requires enrichment metadata or Lenovo WMI",
			}
		}
	}

	return features, nil
}

// ToFeaturesInfo converts DetectedFeatures to the schema.FeaturesInfo struct.
// This merges the rich detection results into the legacy bool fields + new FeatureState fields.
func ToFeaturesInfo(f *DetectedFeatures) schema.FeaturesInfo {
	return schema.FeaturesInfo{
		// Legacy bool fields.
		KeyboardBacklight:  f.BacklitKeyboard.Detected,
		FingerprintReader:  f.FingerprintReader.Detected,
		NFCReader:          f.NFC.Detected,
		SmartCardReader:    f.SmartCardReader.Detected,
		ThunderboltPresent: false, // Thunderbolt detection not yet implemented.

		// Rich provenance fields.
		Webcam:            f.Webcam,
		IRCamera:          f.IRCamera,
		Touchscreen:       f.Touchscreen,
		FingerprintDetail: f.FingerprintReader,
		BacklitKeyboard:   f.BacklitKeyboard,
		SmartCardDetail:   f.SmartCardReader,
		NFC:               f.NFC,
	}
}
