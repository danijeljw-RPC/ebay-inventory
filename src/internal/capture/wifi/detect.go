// Package wifi implements Wi-Fi adapter detection via Win32_NetworkAdapter and Get-NetAdapter.
package wifi

import (
	"strings"

	"github.com/repasscloud/inventory/internal/capture/powershell"
	"github.com/repasscloud/inventory/internal/schema"
)

// netAdapterWiFiScript queries Get-NetAdapter for wireless adapters.
const netAdapterWiFiScript = `
try {
  Get-NetAdapter -ErrorAction SilentlyContinue |
  Where-Object {
    $_.PhysicalMediaType -eq 'Native 802.11' -or
    $_.InterfaceDescription -match 'Wireless|Wi-Fi|WiFi|802\.11'
  } |
  Where-Object {
    $_.InterfaceDescription -notmatch 'Bluetooth'
  } |
  Select-Object Name, InterfaceDescription, Status, MacAddress |
  ConvertTo-Json -Depth 3
} catch { '[]' }
`

// inferGeneration maps common adapter name patterns to Wi-Fi generation strings.
func inferGeneration(name string) string {
	upper := strings.ToUpper(name)

	// Check for specific Intel model numbers first (most specific).
	// Intel BE200 = Wi-Fi 7
	if strings.Contains(upper, "BE200") || strings.Contains(upper, "BE 200") ||
		strings.Contains(upper, "WI-FI 7") || strings.Contains(upper, "WIFI 7") {
		return "Wi-Fi 7"
	}

	// Intel AX210, AX211 = Wi-Fi 6E
	if strings.Contains(upper, "AX210") || strings.Contains(upper, "AX211") ||
		strings.Contains(upper, "WI-FI 6E") || strings.Contains(upper, "WIFI 6E") ||
		strings.Contains(upper, "6E") {
		return "Wi-Fi 6E"
	}

	// Intel AX200, AX201, AX203 = Wi-Fi 6
	if strings.Contains(upper, "AX200") || strings.Contains(upper, "AX201") ||
		strings.Contains(upper, "AX203") || strings.Contains(upper, "WI-FI 6") ||
		strings.Contains(upper, "WIFI 6") || strings.Contains(upper, "802.11AX") {
		return "Wi-Fi 6"
	}

	// 802.11ac = Wi-Fi 5
	if strings.Contains(upper, "802.11AC") || strings.Contains(upper, "WIRELESS-AC") ||
		strings.Contains(upper, "WI-FI 5") || strings.Contains(upper, " AC ") ||
		strings.HasSuffix(upper, " AC") {
		return "Wi-Fi 5"
	}

	// 802.11n = Wi-Fi 4
	if strings.Contains(upper, "802.11N") || strings.Contains(upper, "WIRELESS-N") ||
		strings.Contains(upper, "WI-FI 4") {
		return "Wi-Fi 4"
	}

	return ""
}

// extractVendor extracts a normalised Wi-Fi vendor name from the adapter name.
func extractVendor(name string) string {
	lower := strings.ToLower(name)
	switch {
	case strings.Contains(lower, "intel"):
		return "Intel"
	case strings.Contains(lower, "broadcom"):
		return "Broadcom"
	case strings.Contains(lower, "qualcomm") || strings.Contains(lower, "atheros"):
		return "Qualcomm"
	case strings.Contains(lower, "realtek"):
		return "Realtek"
	case strings.Contains(lower, "mediatek") || strings.Contains(lower, "mt7") || strings.Contains(lower, "mt76"):
		return "MediaTek"
	}
	return ""
}

// isBluetoothAdapter returns true if the adapter description suggests Bluetooth (not Wi-Fi).
func isBluetoothAdapter(name string) bool {
	lower := strings.ToLower(name)
	return strings.Contains(lower, "bluetooth")
}

// isWirelessAdapter returns true if the adapter appears to be a Wi-Fi adapter.
func isWirelessAdapter(adapterType, name string) bool {
	lower := strings.ToLower(name)
	typeLower := strings.ToLower(adapterType)
	return strings.Contains(typeLower, "wireless") ||
		strings.Contains(lower, "wireless") ||
		strings.Contains(lower, "wi-fi") ||
		strings.Contains(lower, "wifi") ||
		strings.Contains(lower, "802.11") ||
		strings.Contains(lower, "wlan")
}

// Detect queries Win32_NetworkAdapter and Get-NetAdapter for Wi-Fi adapters.
// Returns a pointer to WiFiInfo. If no Wi-Fi adapter is found, AdapterPresent is false.
func Detect(runner powershell.PowerShellRunner) (*schema.WiFiInfo, error) {
	info := &schema.WiFiInfo{}

	// Primary: Win32_NetworkAdapter — filter for wireless adapters, exclude Bluetooth.
	rows, err := runner.QueryWMI("Win32_NetworkAdapter",
		[]string{"Name", "Description", "AdapterType", "AdapterTypeId", "MACAddress", "PNPDeviceID"},
		"", "")
	if err == nil {
		for _, row := range rows {
			name := strings.TrimSpace(powershell.StringField(row, "Name"))
			desc := powershell.StringField(row, "Description")
			adapterType := powershell.StringField(row, "AdapterType")
			adapterTypeId := powershell.IntField(row, "AdapterTypeId")

			if name == "" {
				continue
			}
			if isBluetoothAdapter(name) || isBluetoothAdapter(desc) {
				continue
			}

			// AdapterTypeId 9 = Wireless; also check by name patterns.
			if adapterTypeId == 9 || isWirelessAdapter(adapterType, name) {
				info.AdapterName = name
				info.Generation = inferGeneration(name)
				info.DriverVendor = extractVendor(name)
				// MACAddress omitted by default for privacy.
				return info, nil
			}
		}
	}

	// Secondary: Get-NetAdapter — catches adapters that WMI might miss.
	var netAdapters []map[string]interface{}
	if runErr := runner.RunAndParseJSON(netAdapterWiFiScript, &netAdapters); runErr == nil {
		for _, row := range netAdapters {
			desc := powershell.StringField(row, "InterfaceDescription")
			name := powershell.StringField(row, "Name")

			if desc == "" && name == "" {
				continue
			}
			if isBluetoothAdapter(desc) || isBluetoothAdapter(name) {
				continue
			}

			displayName := desc
			if displayName == "" {
				displayName = name
			}

			info.AdapterName = displayName
			info.Generation = inferGeneration(displayName)
			info.DriverVendor = extractVendor(displayName)
			return info, nil
		}
	}

	// No Wi-Fi adapter found — return empty info (AdapterName = "").
	return info, nil
}
