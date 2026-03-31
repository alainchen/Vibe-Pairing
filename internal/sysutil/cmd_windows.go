//go:build windows
package sysutil

import (
	"os/exec"
	"syscall"
)

// HideCmdWindow sets the SysProcAttr flag to prevent a console window from popping up on Windows.
func HideCmdWindow(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.HideWindow = true
}
