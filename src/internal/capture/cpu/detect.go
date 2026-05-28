// Package cpu implements CPU detection via Win32_Processor.
package cpu

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/repasscloud/inventory/internal/capture/powershell"
	"github.com/repasscloud/inventory/internal/schema"
)

// redundantPatterns are regex patterns to remove from CPU names for clean display.
var redundantPatterns = []*regexp.Regexp{
	regexp.MustCompile(`\(R\)`),
	regexp.MustCompile(`\(TM\)`),
	regexp.MustCompile(`\s+CPU\s+`),
	regexp.MustCompile(`\s+@\s+[\d.]+GHz`),
	regexp.MustCompile(`\s{2,}`), // collapse multiple spaces
}

// NormalizeCPUName cleans up a raw Win32_Processor.Name string.
// Removes "(R)", "(TM)", " CPU", "@ NNGHz", and collapses whitespace.
func NormalizeCPUName(raw string) string {
	result := raw
	for _, p := range redundantPatterns {
		result = p.ReplaceAllString(result, " ")
	}
	return strings.TrimSpace(result)
}

// Detect queries Win32_Processor and returns CPU information.
func Detect(runner powershell.PowerShellRunner) (*schema.CPUInfo, error) {
	rows, err := runner.QueryWMI("Win32_Processor",
		[]string{"Name", "NumberOfCores", "NumberOfLogicalProcessors", "MaxClockSpeed", "SocketDesignation"},
		"", "")
	if err != nil {
		return nil, fmt.Errorf("Win32_Processor query: %w", err)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("no CPU found")
	}

	row := rows[0]
	return &schema.CPUInfo{
		Name:              NormalizeCPUName(powershell.StringField(row, "Name")),
		Cores:             powershell.IntField(row, "NumberOfCores"),
		Threads:           powershell.IntField(row, "NumberOfLogicalProcessors"),
		MaxClockMHz:       powershell.IntField(row, "MaxClockSpeed"),
		SocketDesignation: powershell.StringField(row, "SocketDesignation"),
	}, nil
}
