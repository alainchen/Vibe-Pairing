package security

import (
	"fmt"
	"os/exec"
	"runtime"
	"sync"
	"time"

	"github.com/AlainChen/vibe-pairing/internal/probe"
)

// KillSwitchState represents the kill switch status.
type KillSwitchState string

const (
	KillSwitchDisabled KillSwitchState = "disabled"
	KillSwitchArmed    KillSwitchState = "armed"
	KillSwitchTripped  KillSwitchState = "tripped"
)

// KillSwitchStatus is the GUI-friendly status report.
type KillSwitchStatus struct {
	State       KillSwitchState `json:"state"`
	LastCheck   string          `json:"last_check,omitempty"`
	LastRTT     int64           `json:"last_rtt_ms,omitempty"`
	NodeStatus  string          `json:"node_status,omitempty"`
	FailCount   int             `json:"fail_count"`
	MaxFailures int             `json:"max_failures"`
}

// KillSwitch monitors connection health and blocks traffic if the
// remote node goes offline, preventing IP leaks.
type KillSwitch struct {
	mu          sync.RWMutex
	state       KillSwitchState
	server      string
	port        int
	sni         string
	interval    time.Duration
	maxFailures int
	failCount   int
	stopCh      chan struct{}
	lastCheck   time.Time
	lastRTT     time.Duration
	probeFunc   func(string, int, string) *probe.HealthResult

	// Callbacks
	OnTripped  func()           // Called when kill switch activates
	OnRestored func()           // Called when connection recovers
	OnCheck    func(KillSwitchStatus) // Called on every health check
}

// NewKillSwitch creates a kill switch for the given remote node.
func NewKillSwitch(server string, port int, sni string) *KillSwitch {
	return &KillSwitch{
		state:       KillSwitchDisabled,
		server:      server,
		port:        port,
		sni:         sni,
		interval:    10 * time.Second,
		maxFailures: 3,
		stopCh:      make(chan struct{}),
		probeFunc:   probe.CheckHealth,
	}
}

// Arm starts the kill switch monitoring loop.
func (ks *KillSwitch) Arm() {
	ks.mu.Lock()
	if ks.state != KillSwitchDisabled {
		ks.mu.Unlock()
		return
	}
	ks.state = KillSwitchArmed
	ks.failCount = 0
	ks.stopCh = make(chan struct{})
	ks.mu.Unlock()

	go ks.monitorLoop()
}

// Disarm stops the kill switch and restores normal routing.
func (ks *KillSwitch) Disarm() {
	ks.mu.Lock()
	defer ks.mu.Unlock()

	if ks.state == KillSwitchDisabled {
		return
	}

	close(ks.stopCh)

	if ks.state == KillSwitchTripped {
		restoreRouting()
	}
	ks.state = KillSwitchDisabled
}

// Status returns the current kill switch status.
func (ks *KillSwitch) Status() KillSwitchStatus {
	ks.mu.RLock()
	defer ks.mu.RUnlock()

	status := KillSwitchStatus{
		State:       ks.state,
		FailCount:   ks.failCount,
		MaxFailures: ks.maxFailures,
	}

	if !ks.lastCheck.IsZero() {
		status.LastCheck = ks.lastCheck.Format("15:04:05")
		status.LastRTT = ks.lastRTT.Milliseconds()
	}

	return status
}

// monitorLoop continuously checks remote node health.
func (ks *KillSwitch) monitorLoop() {
	ticker := time.NewTicker(ks.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ks.stopCh:
			return
		case <-ticker.C:
			ks.doHealthCheck()
		}
	}
}

// doHealthCheck performs a single health check and reacts to the result.
func (ks *KillSwitch) doHealthCheck() {
	result := ks.probeFunc(ks.server, ks.port, ks.sni)

	ks.mu.Lock()
	ks.lastCheck = time.Now()
	ks.lastRTT = result.RTT

	switch result.Status {
	case probe.StatusOnline, probe.StatusDegraded:
		// Node is reachable
		wasTripped := ks.state == KillSwitchTripped
		ks.failCount = 0
		if wasTripped {
			// Recover from tripped state
			ks.state = KillSwitchArmed
			ks.mu.Unlock()
			restoreRouting()
			if ks.OnRestored != nil {
				ks.OnRestored()
			}
		} else {
			ks.mu.Unlock()
		}

	case probe.StatusOffline:
		ks.failCount++
		if ks.failCount >= ks.maxFailures && ks.state == KillSwitchArmed {
			// Trip the kill switch
			ks.state = KillSwitchTripped
			ks.mu.Unlock()
			blockAllTraffic()
			if ks.OnTripped != nil {
				ks.OnTripped()
			}
		} else {
			ks.mu.Unlock()
		}
	}

	// Notify listeners
	if ks.OnCheck != nil {
		ks.OnCheck(ks.Status())
	}
}

// Default execution hooks for OS-level firewall commands.
// Overridden during unit tests.
var execBlockTraffic = func() error {
	switch runtime.GOOS {
	case "windows":
		// Add Windows Firewall rule to block all outbound except tunnel
		cmds := [][]string{
			{"netsh", "advfirewall", "firewall", "add", "rule",
				"name=VibePairing-KillSwitch",
				"dir=out", "action=block",
				"enable=yes"},
		}
		for _, args := range cmds {
			if err := exec.Command(args[0], args[1:]...).Run(); err != nil {
				return err
			}
		}

	case "linux":
		cmds := [][]string{
			{"iptables", "-A", "OUTPUT", "-m", "comment", "--comment", "vibe-killswitch",
				"-j", "DROP"},
			{"iptables", "-A", "OUTPUT", "-o", "lo", "-j", "ACCEPT"},
		}
		for _, args := range cmds {
			if err := exec.Command(args[0], args[1:]...).Run(); err != nil {
				return err
			}
		}

	case "darwin":
		// macOS pf firewall
		return exec.Command("pfctl", "-e").Run()
	}
	return nil
}

// blockAllTraffic blocks all outbound traffic using firewall rules.
// This prevents IP leaks when the tunnel goes down.
func blockAllTraffic() {
	_ = execBlockTraffic()
}

var execRestoreRouting = func() error {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("netsh", "advfirewall", "firewall", "delete", "rule",
			"name=VibePairing-KillSwitch").Run()

	case "linux":
		return exec.Command("iptables", "-D", "OUTPUT", "-m", "comment", "--comment", "vibe-killswitch",
			"-j", "DROP").Run()

	case "darwin":
		// Restore default pf rules
		return exec.Command("pfctl", "-d").Run()
	}
	return nil
}

// restoreRouting removes the kill switch firewall rules.
func restoreRouting() {
	_ = execRestoreRouting()
}

// FormatKillSwitchStatus returns a human-readable status string.
func FormatKillSwitchStatus(status KillSwitchStatus) string {
	switch status.State {
	case KillSwitchDisabled:
		return "[OFF] Kill Switch disabled"
	case KillSwitchArmed:
		return fmt.Sprintf("[ON] Armed (last RTT: %dms, fails: %d/%d)",
			status.LastRTT, status.FailCount, status.MaxFailures)
	case KillSwitchTripped:
		return fmt.Sprintf("[BLOCK] TRIPPED - all traffic blocked (fails: %d/%d)",
			status.FailCount, status.MaxFailures)
	default:
		return "[?] Unknown state"
	}
}
