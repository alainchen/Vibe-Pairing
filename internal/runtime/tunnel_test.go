package runtime

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/alainchen/vibe-pairing/internal/config"
)

// TestHelperSingBoxProcess simulates a sing-box subprocess when invoked via
// GO_WANT_HELPER_PROCESS by Tunnel tests.
func TestHelperSingBoxProcess(t *testing.T) {
	mode := os.Getenv("GO_WANT_HELPER_PROCESS")
	if mode == "" {
		return
	}
	switch mode {
	case "sleep":
		time.Sleep(30 * time.Second)
		os.Exit(0)
	case "crash":
		os.Exit(1)
	}
}

func helperConfig() *config.UserConfig {
	cfg := config.DefaultUserConfig()
	cfg.PrivateNode.Server = "203.0.113.50"
	cfg.PrivateNode.Port = 443
	cfg.PrivateNode.Password = "test-secret"
	cfg.TUN.Mode = "proxy"
	cfg.TUN.ListenPort = 17891
	return cfg
}

func newTestTunnel(t *testing.T, helperMode string) *Tunnel {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}

	tun := NewTunnel()
	tun.configDir = t.TempDir()
	tun.warmupDuration = 80 * time.Millisecond
	tun.backoffBase = 40 * time.Millisecond
	tun.maxRetries = 2
	tun.commandFactory = func(ctx context.Context, _ string, _ ...string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, exe, "-test.run=^TestHelperSingBoxProcess$")
		cmd.Env = append(os.Environ(), "GO_WANT_HELPER_PROCESS="+helperMode)
		return cmd
	}
	return tun
}

func waitForState(t *testing.T, tun *Tunnel, want TunnelState, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if tun.Status().State == want {
			return
		}
		time.Sleep(15 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for state %q; current state = %q", want, tun.Status().State)
}

func TestTunnel_StartWarmupRejectReentrantAndStop(t *testing.T) {
	tun := newTestTunnel(t, "sleep")
	defer tun.Stop()

	cfg := helperConfig()
	if err := tun.Start(cfg); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// Immediately calling Start again while Starting must be rejected
	if err := tun.Start(cfg); err == nil {
		t.Fatal("expected re-entrant Start during Starting to fail")
	}

	// Verify Mode and ListenPort getters
	if got := tun.Mode(); got != "proxy" {
		t.Errorf("Mode() = %q, want proxy", got)
	}
	if got := tun.ListenPort(); got != 17891 {
		t.Errorf("ListenPort() = %d, want 17891", got)
	}

	// Verify generated config file exists
	cfgPath := filepath.Join(tun.configDir, "singbox-config.json")
	if _, err := os.Stat(cfgPath); err != nil {
		t.Fatalf("expected generated singbox-config.json: %v", err)
	}

	// Wait for warmup -> Running
	waitForState(t, tun, TunnelRunning, 2*time.Second)

	// Re-entrant Start during Running must be rejected
	if err := tun.Start(cfg); err == nil {
		t.Fatal("expected re-entrant Start during Running to fail")
	}

	// Stop cleanly (must not deadlock or double-Wait)
	if err := tun.Stop(); err != nil {
		t.Fatalf("Stop failed: %v", err)
	}
	if got := tun.Status().State; got != TunnelStopped {
		t.Errorf("state after Stop = %q, want stopped", got)
	}
	// Config containing credentials should be cleaned up on Stop
	if _, err := os.Stat(cfgPath); !os.IsNotExist(err) {
		t.Errorf("expected singbox-config.json to be removed after Stop")
	}
}

func TestTunnel_RapidStopAndRestartNoRace(t *testing.T) {
	tun := newTestTunnel(t, "sleep")
	defer tun.Stop()

	cfg := helperConfig()
	for i := 0; i < 3; i++ {
		if err := tun.Start(cfg); err != nil {
			t.Fatalf("cycle %d Start failed: %v", i, err)
		}
		// Stop before warmup finishes to verify old warmup timer is cancelled
		if err := tun.Stop(); err != nil {
			t.Fatalf("cycle %d Stop failed: %v", i, err)
		}
	}

	// Sleep past warmup duration; tunnel must remain Stopped
	time.Sleep(150 * time.Millisecond)
	if got := tun.Status().State; got != TunnelStopped {
		t.Fatalf("stale warmup goroutine mutated state to %q", got)
	}
}

func TestTunnel_StopCancelsReconnectBackoff(t *testing.T) {
	tun := newTestTunnel(t, "crash")
	tun.backoffBase = 5 * time.Second // Long backoff so Stop must interrupt it immediately
	defer tun.Stop()

	var mu sync.Mutex
	var states []TunnelState
	tun.OnStateChange = func(_, next TunnelState) {
		mu.Lock()
		states = append(states, next)
		mu.Unlock()
	}

	if err := tun.Start(helperConfig()); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// Wait for subprocess crash -> Reconnecting
	waitForState(t, tun, TunnelReconnecting, 3*time.Second)

	// Re-entrant Start during Reconnecting must also be rejected
	if err := tun.Start(helperConfig()); err == nil {
		t.Fatal("expected Start during Reconnecting to fail")
	}

	// Stop must cancel the 10s backoff immediately
	stopStart := time.Now()
	if err := tun.Stop(); err != nil {
		t.Fatalf("Stop failed: %v", err)
	}
	if elapsed := time.Since(stopStart); elapsed > 2*time.Second {
		t.Fatalf("Stop took too long (%v); reconnect backoff was not cancelled", elapsed)
	}
	if got := tun.Status().State; got != TunnelStopped {
		t.Fatalf("state after Stop = %q, want stopped", got)
	}
}
