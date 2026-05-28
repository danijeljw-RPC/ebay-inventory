//go:build windows

package powershell

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

// WindowsRunner is the real PowerShell runner for Windows.
// It spawns powershell.exe subprocesses and captures JSON output.
// All WMI queries use Get-CimInstance with ConvertTo-Json.
type WindowsRunner struct{}

// NewWindowsRunner creates a new WindowsRunner.
func NewWindowsRunner() PowerShellRunner {
	return &WindowsRunner{}
}

// Run executes a PowerShell script and returns stdout, stderr, and any error.
// Uses -NonInteractive -NoProfile -ExecutionPolicy Bypass to minimize overhead.
func (r *WindowsRunner) Run(script string) (string, string, error) {
	cmd := exec.Command(
		"powershell.exe",
		"-NonInteractive",
		"-NoProfile",
		"-ExecutionPolicy", "Bypass",
		"-Command", script,
	)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	stdoutStr := stdout.String()
	stderrStr := stderr.String()

	if err != nil {
		// Non-zero exit is common for queries that return no results.
		// Return the error but also return stdout/stderr for diagnostics.
		return stdoutStr, stderrStr, fmt.Errorf("powershell exit: %w (stderr: %s)", err, strings.TrimSpace(stderrStr))
	}

	return stdoutStr, stderrStr, nil
}

// QueryWMI executes a WMI query using Get-CimInstance and returns parsed rows.
// Single-object results are normalized to a one-element slice.
func (r *WindowsRunner) QueryWMI(class string, fields []string, where string, namespace string) ([]map[string]interface{}, error) {
	script := BuildWMIScript(class, fields, where, namespace)

	stdout, _, err := r.Run(script)
	if err != nil {
		// WMI queries often exit non-zero when no instances found — treat as empty, not error.
		if strings.TrimSpace(stdout) == "" {
			return []map[string]interface{}{}, nil
		}
		// If we got some stdout despite error, attempt parse.
	}

	return NormalizeWMIRows([]byte(stdout))
}

// RunAndParseJSON executes a script and unmarshals JSON output into target.
func (r *WindowsRunner) RunAndParseJSON(script string, target interface{}) error {
	stdout, _, err := r.Run(script)
	if err != nil && strings.TrimSpace(stdout) == "" {
		return fmt.Errorf("powershell: %w", err)
	}

	trimmed := strings.TrimSpace(stdout)
	if trimmed == "" || trimmed == "null" {
		return nil
	}

	if err := json.Unmarshal([]byte(trimmed), target); err != nil {
		return fmt.Errorf("parse PowerShell JSON output: %w", err)
	}
	return nil
}
