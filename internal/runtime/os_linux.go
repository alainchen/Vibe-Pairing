//go:build linux

package runtime

import (
	"os/exec"
	"syscall"
)

// BindToOSKillSwitch uses Linux prctl(PR_SET_PDEATHSIG) to auto-kill child if parent dies.
func BindToOSKillSwitch(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Pdeathsig = syscall.SIGKILL
	cmd.SysProcAttr.Setpgid = true
}

// AssignProcessToOSKillSwitch is a no-op on Linux because Pdeathsig handles it pre-execution in BindToOSKillSwitch.
func AssignProcessToOSKillSwitch(pid int) error {
	return nil
}
