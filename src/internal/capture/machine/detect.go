// Package machine implements machine identity capture via WMI.
// It captures SystemSKUNumber, model, serial, and OS identity information.
package machine

import (
	"fmt"
	"strings"

	"github.com/repasscloud/inventory/internal/capture/powershell"
	"github.com/repasscloud/inventory/internal/schema"
)

// oemPlaceholders are WMI values that indicate "not set" — treated as empty.
var oemPlaceholders = []string{
	"system product name",
	"to be filled by o.e.m.",
	"default string",
	"none",
	"n/a",
	"not applicable",
	"unknown",
}

// isOEMPlaceholder returns true if the string is a known OEM placeholder.
func isOEMPlaceholder(s string) bool {
	lower := strings.ToLower(strings.TrimSpace(s))
	for _, p := range oemPlaceholders {
		if lower == p {
			return true
		}
	}
	return false
}

// normalizeField returns the field value or "" if it's an OEM placeholder.
func normalizeField(s string) string {
	s = strings.TrimSpace(s)
	if isOEMPlaceholder(s) {
		return ""
	}
	return s
}

// Detect captures machine identity information using the WMI fallback chain.
// Priority: Win32_ComputerSystem.SystemSKUNumber → SystemProduct.IdentifyingNumber →
//           SystemProduct.Version → BaseBoard.Product
func Detect(runner powershell.PowerShellRunner) (*schema.MachineInfo, error) {
	info := &schema.MachineInfo{
		SKUSource: schema.SKUSourceUnknown,
	}

	// Step 1: Win32_ComputerSystem — primary source
	csRows, err := runner.QueryWMI("Win32_ComputerSystem",
		[]string{"Manufacturer", "Model", "SystemSKUNumber", "DNSHostName", "Name"},
		"", "")
	if err != nil {
		return nil, fmt.Errorf("Win32_ComputerSystem query failed: %w", err)
	}
	if len(csRows) > 0 {
		row := csRows[0]
		info.Manufacturer = normalizeManufacturer(powershell.StringField(row, "Manufacturer"))
		info.Model = normalizeField(powershell.StringField(row, "Model"))
		info.Hostname = powershell.StringField(row, "DNSHostName")
		if info.Hostname == "" {
			info.Hostname = powershell.StringField(row, "Name")
		}

		sku := normalizeField(powershell.StringField(row, "SystemSKUNumber"))
		if sku != "" {
			info.SystemSKUNumber = sku
			info.SKUSource = schema.SKUSourceComputerSystem
		}
	}

	// Step 2: Win32_ComputerSystemProduct — fallback if SKU not yet resolved
	if info.SystemSKUNumber == "" {
		cspRows, err := runner.QueryWMI("Win32_ComputerSystemProduct",
			[]string{"IdentifyingNumber", "Version", "Vendor", "Name"},
			"", "")
		if err == nil && len(cspRows) > 0 {
			row := cspRows[0]

			id := normalizeField(powershell.StringField(row, "IdentifyingNumber"))
			if id != "" {
				info.SystemSKUNumber = id
				info.SKUSource = schema.SKUSourceComputerSystemProduct
			}

			if info.SystemSKUNumber == "" {
				ver := normalizeField(powershell.StringField(row, "Version"))
				if ver != "" {
					info.SystemSKUNumber = ver
					info.SKUSource = schema.SKUSourceComputerSystemVersion
				}
			}

			if info.Manufacturer == "" {
				info.Manufacturer = normalizeManufacturer(powershell.StringField(row, "Vendor"))
			}
		}
	}

	// Step 3: Win32_BaseBoard — last resort for SKU and fallback for model
	if info.SystemSKUNumber == "" || info.Model == "" {
		bbRows, err := runner.QueryWMI("Win32_BaseBoard",
			[]string{"Manufacturer", "Product", "SerialNumber"},
			"", "")
		if err == nil && len(bbRows) > 0 {
			row := bbRows[0]

			if info.SystemSKUNumber == "" {
				product := normalizeField(powershell.StringField(row, "Product"))
				if product != "" {
					info.SystemSKUNumber = product
					info.SKUSource = schema.SKUSourceBaseBoard
				}
			}
		}
	}

	// Step 4: Win32_BIOS — serial number (most reliable source)
	biosRows, err := runner.QueryWMI("Win32_BIOS",
		[]string{"SerialNumber", "Manufacturer", "Version", "SMBIOSBIOSVersion"},
		"", "")
	if err == nil && len(biosRows) > 0 {
		row := biosRows[0]
		serial := normalizeField(powershell.StringField(row, "SerialNumber"))
		if serial != "" {
			info.Serial = serial
		}
	}

	// Lenovo BIOS quirk: newer models report SystemSKUNumber as a descriptor like
	// "LENOVO_MT_21QT_BU_Think_FM_ThinkPad P14s Gen 6" while Model holds the
	// actual MTM part number (e.g. "21QTS0CM00"). Re-map so our schema fields
	// hold the expected values (SKU = MTM, Model = friendly name).
	if mt, modelName := parseLenovoSKUNumber(info.SystemSKUNumber); mt != "" && info.Model != "" {
		info.SystemSKUNumber = info.Model // MTM part number (e.g. 21QTS0CM00)
		if modelName != "" {
			info.Model = modelName // friendly name (e.g. ThinkPad P14s Gen 6)
		}
		// MachineType will be derived from the corrected SystemSKUNumber below.
	}

	// Step 5: Populate derived fields
	if info.SystemSKUNumber != "" && len(info.SystemSKUNumber) >= 4 {
		info.MachineType = info.SystemSKUNumber[:4]
	}

	info.Family = detectFamily(info.Model)

	return info, nil
}

// DetectOS captures OS information via Win32_OperatingSystem.
func DetectOS(runner powershell.PowerShellRunner) (*schema.OSInfo, error) {
	rows, err := runner.QueryWMI("Win32_OperatingSystem",
		[]string{"Caption", "Version", "BuildNumber", "OSArchitecture"},
		"", "")
	if err != nil {
		return nil, fmt.Errorf("Win32_OperatingSystem query failed: %w", err)
	}

	osInfo := &schema.OSInfo{}
	if len(rows) > 0 {
		row := rows[0]
		osInfo.Product = powershell.StringField(row, "Caption")
		osInfo.Version = powershell.StringField(row, "Version")
		osInfo.Build = powershell.IntField(row, "BuildNumber")

		osInfo.ShortName = mapOSShortName(osInfo.Product)
	}

	return osInfo, nil
}

// parseLenovoSKUNumber parses a Lenovo SystemSKUNumber in the format
// "LENOVO_MT_{TYPE}_BU_{BU}_FM_{FriendlyModel}" and returns the machine type
// and model name. Returns ("", "") if the string does not match.
func parseLenovoSKUNumber(s string) (machineType, modelName string) {
	const prefix = "LENOVO_MT_"
	if !strings.HasPrefix(strings.ToUpper(s), prefix) {
		return "", ""
	}
	rest := s[len(prefix):]
	buIdx := strings.Index(rest, "_BU_")
	if buIdx < 0 {
		return "", ""
	}
	machineType = rest[:buIdx]
	rest = rest[buIdx+4:]
	fmIdx := strings.Index(rest, "_FM_")
	if fmIdx < 0 {
		return machineType, ""
	}
	return machineType, strings.TrimSpace(rest[fmIdx+4:])
}

// normalizeManufacturer normalizes common manufacturer strings.
func normalizeManufacturer(s string) string {
	s = strings.TrimSpace(s)
	switch strings.ToUpper(s) {
	case "LENOVO":
		return "Lenovo"
	case "DELL INC.", "DELL INC", "DELL":
		return "Dell"
	case "HP", "HEWLETT-PACKARD", "HEWLETT PACKARD":
		return "HP"
	case "MICROSOFT CORPORATION", "MICROSOFT":
		return "Microsoft"
	case "APPLE INC.", "APPLE":
		return "Apple"
	}
	if isOEMPlaceholder(s) {
		return ""
	}
	return s
}

// detectFamily infers the machine family from the model string.
func detectFamily(model string) string {
	lower := strings.ToLower(model)
	switch {
	case strings.Contains(lower, "thinkpad"):
		return "ThinkPad"
	case strings.Contains(lower, "thinkbook"):
		return "ThinkBook"
	case strings.Contains(lower, "ideapad"):
		return "IdeaPad"
	case strings.Contains(lower, "thinkstation"):
		return "ThinkStation"
	case strings.Contains(lower, "thinkcentre"):
		return "ThinkCentre"
	case strings.Contains(lower, "latitude"):
		return "Latitude"
	case strings.Contains(lower, "inspiron"):
		return "Inspiron"
	case strings.Contains(lower, "xps"):
		return "XPS"
	case strings.Contains(lower, "precision"):
		return "Precision"
	case strings.Contains(lower, "probook"):
		return "ProBook"
	case strings.Contains(lower, "elitebook"):
		return "EliteBook"
	case strings.Contains(lower, "surface"):
		return "Surface"
	}
	return ""
}

// mapOSShortName maps Windows product name strings to short display names.
func mapOSShortName(product string) string {
	lower := strings.ToLower(product)
	switch {
	case strings.Contains(lower, "windows 11") && strings.Contains(lower, "pro"):
		return "Win11 Pro"
	case strings.Contains(lower, "windows 11") && strings.Contains(lower, "home"):
		return "Win11 Home"
	case strings.Contains(lower, "windows 11"):
		return "Win11"
	case strings.Contains(lower, "windows 10") && strings.Contains(lower, "pro"):
		return "Win10 Pro"
	case strings.Contains(lower, "windows 10") && strings.Contains(lower, "home"):
		return "Win10 Home"
	case strings.Contains(lower, "windows 10"):
		return "Win10"
	case strings.Contains(lower, "windows server 2022"):
		return "Server 2022"
	case strings.Contains(lower, "windows server 2019"):
		return "Server 2019"
	}
	return product
}
