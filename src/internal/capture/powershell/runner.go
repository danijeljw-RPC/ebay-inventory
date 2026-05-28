// Package powershell provides the PowerShellRunner interface and implementations
// for executing PowerShell scripts and WMI queries from Go.
//
// The interface abstraction is the core testability mechanism: all capture modules
// accept a PowerShellRunner parameter, allowing mock responses to be injected in tests
// without real WMI access.
package powershell

import (
	"encoding/json"
	"fmt"
	"strings"
)

// PowerShellRunner abstracts PowerShell execution for testability.
// Real Windows implementation: runner_windows.go
// Mock for tests: runner_mock.go
type PowerShellRunner interface {
	// Run executes an arbitrary PowerShell script and returns stdout, stderr, and any error.
	Run(script string) (stdout string, stderr string, err error)

	// QueryWMI executes a WMI query using Get-CimInstance, returning parsed rows.
	// class: WMI class name (e.g. "Win32_Processor")
	// fields: properties to select (nil or empty = select all)
	// where: optional WHERE clause (empty = no filter)
	// namespace: WMI namespace (empty = default "root\cimv2")
	QueryWMI(class string, fields []string, where string, namespace string) ([]map[string]interface{}, error)

	// RunAndParseJSON executes a script that produces JSON output and unmarshals it into target.
	// target must be a pointer (typically *[]map[string]interface{} or a typed struct pointer).
	RunAndParseJSON(script string, target interface{}) error
}

// NormalizeWMIRows ensures WMI output is always a []map[string]interface{}.
// PowerShell ConvertTo-Json produces a JSON object (not array) when exactly one WMI object
// is returned. This function normalizes single-object output to a one-element slice.
func NormalizeWMIRows(raw []byte) ([]map[string]interface{}, error) {
	raw = trimBOM(raw)
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return []map[string]interface{}{}, nil
	}

	// Try array first
	if strings.HasPrefix(trimmed, "[") {
		var rows []map[string]interface{}
		if err := json.Unmarshal([]byte(trimmed), &rows); err != nil {
			return nil, fmt.Errorf("unmarshal WMI array: %w", err)
		}
		return rows, nil
	}

	// Try single object
	if strings.HasPrefix(trimmed, "{") {
		var row map[string]interface{}
		if err := json.Unmarshal([]byte(trimmed), &row); err != nil {
			return nil, fmt.Errorf("unmarshal WMI object: %w", err)
		}
		return []map[string]interface{}{row}, nil
	}

	return nil, fmt.Errorf("unexpected WMI JSON output (not object or array): %s", trimmed[:minInt(len(trimmed), 100)])
}

// StringField extracts a string field from a WMI row map, returning "" if absent or null.
func StringField(row map[string]interface{}, key string) string {
	v, ok := row[key]
	if !ok || v == nil {
		return ""
	}
	s, _ := v.(string)
	return strings.TrimSpace(s)
}

// IntField extracts an integer field from a WMI row map, returning 0 if absent or wrong type.
func IntField(row map[string]interface{}, key string) int {
	v, ok := row[key]
	if !ok || v == nil {
		return 0
	}
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case int64:
		return int(n)
	}
	return 0
}

// Int64Field extracts an int64 field from a WMI row map.
func Int64Field(row map[string]interface{}, key string) int64 {
	v, ok := row[key]
	if !ok || v == nil {
		return 0
	}
	switch n := v.(type) {
	case float64:
		return int64(n)
	case int:
		return int64(n)
	case int64:
		return n
	}
	return 0
}

// Float64Field extracts a float64 field from a WMI row map, returning 0 if absent or wrong type.
func Float64Field(row map[string]interface{}, key string) float64 {
	v, ok := row[key]
	if !ok || v == nil {
		return 0
	}
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case int64:
		return float64(n)
	}
	return 0
}

// BoolField extracts a boolean field from a WMI row map.
func BoolField(row map[string]interface{}, key string) bool {
	v, ok := row[key]
	if !ok || v == nil {
		return false
	}
	b, _ := v.(bool)
	return b
}

// BuildWMIScript builds a PowerShell Get-CimInstance script that returns JSON.
func BuildWMIScript(class string, fields []string, where string, namespace string) string {
	ns := namespace
	if ns == "" {
		ns = "root\\cimv2"
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Get-CimInstance -Namespace '%s' -ClassName '%s' -ErrorAction SilentlyContinue", ns, class))

	if where != "" {
		sb.WriteString(fmt.Sprintf(" -Filter '%s'", where))
	}

	if len(fields) > 0 {
		sb.WriteString(" | Select-Object ")
		sb.WriteString(strings.Join(fields, ", "))
	}

	sb.WriteString(" | ConvertTo-Json -Depth 3")
	return sb.String()
}

// trimBOM removes a UTF-8 BOM if present (PowerShell sometimes emits this).
func trimBOM(b []byte) []byte {
	if len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {
		return b[3:]
	}
	return b
}

// minInt returns the minimum of two integers.
// Named to avoid collision with Go 1.21+ builtin min.
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
