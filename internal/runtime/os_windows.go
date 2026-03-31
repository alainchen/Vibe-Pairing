//go:build windows

package runtime

import (
	"log"
	"os/exec"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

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
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		log.Printf("[OS Binding] CreateJobObject failed: %v", err)
		return err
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
		windows.CloseHandle(job)
		return err
	}

	hProcess, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(pid))
	if err != nil {
		log.Printf("[OS Binding] OpenProcess failed for pid %d: %v", pid, err)
		return err
	}
	defer windows.CloseHandle(hProcess)

	err = windows.AssignProcessToJobObject(job, hProcess)
	if err != nil {
		log.Printf("[OS Binding] AssignProcessToJobObject failed: %v", err)
		return err
	}

	// Deliberately keep 'job' handle open. Kernel will close it when parent exits/crashes, taking the child with it.
	return nil
}
