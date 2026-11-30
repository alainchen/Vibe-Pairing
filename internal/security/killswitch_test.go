package security

import (
	"testing"
	"time"

	"github.com/alainchen/vibe-pairing/internal/probe"
)

func TestKillSwitch_StateMachine(t *testing.T) {
	// 1. Mock the OS hooks to prevent actual firewall changes and track calls
	blockCalls := 0
	restoreCalls := 0

	execBlockTraffic = func() error {
		blockCalls++
		return nil
	}
	execRestoreRouting = func() error {
		restoreCalls++
		return nil
	}

	// 2. Initialize the KillSwitch with mocked probe
	ks := NewKillSwitch("127.0.0.1", 443, "test")
	ks.interval = 50 * time.Millisecond // fast testing
	ks.maxFailures = 3

	probeStatus := probe.StatusOnline
	ks.probeFunc = func(server string, port int, sni string) *probe.HealthResult {
		return &probe.HealthResult{
			Status: probeStatus,
			RTT:    10 * time.Millisecond,
		}
	}

	// 3. Status should be Disabled initially
	if ks.Status().State != KillSwitchDisabled {
		t.Errorf("Expected state to be Disabled, got %s", ks.Status().State)
	}

	// 4. Arm the KillSwitch
	ks.Arm()
	if ks.Status().State != KillSwitchArmed {
		t.Errorf("Expected state to be Armed, got %s", ks.Status().State)
	}

	// 5. Trigger failures up to maxFailures
	probeStatus = probe.StatusOffline

	// Wait for failures to accumulate and trip the switch
	time.Sleep(200 * time.Millisecond)

	ks.mu.RLock()
	state := ks.state
	fails := ks.failCount
	ks.mu.RUnlock()

	if state != KillSwitchTripped {
		t.Errorf("Expected state to be Tripped after 3 failures, got %s with %d fails", state, fails)
	}
	if blockCalls != 1 {
		t.Errorf("Expected exact 1 blockAllTraffic call, got %d", blockCalls)
	}

	// 6. Recover node health
	probeStatus = probe.StatusOnline

	// Wait for recovery
	time.Sleep(100 * time.Millisecond)

	ks.mu.RLock()
	state = ks.state
	ks.mu.RUnlock()

	if state != KillSwitchArmed {
		t.Errorf("Expected state to recover to Armed, got %s", state)
	}
	if restoreCalls != 1 {
		t.Errorf("Expected exact 1 restoreRouting call, got %d", restoreCalls)
	}

	// 7. Disarm cleans up
	ks.Disarm()
	if ks.Status().State != KillSwitchDisabled {
		t.Errorf("Expected state to be Disabled after disarm, got %s", ks.Status().State)
	}
}
