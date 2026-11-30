package security

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/alainchen/vibe-pairing/internal/probe"
)

func TestKillSwitch_StateMachine(t *testing.T) {
	// 1. Mock the OS hooks to prevent actual firewall changes and track calls
	origBlock := execBlockTraffic
	origRestore := execRestoreRouting
	t.Cleanup(func() {
		execBlockTraffic = origBlock
		execRestoreRouting = origRestore
	})

	var blockCalls atomic.Int32
	var restoreCalls atomic.Int32

	execBlockTraffic = func() error {
		blockCalls.Add(1)
		return nil
	}
	execRestoreRouting = func() error {
		restoreCalls.Add(1)
		return nil
	}

	// 2. Initialize the KillSwitch with mocked probe
	ks := NewKillSwitch("127.0.0.1", 443, "test")
	ks.interval = 50 * time.Millisecond // fast testing
	ks.maxFailures = 3

	var probeStatus atomic.Int32
	probeStatus.Store(int32(probe.StatusOnline))
	ks.probeFunc = func(server string, port int, sni string) *probe.HealthResult {
		return &probe.HealthResult{
			Status: probe.HealthStatus(probeStatus.Load()),
			RTT:    10 * time.Millisecond,
		}
	}

	// 3. Status should be Disabled initially
	if ks.Status().State != KillSwitchDisabled {
		t.Errorf("Expected state to be Disabled, got %s", ks.Status().State)
	}

	// 4. Arm the KillSwitch
	ks.Arm()
	defer ks.Disarm()
	if ks.Status().State != KillSwitchArmed {
		t.Errorf("Expected state to be Armed, got %s", ks.Status().State)
	}

	// 5. Trigger failures up to maxFailures
	probeStatus.Store(int32(probe.StatusOffline))

	// Wait for failures to accumulate and trip the switch
	time.Sleep(250 * time.Millisecond)

	ks.mu.RLock()
	state := ks.state
	fails := ks.failCount
	ks.mu.RUnlock()

	if state != KillSwitchTripped {
		t.Errorf("Expected state to be Tripped after 3 failures, got %s with %d fails", state, fails)
	}
	if got := blockCalls.Load(); got != 1 {
		t.Errorf("Expected exact 1 blockAllTraffic call, got %d", got)
	}

	// 6. Recover node health
	probeStatus.Store(int32(probe.StatusOnline))

	// Wait for recovery
	time.Sleep(150 * time.Millisecond)

	ks.mu.RLock()
	state = ks.state
	ks.mu.RUnlock()

	if state != KillSwitchArmed {
		t.Errorf("Expected state to recover to Armed, got %s", state)
	}
	if got := restoreCalls.Load(); got != 1 {
		t.Errorf("Expected exact 1 restoreRouting call, got %d", got)
	}

	// 7. Disarm cleans up
	ks.Disarm()
	if ks.Status().State != KillSwitchDisabled {
		t.Errorf("Expected state to be Disabled after disarm, got %s", ks.Status().State)
	}
}
