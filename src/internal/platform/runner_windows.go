//go:build windows

// Package platform provides platform-specific helpers for the inventory tool.
package platform

import (
	"github.com/repasscloud/inventory/internal/capture/powershell"
)

// NewPlatformRunner returns a Windows PowerShellRunner.
// Callers MUST check runtime.GOOS == "windows" before calling this.
func NewPlatformRunner() powershell.PowerShellRunner {
	return powershell.NewWindowsRunner()
}
