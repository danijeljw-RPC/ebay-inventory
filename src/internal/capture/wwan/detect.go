package wwan

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/repasscloud/inventory/internal/capture/powershell"
	"github.com/repasscloud/inventory/internal/schema"
)

// Regexes for extracting vendor/product IDs from PnP DeviceID strings.
var (
	usbVIDPID = regexp.MustCompile(`(?i)USB\\VID_([0-9A-F]{4})&PID_([0-9A-F]{4})`)
	pciVENDEV = regexp.MustCompile(`(?i)PCI\\VEN_([0-9A-F]{4})&DEV_([0-9A-F]{4})`)
)

// pnpWWANScript is the PowerShell script for Step 1: Win32_PnPEntity sweep.
// Uses broad matching then filters in Go to avoid brittle PowerShell string manipulation.
const pnpWWANScript = `
Get-WmiObject -Class Win32_PnPEntity -ErrorAction SilentlyContinue |
Where-Object {
  ($_.Name -match 'WWAN|LTE|Mobile Broadband|Wireless WAN|Cellular|Sierra Wireless|Fibocom|Ericsson|EM7|L850|FM350|DW5|Qualcomm MDM|Huawei|Telit' -or
   $_.Description -match 'WWAN|LTE|Mobile Broadband|Wireless WAN' -or
   $_.DeviceID -match 'VID_(1199|2CB7|1BC7|05C6|12D1|0BDB|413C|2C7C|1E0E|19D2)') -and
  $_.Name -notmatch 'Bluetooth|GPS|GNSS|Location|Wi-Fi|Wireless LAN'
} |
Select-Object Name, Description, DeviceID, ClassGuid, Status, ConfigManagerErrorCode, Manufacturer |
ConvertTo-Json -Depth 2
`

// netAdapterScript queries Get-NetAdapter for WWAN-type interfaces.
const netAdapterScript = `
try {
  Get-NetAdapter -ErrorAction SilentlyContinue |
  Where-Object {
    $_.InterfaceDescription -match 'WWAN|LTE|Mobile Broadband|Cellular|Wireless WAN' -or
    $_.MediaType -eq 'WWAN'
  } |
  Select-Object Name, InterfaceDescription, MediaType, Status, InterfaceIndex |
  ConvertTo-Json -Depth 2
} catch { '[]' }
`

// win32NetworkAdapterScript queries Win32_NetworkAdapter for mobile broadband adapters.
const win32NetworkAdapterScript = `
Get-WmiObject -Class Win32_NetworkAdapter -ErrorAction SilentlyContinue |
Where-Object {
  ($_.AdapterType -match 'Wireless' -or $_.AdapterType -eq $null) -and
  ($_.Name -match 'WWAN|LTE|Mobile Broadband|Cellular|Wireless WAN' -or
   $_.Description -match 'WWAN|LTE|Mobile Broadband')
} |
Select-Object Name, Description, AdapterType, MACAddress, NetConnectionID |
ConvertTo-Json -Depth 2
`

// smartCardReaderScript queries for SIM slot (often exposed as smart card reader).
const smartCardReaderScript = `
$scr = Get-WmiObject -Class Win32_SmartCardReader -ErrorAction SilentlyContinue |
  Select-Object Name, DeviceID
$pnp = Get-WmiObject -Class Win32_PnPEntity -ErrorAction SilentlyContinue |
  Where-Object { $_.ClassGuid -eq '{50dd5230-ba8a-11d1-bf5d-0000f805f530}' -and
                 $_.Name -match 'SIM|Nano-SIM|WWAN SIM|Card Reader' } |
  Select-Object Name, DeviceID
@($scr) + @($pnp) | ConvertTo-Json -Depth 2
`

// netshMBNScript invokes netsh to check for mobile broadband interfaces.
const netshMBNScript = `
try {
  $out = & netsh mbn show interfaces 2>&1
  $out | Out-String
} catch { '' }
`

// registryWwanSvcScript checks the WwanSvc registry key for registered devices.
const registryWwanSvcScript = `
try {
  $count = (Get-ItemProperty 'HKLM:\SYSTEM\CurrentControlSet\Services\WwanSvc\Enum' -ErrorAction Stop).Count
  @{ Count = $count } | ConvertTo-Json
} catch { '{"Count": 0}' }
`

// registryNDISScript checks NDIS registry for WWAN physical media type.
const registryNDISScript = `
try {
  $results = Get-ItemProperty 'HKLM:\SYSTEM\CurrentControlSet\Control\Class\{4d36e972-e325-11ce-bfc1-08002be10318}\*' -ErrorAction SilentlyContinue |
    Where-Object { $_.'*PhysicalMediaType' -eq 8 -or $_.DriverDesc -match 'WWAN|LTE|Mobile' } |
    Select-Object DriverDesc, '*PhysicalMediaType'
  if ($results) { $results | ConvertTo-Json -Depth 2 } else { '[]' }
} catch { '[]' }
`

// Detect runs the full multi-method WWAN detection algorithm.
// It accumulates evidence from all available methods and returns a WWANInfo struct.
func Detect(runner powershell.PowerShellRunner) (*schema.WWANInfo, error) {
	result := &schema.WWANInfo{
		Devices:    []schema.WWANDevice{},
		Confidence: schema.WWANUnknown,
	}

	// Step 1: Win32_PnPEntity sweep (primary, most reliable)
	pnpDevices, pnpErr := runPnPEntityQuery(runner)
	if pnpErr != nil {
		result.Notes = fmt.Sprintf("PnP entity query failed: %v", pnpErr)
		return result, nil // Return unknown, not error — partial data is better than crash
	}

	for _, dev := range pnpDevices {
		result.Devices = append(result.Devices, dev)
	}

	// Step 2: Get-NetAdapter cross-reference
	netAdapters, netErr := runNetAdapterQuery(runner)
	if netErr == nil {
		crossReferenceNetAdapters(result.Devices, netAdapters)
	}

	// Also check Win32_NetworkAdapter
	win32Adapters, _ := runWin32NetworkAdapterQuery(runner)
	crossReferenceWin32Adapters(result.Devices, win32Adapters, &result.Devices)

	// Step 3: netsh mbn
	netshCount, netshErr := runNetshMBN(runner)
	if netshErr == nil && netshCount > 0 {
		if len(result.Devices) == 0 {
			// netsh found something but PnP didn't — add synthetic device
			result.Devices = append(result.Devices, schema.WWANDevice{
				DeviceID:        "netsh-synthetic",
				Name:            "Mobile Broadband Interface (netsh-detected)",
				BusType:         schema.DeviceBusTypeUnknown,
				ConfidenceLevel: schema.WWANLikely,
				DetectionMethod: "netsh-mbn",
			})
		} else {
			// Upgrade confidence of likely devices to confirmed
			for i := range result.Devices {
				if result.Devices[i].ConfidenceLevel == schema.WWANLikely {
					result.Devices[i].ConfidenceLevel = schema.WWANConfirmed
					result.Devices[i].DetectionMethod += "+netsh-mbn"
				}
			}
		}
	}

	// Step 4: Registry check (supplemental — adds possible evidence)
	wwanSvcCount := readWwanSvcCount(runner)
	if wwanSvcCount > 0 && len(result.Devices) == 0 {
		result.Devices = append(result.Devices, schema.WWANDevice{
			DeviceID:        "registry-synthetic",
			Name:            "Mobile Broadband Device (registry-detected)",
			BusType:         schema.DeviceBusTypeUnknown,
			ConfidenceLevel: schema.WWANPossible,
			DetectionMethod: "registry-WwanSvc",
		})
	}

	// Check NDIS registry for PhysicalMediaType=8 (WWAN)
	ndisDevices := readNDISRegistry(runner)
	for _, d := range ndisDevices {
		if len(result.Devices) == 0 {
			result.Devices = append(result.Devices, d)
		} else {
			// Upgrade first likely device if NDIS confirms WWAN media type
			for i := range result.Devices {
				if result.Devices[i].ConfidenceLevel == schema.WWANLikely {
					result.Devices[i].ConfidenceLevel = schema.WWANConfirmed
					result.Devices[i].DetectionMethod += "+registry-NDIS"
				}
			}
		}
	}

	// Step 5: SIM slot detection
	simSlotPresent, simSlotErr := detectSimSlot(runner)
	if simSlotErr == nil {
		result.SimSlotPresent = simSlotPresent
	}

	// Step 6: Determine modem detected
	result.ModemDetected = len(result.Devices) > 0

	// Step 7: Determine overall confidence
	result.Confidence = calculateOverallConfidence(result.Devices)

	// Step 8: Build notes
	result.Notes = buildNotes(result)

	return result, nil
}

// runPnPEntityQuery executes the Win32_PnPEntity sweep and returns detected WWAN devices.
func runPnPEntityQuery(runner powershell.PowerShellRunner) ([]schema.WWANDevice, error) {
	stdout, _, err := runner.Run(pnpWWANScript)
	if err != nil && strings.TrimSpace(stdout) == "" {
		return nil, fmt.Errorf("Win32_PnPEntity query: %w", err)
	}

	rows, parseErr := powershell.NormalizeWMIRows([]byte(stdout))
	if parseErr != nil {
		return nil, fmt.Errorf("parse Win32_PnPEntity: %w", parseErr)
	}

	var devices []schema.WWANDevice
	for _, row := range rows {
		name := powershell.StringField(row, "Name")
		description := powershell.StringField(row, "Description")
		deviceID := powershell.StringField(row, "DeviceID")
		status := powershell.StringField(row, "Status")
		manufacturer := powershell.StringField(row, "Manufacturer")

		// Skip exclusion matches
		if MatchesExclusionPattern(name, description) {
			continue
		}

		// Must either match WWAN patterns OR have a known WWAN vendor ID
		vendorID, productID, busType := extractDeviceIDs(deviceID)
		isKnownVendor := IsKnownWWANVendor(vendorID)
		isWWANName := MatchesWWANPattern(name, description)

		if !isKnownVendor && !isWWANName {
			continue
		}

		errorCode := powershell.IntField(row, "ConfigManagerErrorCode")

		// Determine confidence based on status and error code
		confidence := schema.WWANLikely
		if isKnownVendor && isWWANName && status == "OK" && errorCode == 0 {
			confidence = schema.WWANLikely // Will be upgraded to confirmed if Net adapter also finds it
		} else if errorCode != 0 || status == "Unknown" || status == "Error" {
			confidence = schema.WWANPossible
		}

		detectedVendorName := VendorName(vendorID)
		if detectedVendorName == "" && manufacturer != "" {
			detectedVendorName = manufacturer
		}

		dev := schema.WWANDevice{
			DeviceID:        deviceID,
			Name:            name,
			Description:     description,
			Manufacturer:    detectedVendorName,
			BusType:         busType,
			VendorID:        vendorID,
			ProductID:       productID,
			DriverState:     status,
			ConfidenceLevel: confidence,
			DetectionMethod: "Win32_PnPEntity",
			RawEvidence: map[string]string{
				"status":               status,
				"configManagerErrCode": strconv.Itoa(errorCode),
			},
		}

		devices = append(devices, dev)
	}

	return devices, nil
}

// runNetAdapterQuery executes the Get-NetAdapter query for WWAN interfaces.
func runNetAdapterQuery(runner powershell.PowerShellRunner) ([]map[string]interface{}, error) {
	stdout, _, err := runner.Run(netAdapterScript)
	if err != nil && strings.TrimSpace(stdout) == "" {
		return nil, err
	}
	return powershell.NormalizeWMIRows([]byte(stdout))
}

// runWin32NetworkAdapterQuery queries Win32_NetworkAdapter for mobile broadband adapters.
func runWin32NetworkAdapterQuery(runner powershell.PowerShellRunner) ([]map[string]interface{}, error) {
	stdout, _, err := runner.Run(win32NetworkAdapterScript)
	if err != nil && strings.TrimSpace(stdout) == "" {
		return nil, err
	}
	return powershell.NormalizeWMIRows([]byte(stdout))
}

// crossReferenceNetAdapters upgrades device confidence when Get-NetAdapter confirms
// a matching adapter is active.
func crossReferenceNetAdapters(devices []schema.WWANDevice, adapters []map[string]interface{}) {
	if len(adapters) == 0 {
		return
	}
	for i := range devices {
		for _, adapter := range adapters {
			adapterDesc := strings.ToLower(powershell.StringField(adapter, "InterfaceDescription"))
			mediaType := powershell.StringField(adapter, "MediaType")
			deviceName := strings.ToLower(devices[i].Name)

			// Match by name substring or by WWAN media type
			if strings.Contains(adapterDesc, deviceName[:minStr(len(deviceName), 10)]) ||
				mediaType == "WWAN" ||
				MatchesWWANPattern(adapterDesc, "") {
				devices[i].ConfidenceLevel = schema.WWANConfirmed
				devices[i].DetectionMethod += "+GetNetAdapter"
			}
		}
	}
}

// crossReferenceWin32Adapters handles Win32_NetworkAdapter results.
func crossReferenceWin32Adapters(existing []schema.WWANDevice, adapters []map[string]interface{}, devices *[]schema.WWANDevice) {
	for _, adapter := range adapters {
		name := powershell.StringField(adapter, "Name")
		desc := powershell.StringField(adapter, "Description")

		// Check if already in devices list
		found := false
		for i := range existing {
			if strings.Contains(strings.ToLower(existing[i].Name), strings.ToLower(name)[:minStr(len(name), 10)]) {
				existing[i].DetectionMethod += "+Win32_NetworkAdapter"
				found = true
				break
			}
		}

		if !found && MatchesWWANPattern(name, desc) {
			*devices = append(*devices, schema.WWANDevice{
				DeviceID:        "win32netadapter-" + name,
				Name:            name,
				Description:     desc,
				BusType:         schema.DeviceBusTypeUnknown,
				ConfidenceLevel: schema.WWANLikely,
				DetectionMethod: "Win32_NetworkAdapter",
			})
		}
	}
}

// runNetshMBN runs netsh mbn show interfaces and returns the count of mobile broadband interfaces.
func runNetshMBN(runner powershell.PowerShellRunner) (int, error) {
	stdout, _, err := runner.Run(netshMBNScript)
	if err != nil {
		return 0, err
	}

	output := strings.ToLower(stdout)

	// Parse "There are N mobile broadband interface(s) on the system."
	// Also handle "There is 1 interface on the system"
	if strings.Contains(output, "there are 0") || strings.Contains(output, "no interfaces") {
		return 0, nil
	}
	if strings.Contains(output, "mobile broadband") || strings.Contains(output, "wwan") {
		// Look for a count
		for _, line := range strings.Split(output, "\n") {
			line = strings.TrimSpace(line)
			if strings.Contains(line, "there are") || strings.Contains(line, "there is") {
				// Try to find a digit
				for _, field := range strings.Fields(line) {
					if n, err := strconv.Atoi(field); err == nil {
						return n, nil
					}
				}
				return 1, nil // Assume at least 1 if we can't parse the exact count
			}
		}
		// Found mobile broadband text without explicit count
		return 1, nil
	}

	return 0, nil
}

// readWwanSvcCount reads the WwanSvc registry Enum count.
func readWwanSvcCount(runner powershell.PowerShellRunner) int {
	stdout, _, err := runner.Run(registryWwanSvcScript)
	if err != nil || strings.TrimSpace(stdout) == "" {
		return 0
	}

	rows, parseErr := powershell.NormalizeWMIRows([]byte(stdout))
	if parseErr != nil || len(rows) == 0 {
		return 0
	}

	return powershell.IntField(rows[0], "Count")
}

// readNDISRegistry checks the NDIS registry for adapters with WWAN physical media type (8).
func readNDISRegistry(runner powershell.PowerShellRunner) []schema.WWANDevice {
	stdout, _, err := runner.Run(registryNDISScript)
	if err != nil || strings.TrimSpace(stdout) == "" {
		return nil
	}

	rows, parseErr := powershell.NormalizeWMIRows([]byte(stdout))
	if parseErr != nil {
		return nil
	}

	var devices []schema.WWANDevice
	for _, row := range rows {
		driverDesc := powershell.StringField(row, "DriverDesc")
		if driverDesc == "" {
			continue
		}

		devices = append(devices, schema.WWANDevice{
			DeviceID:        "registry-ndis-" + driverDesc,
			Name:            driverDesc,
			BusType:         schema.DeviceBusTypeUnknown,
			ConfidenceLevel: schema.WWANLikely,
			DetectionMethod: "registry-NDIS",
		})
	}

	return devices
}

// detectSimSlot checks for a SIM slot via Win32_SmartCardReader and PnP entity.
func detectSimSlot(runner powershell.PowerShellRunner) (bool, error) {
	stdout, _, err := runner.Run(smartCardReaderScript)
	if err != nil && strings.TrimSpace(stdout) == "" {
		return false, err
	}

	rows, parseErr := powershell.NormalizeWMIRows([]byte(stdout))
	if parseErr != nil {
		return false, parseErr
	}

	for _, row := range rows {
		name := strings.ToLower(powershell.StringField(row, "Name"))
		if strings.Contains(name, "sim") ||
			strings.Contains(name, "nano-sim") ||
			strings.Contains(name, "wwan") {
			return true, nil
		}
	}

	return false, nil
}

// extractDeviceIDs parses a PnP DeviceID to extract vendor ID, product ID, and bus type.
func extractDeviceIDs(deviceID string) (vendorID, productID string, busType schema.DeviceBusType) {
	if m := usbVIDPID.FindStringSubmatch(deviceID); len(m) == 3 {
		return strings.ToLower(m[1]), strings.ToLower(m[2]), schema.DeviceBusTypeUSB
	}
	if m := pciVENDEV.FindStringSubmatch(deviceID); len(m) == 3 {
		return strings.ToLower(m[1]), strings.ToLower(m[2]), schema.DeviceBusTypePCI
	}
	return "", "", schema.DeviceBusTypeUnknown
}

// calculateOverallConfidence determines the overall confidence from the device list.
// Returns "absent" if no devices found.
func calculateOverallConfidence(devices []schema.WWANDevice) schema.WWANConfidence {
	if len(devices) == 0 {
		return schema.WWANAbsent
	}

	// Return the highest confidence level found across all devices
	best := schema.WWANPossible
	for _, dev := range devices {
		switch dev.ConfidenceLevel {
		case schema.WWANConfirmed:
			return schema.WWANConfirmed // Can't get better than confirmed
		case schema.WWANLikely:
			best = schema.WWANLikely
		}
	}
	return best
}

// buildNotes constructs the human-readable WWAN notes string.
func buildNotes(result *schema.WWANInfo) string {
	if !result.ModemDetected {
		capableKnown := result.CapableChassisKnown != nil && *result.CapableChassisKnown
		if capableKnown {
			return "PSREF confirms chassis supports WWAN option, but no WWAN modem was detected. " +
				"Unit may have shipped without a WWAN card. " +
				"If WWAN is expected, verify BIOS settings: Security > I/O Port Access > Wireless WAN."
		}
		return "No WWAN hardware detected."
	}

	// Build a note listing detected devices
	var names []string
	methods := make(map[string]bool)
	for _, dev := range result.Devices {
		if dev.DeviceID != "netsh-synthetic" && dev.DeviceID != "registry-synthetic" {
			names = append(names, dev.Name)
		}
		for _, m := range strings.Split(dev.DetectionMethod, "+") {
			methods[m] = true
		}
	}

	var methodList []string
	for m := range methods {
		methodList = append(methodList, m)
	}

	note := ""
	if len(names) > 0 {
		note = strings.Join(names, "; ") + " detected"
	} else {
		note = "Mobile broadband hardware detected"
	}
	note += " via " + strings.Join(methodList, "+") + "."

	if result.SimSlotPresent {
		note += " SIM slot present."
	}
	return note
}

// minStr truncates an integer to use as a string index limit.
func minStr(a, b int) int {
	if a < b {
		return a
	}
	return b
}
