// Package display implements display/monitor detection via WMI.
package display

import (
	"fmt"
	"math"
	"strings"

	"github.com/repasscloud/inventory/internal/capture/powershell"
	"github.com/repasscloud/inventory/internal/schema"
)

// Detect captures display information from Win32_VideoController and WmiMonitorBasicDisplayParams.
func Detect(runner powershell.PowerShellRunner) (*schema.DisplayInfo, error) {
	info := &schema.DisplayInfo{}

	// Query Win32_VideoController for resolution and refresh rate
	vcRows, err := runner.QueryWMI("Win32_VideoController",
		[]string{"CurrentHorizontalResolution", "CurrentVerticalResolution", "CurrentRefreshRate"},
		"", "")
	if err == nil && len(vcRows) > 0 {
		row := vcRows[0]
		hRes := powershell.IntField(row, "CurrentHorizontalResolution")
		vRes := powershell.IntField(row, "CurrentVerticalResolution")
		if hRes > 0 && vRes > 0 {
			info.MaxResolution = fmt.Sprintf("%dx%d", hRes, vRes)
		}
		refresh := powershell.IntField(row, "CurrentRefreshRate")
		if refresh > 0 {
			info.RefreshHz = refresh
		}
	}

	// Query WmiMonitorBasicDisplayParams for physical size (EDID data)
	const monitorScript = `
try {
  Get-WmiObject -Namespace root\WMI -Class WmiMonitorBasicDisplayParams -ErrorAction Stop |
  Select-Object MaxHorizontalImageSize, MaxVerticalImageSize |
  ConvertTo-Json -Depth 2
} catch { '[]' }
`
	stdout, _, runErr := runner.Run(monitorScript)
	if runErr == nil && strings.TrimSpace(stdout) != "" {
		rows, parseErr := powershell.NormalizeWMIRows([]byte(stdout))
		if parseErr == nil && len(rows) > 0 {
			// WMI lists all connected monitors (internal + external docks/HDMI).
			// Prefer the built-in laptop panel by selecting the first monitor whose
			// diagonal falls in the 10"–27" range. Fall back to row[0] if none qualify.
			hCm, vCm := 0, 0
			for _, row := range rows {
				h := powershell.IntField(row, "MaxHorizontalImageSize")
				v := powershell.IntField(row, "MaxVerticalImageSize")
				if h <= 0 || v <= 0 {
					continue
				}
				hMmF := float64(h * 10)
				vMmF := float64(v * 10)
				diagIn := math.Sqrt(hMmF*hMmF+vMmF*vMmF) / 25.4
				if diagIn >= 10 && diagIn <= 27 {
					hCm, vCm = h, v
					break
				}
			}
			if hCm == 0 {
				hCm = powershell.IntField(rows[0], "MaxHorizontalImageSize")
				vCm = powershell.IntField(rows[0], "MaxVerticalImageSize")
			}
			if hCm > 0 && vCm > 0 {
				hMm := hCm * 10
				vMm := vCm * 10
				info.WidthMm = hMm
				info.HeightMm = vMm
				diagMm := math.Sqrt(float64(hMm*hMm + vMm*vMm))
				diagIn := diagMm / 25.4
				info.SizeInches = math.Round(diagIn*10) / 10
			}
		}
	}

	// Touchscreen detection via HID multitouch
	// TODO: implement via Win32_PnPEntity search for "HID-compliant touch screen"

	return info, nil
}
