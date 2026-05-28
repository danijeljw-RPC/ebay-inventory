// Package battery implements battery detection via Win32_Battery and root\WMI namespace.
//
// Battery data comes from multiple WMI classes in different namespaces:
//   - Win32_Battery (root\cimv2): basic charge status
//   - BatteryStaticData (root\wmi): design capacity in mWh
//   - BatteryFullChargedCapacity (root\wmi): current full charge capacity in mWh
//   - BatteryCycleCount (root\wmi): charge cycle count
//
// The root\wmi classes often require Administrator privileges and may fail on
// standard user sessions. All failures are handled gracefully.
package battery

import (
	"fmt"
	"math"
	"strings"

	"github.com/repasscloud/inventory/internal/capture/powershell"
	"github.com/repasscloud/inventory/internal/schema"
)

// batteryStaticDataScript queries root\WMI BatteryStaticData.
const batteryStaticDataScript = `
try {
  Get-WmiObject -Namespace root\WMI -Class BatteryStaticData -ErrorAction Stop |
  Select-Object DesignedCapacity, DeviceName |
  ConvertTo-Json -Depth 2
} catch { '{}' }
`

// batteryFullChargeScript queries root\WMI BatteryFullChargedCapacity.
const batteryFullChargeScript = `
try {
  Get-WmiObject -Namespace root\WMI -Class BatteryFullChargedCapacity -ErrorAction Stop |
  Select-Object FullChargedCapacity |
  ConvertTo-Json -Depth 2
} catch { '{}' }
`

// batteryCycleCountScript queries root\WMI BatteryCycleCount.
const batteryCycleCountScript = `
try {
  Get-WmiObject -Namespace root\WMI -Class BatteryCycleCount -ErrorAction Stop |
  Select-Object CycleCount |
  ConvertTo-Json -Depth 2
} catch { '{}' }
`

// calculateHealthPct computes health percent, clamped to [0, 100].
func calculateHealthPct(designMWh, fullMWh int) float64 {
	if designMWh <= 0 || fullMWh <= 0 {
		return 0
	}
	pct := float64(fullMWh) / float64(designMWh) * 100
	// Clamp to [0, 100] — newer batteries sometimes report > design capacity.
	pct = math.Min(100, math.Max(0, pct))
	return math.Round(pct*100) / 100
}

// chemistryCode maps Win32_Battery.Chemistry integer to a string.
func chemistryCode(code int) string {
	switch code {
	case 1:
		return "Other"
	case 2:
		return "Unknown"
	case 3:
		return "Lead Acid"
	case 4:
		return "Nickel Cadmium"
	case 5:
		return "Nickel Metal Hydride"
	case 6:
		return "LIon"
	case 7:
		return "Zinc Air"
	case 8:
		return "LiPolymer"
	}
	return ""
}

// Detect queries battery information from multiple WMI sources.
// Gracefully handles failures from restricted root\WMI queries.
// Returns BatteryInfo with Present=false for desktops (Win32_Battery returns empty).
func Detect(runner powershell.PowerShellRunner) (*schema.BatteryInfo, error) {
	info := &schema.BatteryInfo{}
	var sourceParts []string

	// Step 1: Win32_Battery for basic info and presence detection.
	rows, err := runner.QueryWMI("Win32_Battery",
		[]string{"Name", "EstimatedChargeRemaining", "BatteryStatus", "Chemistry"},
		"", "")
	if err == nil && len(rows) > 0 {
		info.Present = true
		row := rows[0]
		info.CurrentChargePercent = powershell.IntField(row, "EstimatedChargeRemaining")
		batteryStatus := powershell.IntField(row, "BatteryStatus")
		// BatteryStatus == 2 means AC power and charging.
		info.IsCharging = batteryStatus == 2
		chemistry := powershell.IntField(row, "Chemistry")
		if chem := chemistryCode(chemistry); chem != "" {
			info.Chemistry = chem
		}
		sourceParts = append(sourceParts, "Win32_Battery")
	}

	// If Win32_Battery returned nothing, machine is a desktop — return early.
	if !info.Present {
		return info, nil
	}

	// Step 2: root\WMI BatteryStaticData — design capacity.
	var staticResult map[string]interface{}
	if err := runner.RunAndParseJSON(batteryStaticDataScript, &staticResult); err == nil {
		if cap, ok := staticResult["DesignedCapacity"]; ok && cap != nil {
			switch v := cap.(type) {
			case float64:
				info.DesignCapacitymWh = int(v)
				sourceParts = append(sourceParts, "BatteryStaticData")
			case int64:
				info.DesignCapacitymWh = int(v)
				sourceParts = append(sourceParts, "BatteryStaticData")
			}
		}
	}

	// Step 3: root\WMI BatteryFullChargedCapacity.
	var fullChargeResult map[string]interface{}
	if err := runner.RunAndParseJSON(batteryFullChargeScript, &fullChargeResult); err == nil {
		if cap, ok := fullChargeResult["FullChargedCapacity"]; ok && cap != nil {
			switch v := cap.(type) {
			case float64:
				info.FullChargeCapacitymWh = int(v)
				sourceParts = append(sourceParts, "BatteryFullChargedCapacity")
			case int64:
				info.FullChargeCapacitymWh = int(v)
				sourceParts = append(sourceParts, "BatteryFullChargedCapacity")
			}
		}
	}

	// Step 4: root\WMI BatteryCycleCount.
	var cycleResult map[string]interface{}
	if err := runner.RunAndParseJSON(batteryCycleCountScript, &cycleResult); err == nil {
		if count, ok := cycleResult["CycleCount"]; ok && count != nil {
			switch v := count.(type) {
			case float64:
				info.CycleCount = int(v)
				sourceParts = append(sourceParts, "BatteryCycleCount")
			case int64:
				info.CycleCount = int(v)
				sourceParts = append(sourceParts, "BatteryCycleCount")
			}
		}
	}

	// Step 5: Compute health.
	if info.DesignCapacitymWh > 0 && info.FullChargeCapacitymWh > 0 {
		info.HealthPct = calculateHealthPct(info.DesignCapacitymWh, info.FullChargeCapacitymWh)
	}

	info.Source = fmt.Sprintf("sources: %s", strings.Join(sourceParts, ", "))

	return info, nil
}
