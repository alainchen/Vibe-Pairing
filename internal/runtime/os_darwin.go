//go:build darwin

package runtime

import (
	"os/exec"
	"syscall"
)

// BindToOSKillSwitch uses Setpgid on macOS to create a new process group.
func BindToOSKillSwitch(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Setpgid = true
}

// AssignProcessToOSKillSwitch is a no-op on macOS. macOS handles process deaths differently, relying on Context cancellation.
func AssignProcessToOSKillSwitch(pid int) error {
	return nil
}
