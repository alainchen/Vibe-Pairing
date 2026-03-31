package runtime

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// TestOSProcessBinding validates the OS-level Job Object (Windows) or Pdeathsig (Linux).
// It does NOT require a proxy server or sing-box. It works by making the test binary launch itself.
// NOTE: Skipped on macOS because macOS lacks PR_SET_PDEATHSIG. The Setpgid-only approach
// does not guarantee child auto-termination on parent crash. TODO: implement kqueue EVFILT_PROC.
func TestOSProcessBinding(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip("macOS lacks PR_SET_PDEATHSIG; child auto-kill requires kqueue (not yet implemented)")
	}
	// If we are invoked as the Crashing Parent
	if os.Getenv("BE_CRASHING_PARENT") == "1" {
		runCrashingParent()
		return
	}
	// If we are invoked as the Dummy Child
	if os.Getenv("BE_CHILD_SLEEPER") == "1" {
		runChildSleeper()
		return
	}

	// 1. We are the Main Test Runner. We start the "Crashing Parent"
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	tempDir := t.TempDir()
	pidFile := filepath.Join(tempDir, "child.pid")

	cmd := exec.Command(exe, "-test.run=TestOSProcessBinding")
	cmd.Env = append(os.Environ(), "BE_CRASHING_PARENT=1", "TEST_PID_FILE="+pidFile)

	// Start the parent
	err = cmd.Start()
	if err != nil {
		t.Fatalf("Failed to start crashing parent: %v", err)
	}

	// Wait for the parent to do its work and inevitably "crash"
	_ = cmd.Wait()

	// 2. Wait a moment for OS kernel to reap processes after parent death
	time.Sleep(500 * time.Millisecond)

	pidBytes, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("Child PID file was never written, OS kill switch test aborted: %v", err)
	}
	var childPid int
	fmt.Sscanf(string(pidBytes), "%d", &childPid)

	// 3. Verify the child process is dead
	childProc, err := os.FindProcess(childPid)
	if err == nil {
		// On windows, we must attempt to kill it to see if it's actually alive
		if runtime.GOOS == "windows" {
			killErr := childProc.Kill()
			if killErr == nil {
				t.Errorf("FATAL: Child proxy process %d SURVIVED the parent crash! Windows Job Object failed.", childPid)
			}
		} else {
			// On Unix, sending signal 0 checks if it exists
			err = childProc.Signal(os.Interrupt)
			if err == nil {
				t.Errorf("FATAL: Child proxy process %d SURVIVED the parent crash! Linux/macOS PR_SET_PDEATHSIG failed.", childPid)
				childProc.Kill()
			}
		}
	}
}

func runCrashingParent() {
	exe, _ := os.Executable()
	cmd := exec.Command(exe, "-test.run=TestOSProcessBinding")
	
	pidFile := os.Getenv("TEST_PID_FILE")
	cmd.Env = append(os.Environ(), "BE_CHILD_SLEEPER=1", "BE_CRASHING_PARENT=0", "TEST_PID_FILE="+pidFile)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Inject the OS Kill Switch policies BEFORE starting
	BindToOSKillSwitch(cmd)
	if err := cmd.Start(); err != nil {
		os.Exit(2)
	}
	
	// Inject the OS Kill Switch policies AFTER starting (for Windows Job Objects)
	AssignProcessToOSKillSwitch(cmd.Process.Pid)

	// Wait for child to write its PID to avoid race conditions
	for i := 0; i < 50; i++ {
		if _, err := os.Stat(pidFile); err == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}

	// 💥 Simulate a fatal crash (OOM, killed via Task Manager, etc.)
	// Os.Exit bypasses all defers, testing the Raw OS kernel binding.
	os.Exit(1)
}

func runChildSleeper() {
	pidFile := os.Getenv("TEST_PID_FILE")
	// Tell the main test runner our real OS process ID
	os.WriteFile(pidFile, []byte(fmt.Sprintf("%d", os.Getpid())), 0644)
	
	// Sleep infinitely until killed by OS kernel
	for {
		time.Sleep(1 * time.Second)
	}
}
