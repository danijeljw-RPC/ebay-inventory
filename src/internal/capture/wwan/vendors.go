// Package wwan implements multi-method WWAN modem detection.
package wwan

import "strings"

// knownWWANVendors maps USB/PCI vendor IDs (lowercase hex, 4 digits) to vendor names.
// These are definitive WWAN modem vendors — a device with any of these vendor IDs
// and no exclusion pattern match should be classified as at least "likely" WWAN.
var knownWWANVendors = map[string]string{
	"1199": "Sierra Wireless",
	"2cb7": "Fibocom",
	"1bc7": "Telit",
	"05c6": "Qualcomm",
	"12d1": "Huawei",
	"0bdb": "Ericsson/MediaTek",
	"413c": "Dell Wireless",
	"2c7c": "Quectel",
	"1e0e": "Longsung",
	"19d2": "ZTE",
}

// VendorName returns the vendor name for a known vendor ID, or "" if unknown.
// vendorID should be the hex string extracted from a PnP DeviceID (e.g. "1199").
func VendorName(vendorID string) string {
	return knownWWANVendors[strings.ToLower(vendorID)]
}

// IsKnownWWANVendor returns true if the given vendor ID is in the known WWAN vendor list.
func IsKnownWWANVendor(vendorID string) bool {
	_, ok := knownWWANVendors[strings.ToLower(vendorID)]
	return ok
}

// wwanNamePatterns are substrings that suggest a device is a WWAN modem when found in
// Win32_PnPEntity.Name or .Description. Case-insensitive matching is applied.
var wwanNamePatterns = []string{
	"wwan",
	"wireless wan",
	"lte-a",
	"lte advanced",
	" lte",
	"mobile broadband",
	"cellular",
	"sierra wireless",
	"fibocom",
	"ericsson",
	"qualcomm mdm",
	"em7455",
	"em7345",
	"em7430",
	"em7305",
	"em7360",
	"l850",
	"fm350",
	"fm101",
	"dw5811",
	"dw5821",
	"dw5580",
	"ln940",
	"le910",
	"me906",
	"h5321gw",
	"n5321",
	"4g modem",
	"5g modem",
	"mobile lte",
}

// exclusionPatterns are substrings that indicate a device is NOT a WWAN modem,
// even if it matches a WWAN pattern. Applied before WWAN matching.
var exclusionPatterns = []string{
	"bluetooth",
	"wi-fi",
	"wifi",
	"wireless lan",
	"wlan",
	"gps",
	"gnss",
	"global navigation",
	"location sensor",
	"virtual",
	"vmware",
	"hyper-v",
	"virtualbox",
	"tap ",
	"rndis",
	"remote ndis",
	"gadget",
	"loopback",
	"tunnel",
}

// MatchesWWANPattern returns true if the name/description matches a WWAN pattern
// AND does not match any exclusion pattern.
func MatchesWWANPattern(name, description string) bool {
	combined := strings.ToLower(name + " " + description)

	// Check exclusions first
	for _, excl := range exclusionPatterns {
		if strings.Contains(combined, excl) {
			return false
		}
	}

	// Check WWAN patterns
	for _, pattern := range wwanNamePatterns {
		if strings.Contains(combined, pattern) {
			return true
		}
	}
	return false
}

// MatchesExclusionPattern returns true if the name/description matches an exclusion pattern.
func MatchesExclusionPattern(name, description string) bool {
	combined := strings.ToLower(name + " " + description)
	for _, excl := range exclusionPatterns {
		if strings.Contains(combined, excl) {
			return true
		}
	}
	return false
}

// IsIntelIntegratedModem returns true for the Intel XMM 7360 and similar integrated
// modems which are NOT standalone WWAN cards. These still count as WWAN capability
// but are handled differently in the listing.
func IsIntelIntegratedModem(name, deviceID string) bool {
	nameLower := strings.ToLower(name)
	return strings.Contains(nameLower, "xmm 7360") ||
		strings.Contains(nameLower, "xmm7360") ||
		strings.Contains(strings.ToLower(deviceID), "pci\\ven_8086") &&
			strings.Contains(nameLower, "lte")
}
