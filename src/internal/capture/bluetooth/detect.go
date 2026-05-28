// Package bluetooth implements Bluetooth adapter detection via Win32_PnPEntity.
package bluetooth

import (
	"regexp"
	"strings"

	"github.com/repasscloud/inventory/internal/capture/powershell"
	"github.com/repasscloud/inventory/internal/schema"
)

// Bluetooth device class GUID.
const bluetoothClassGUID = "{e0cbf06c-cd8b-4647-bb8a-263b43f0f974}"

// pnpBluetoothScript queries Win32_PnPEntity for Bluetooth devices.
const pnpBluetoothScript = `
try {
  Get-WmiObject -Class Win32_PnPEntity -ErrorAction SilentlyContinue |
  Where-Object {
    $_.ClassGuid -eq '{e0cbf06c-cd8b-4647-bb8a-263b43f0f974}' -or
    ($_.Name -match 'Bluetooth' -and $_.Name -notmatch 'WWAN|LTE|Mobile')
  } |
  Select-Object Name, Description, DeviceID, ClassGuid, Manufacturer |
  ConvertTo-Json -Depth 2
} catch { '[]' }
`

// pnpDeviceBluetoothScript queries Get-PnpDevice for Bluetooth class.
const pnpDeviceBluetoothScript = `
try {
  Get-PnpDevice -Class Bluetooth -ErrorAction SilentlyContinue |
  Select-Object FriendlyName, InstanceId, Status |
  ConvertTo-Json -Depth 3
} catch { '[]' }
`

// versionPattern extracts Bluetooth version numbers from device names.
var versionPattern = regexp.MustCompile(`\b(5\.[0-4]|4\.[0-2]|3\.0|2\.[01])\b`)

// inferVersion attempts to extract a Bluetooth version from the adapter name.
func inferVersion(name string) string {
	m := versionPattern.FindString(name)
	return m
}

// extractVendor extracts a normalised Bluetooth vendor name.
func extractVendor(name, manufacturer string) string {
	combined := strings.ToLower(name + " " + manufacturer)
	switch {
	case strings.Contains(combined, "intel"):
		return "Intel"
	case strings.Contains(combined, "broadcom"):
		return "Broadcom"
	case strings.Contains(combined, "qualcomm") || strings.Contains(combined, "atheros"):
		return "Qualcomm"
	case strings.Contains(combined, "realtek"):
		return "Realtek"
	case strings.Contains(combined, "mediatek"):
		return "MediaTek"
	}
	return ""
}

// isBluetoothDevice returns true if the device name or class suggests Bluetooth.
func isBluetoothDevice(name, classGUID string) bool {
	lower := strings.ToLower(name)
	guidLower := strings.ToLower(classGUID)
	return strings.Contains(lower, "bluetooth") ||
		strings.Contains(guidLower, "e0cbf06c")
}

// isUSBDongle returns true if the DeviceID suggests an external USB Bluetooth dongle.
func isUSBDongle(deviceID string) bool {
	lower := strings.ToLower(deviceID)
	// Internal Bluetooth is typically PCI or on the USB hub as a sub-device.
	// Standalone dongles show as root USB devices.
	// This is a heuristic — not 100% reliable.
	return strings.HasPrefix(lower, "usb\\vid_") &&
		!strings.Contains(lower, "ven_8086") && // not Intel internal
		!strings.Contains(lower, "&mi_") // no multi-interface (dongle-like)
}

// Detect queries Win32_PnPEntity for Bluetooth adapters.
// Returns a BTInfo struct. If no Bluetooth is found, Present is false.
func Detect(runner powershell.PowerShellRunner) (*schema.BTInfo, error) {
	info := &schema.BTInfo{}

	// Primary: Win32_PnPEntity with class GUID or name match.
	var pnpDevices []map[string]interface{}
	if err := runner.RunAndParseJSON(pnpBluetoothScript, &pnpDevices); err == nil {
		for _, row := range pnpDevices {
			name := strings.TrimSpace(powershell.StringField(row, "Name"))
			classGUID := powershell.StringField(row, "ClassGuid")
			manufacturer := powershell.StringField(row, "Manufacturer")
			deviceID := powershell.StringField(row, "DeviceID")

			if name == "" {
				continue
			}
			if !isBluetoothDevice(name, classGUID) {
				continue
			}

			// Skip USB dongles — they're not the internal adapter.
			_ = deviceID
			// (We still report it but could set a flag — for now just use first match.)

			info.Present = true
			info.AdapterName = name
			info.DriverVersion = inferVersion(name)
			_ = extractVendor(name, manufacturer) // available if needed by caller
			return info, nil
		}
	}

	// Secondary: Get-PnpDevice -Class Bluetooth
	var pnpClassDevices []map[string]interface{}
	if err := runner.RunAndParseJSON(pnpDeviceBluetoothScript, &pnpClassDevices); err == nil {
		for _, row := range pnpClassDevices {
			name := strings.TrimSpace(powershell.StringField(row, "FriendlyName"))
			if name == "" {
				continue
			}
			info.Present = true
			info.AdapterName = name
			info.DriverVersion = inferVersion(name)
			return info, nil
		}
	}

	return info, nil
}
