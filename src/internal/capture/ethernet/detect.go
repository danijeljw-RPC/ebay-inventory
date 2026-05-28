// Package ethernet implements Ethernet adapter detection via Win32_NetworkAdapter.
package ethernet

import (
	"strings"

	"github.com/repasscloud/inventory/internal/capture/powershell"
	"github.com/repasscloud/inventory/internal/schema"
)

// virtualPatterns are name substrings that indicate a virtual/software adapter to exclude.
var virtualPatterns = []string{
	"virtual",
	"hyper-v",
	"vmware",
	"vpn",
	"tap",
	"loopback",
	"bluetooth",
	"wan miniport",
	"ras",
	"ppp",
	"pptp",
	"l2tp",
	"sstp",
	"ndis",
	"teredo",
	"isatap",
	"6to4",
	"microsoft kernel debug",
	"remote desktop",
}

// isVirtual returns true if the adapter name suggests a virtual/software adapter.
func isVirtual(name string) bool {
	lower := strings.ToLower(name)
	for _, p := range virtualPatterns {
		if strings.Contains(lower, p) {
			return true
		}
	}
	return false
}

// inferSpeed infers the maximum speed in Mbps from the adapter name.
func inferSpeed(name string) int {
	lower := strings.ToLower(name)
	switch {
	case strings.Contains(lower, "10gbe") || strings.Contains(lower, "10gig") || strings.Contains(lower, "10gb"):
		return 10000
	case strings.Contains(lower, "2.5gbe") || strings.Contains(lower, "2.5g") || strings.Contains(lower, "2500"):
		return 2500
	case strings.Contains(lower, "gigabit") || strings.Contains(lower, "gbe") || strings.Contains(lower, "1gb"):
		return 1000
	case strings.Contains(lower, "fast") || strings.Contains(lower, "100mb"):
		return 100
	}
	return 0
}

// extractVendor extracts a normalised Ethernet vendor name.
func extractVendor(name string) string {
	lower := strings.ToLower(name)
	switch {
	case strings.Contains(lower, "intel"):
		return "Intel"
	case strings.Contains(lower, "realtek"):
		return "Realtek"
	case strings.Contains(lower, "broadcom"):
		return "Broadcom"
	case strings.Contains(lower, "killer"):
		return "Killer (Rivet Networks)"
	case strings.Contains(lower, "atheros") || strings.Contains(lower, "qualcomm"):
		return "Qualcomm"
	case strings.Contains(lower, "marvell"):
		return "Marvell"
	}
	return ""
}

// isEthernetAdapter returns true if the adapter is a physical Ethernet (802.3) adapter.
func isEthernetAdapter(adapterType, pnpDeviceID string) bool {
	lower := strings.ToLower(adapterType)
	pnpLower := strings.ToLower(pnpDeviceID)

	// Exclude ROOT\\ devices (virtual/software adapters in PNP tree).
	if strings.HasPrefix(pnpLower, "root\\") {
		return false
	}

	// AdapterType 0 = Ethernet 802.3
	// Also accept empty type if it's not a wireless type.
	if strings.Contains(lower, "ethernet") || strings.Contains(lower, "802.3") {
		return true
	}

	// If PNP DeviceID starts with PCI, it's almost certainly a physical NIC.
	if strings.HasPrefix(pnpLower, "pci\\") {
		return true
	}

	return false
}

// Detect queries Win32_NetworkAdapter for physical Ethernet adapters.
// Returns an EthernetInfo struct. If no Ethernet adapter is found, Present is false.
func Detect(runner powershell.PowerShellRunner) (*schema.EthernetInfo, error) {
	info := &schema.EthernetInfo{}

	rows, err := runner.QueryWMI("Win32_NetworkAdapter",
		[]string{"Name", "Description", "AdapterType", "AdapterTypeId", "PNPDeviceID", "MaxSpeed"},
		"", "")
	if err != nil {
		// Graceful degradation.
		return info, nil
	}

	for _, row := range rows {
		name := strings.TrimSpace(powershell.StringField(row, "Name"))
		adapterType := powershell.StringField(row, "AdapterType")
		adapterTypeId := powershell.IntField(row, "AdapterTypeId")
		pnpDeviceID := powershell.StringField(row, "PNPDeviceID")

		if name == "" {
			continue
		}
		if isVirtual(name) {
			continue
		}

		// AdapterTypeId 0 = Ethernet 802.3.
		if adapterTypeId != 0 && !isEthernetAdapter(adapterType, pnpDeviceID) {
			continue
		}
		if adapterTypeId == 9 { // Wireless — skip.
			continue
		}

		// Infer speed from name if MaxSpeed is not available.
		speed := inferSpeed(name)
		if speed == 0 {
			// Check MaxSpeed from WMI (may be in bps).
			maxSpeedBps := powershell.Int64Field(row, "MaxSpeed")
			if maxSpeedBps > 0 {
				speed = int(maxSpeedBps / 1_000_000)
			}
		}
		if speed == 0 {
			// Default assumption for modern laptops.
			speed = 1000
		}

		info.Present = true
		info.AdapterName = name
		info.SpeedMbps = speed
		_ = extractVendor(name)
		return info, nil
	}

	return info, nil
}
