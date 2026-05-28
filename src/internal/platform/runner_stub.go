//go:build !windows

// Package platform provides platform-specific helpers for the inventory tool.
package platform

import (
	"github.com/repasscloud/inventory/internal/capture/powershell"
)

// NewPlatformRunner panics on non-Windows.
// Callers MUST check runtime.GOOS == "windows" before calling this.
func NewPlatformRunner() powershell.PowerShellRunner {
	panic("NewPlatformRunner called on non-Windows platform — caller must guard with runtime.GOOS check")
}
