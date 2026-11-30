//go:build windows

package runtime

import (
	"log"
	"os/exec"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	osKillSwitchJobMu sync.Mutex
	osKillSwitchJob   windows.Handle
)

func getOrCreateKillSwitchJob() (windows.Handle, error) {
	osKillSwitchJobMu.Lock()
	defer osKillSwitchJobMu.Unlock()

	if osKillSwitchJob != 0 {
		return osKillSwitchJob, nil
	}

	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		log.Printf("[OS Binding] CreateJobObject failed: %v", err)
		return 0, err
	}

	var info windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE

	_, err = windows.SetInformationJobObject(
		job,
		windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)),
		uint32(unsafe.Sizeof(info)),
	)
	if err != nil {
		log.Printf("[OS Binding] SetInformationJobObject failed: %v", err)
		_ = windows.CloseHandle(job)
		return 0, err
	}

	// Keep a single process-wide job handle open; kernel closes it on parent exit/crash,
	// terminating all assigned child processes without leaking a new handle per restart.
	osKillSwitchJob = job
	return osKillSwitchJob, nil
}

// BindToOSKillSwitch on Windows injects creation flags to isolate the process window.
func BindToOSKillSwitch(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	// Prevent console popup
	cmd.SysProcAttr.CreationFlags |= windows.CREATE_NO_WINDOW
}

// AssignProcessToOSKillSwitch MUST be called immediately after cmd.Start().
func AssignProcessToOSKillSwitch(pid int) error {
	job, err := getOrCreateKillSwitchJob()
	if err != nil {
		return err
	}

	hProcess, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(pid))
	if err != nil {
		log.Printf("[OS Binding] OpenProcess failed for pid %d: %v", pid, err)
		return err
	}
	defer windows.CloseHandle(hProcess)

	if err := windows.AssignProcessToJobObject(job, hProcess); err != nil {
		log.Printf("[OS Binding] AssignProcessToJobObject failed: %v", err)
		return err
	}

	return nil
}
