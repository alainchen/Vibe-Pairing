//go:build !windows
package sysutil

import (
	"os/exec"
)

// HideCmdWindow is a no-op on non-Windows platforms.
func HideCmdWindow(cmd *exec.Cmd) {
	// Not applicable outside Windows
}
