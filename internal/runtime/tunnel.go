package runtime

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/alainchen/vibe-pairing/internal/config"
	"github.com/alainchen/vibe-pairing/internal/sysutil"
)

// TunnelState represents the current tunnel lifecycle state.
// GUI: Bind this to a status indicator (green/yellow/red).
type TunnelState string

const (
	TunnelStopped      TunnelState = "stopped"
	TunnelStarting     TunnelState = "starting"
	TunnelRunning      TunnelState = "running"
	TunnelError        TunnelState = "error"
	TunnelReconnecting TunnelState = "reconnecting"
)

// TunnelStatus is the GUI-friendly status report.
type TunnelStatus struct {
	State     TunnelState `json:"state"`
	PID       int         `json:"pid,omitempty"`
	Uptime    string      `json:"uptime,omitempty"`
	ConfigPath string    `json:"config_path,omitempty"`
	ExitIP    string      `json:"exit_ip,omitempty"`
	Error     string      `json:"error,omitempty"`
}

// Tunnel manages a sing-box subprocess lifecycle.
type Tunnel struct {
	mu             sync.RWMutex
	cmd            *exec.Cmd
	cancel         context.CancelFunc // cancels the entire tunnel lifecycle (process + reconnect backoff)
	exitedCh       chan struct{}      // closed by monitor() once cmd.Wait() returns
	runID          uint64             // monotonically incremented on every Start/Stop to invalidate stale goroutines
	state          TunnelState
	startTime      time.Time
	configPath     string
	configDir      string // optional override for tests (defaults to ~/.vibe-pairing)
	logFile        *os.File
	userCfg        *config.UserConfig
	attempt        int
	warmupDuration time.Duration // defaults to 3s
	backoffBase    time.Duration // defaults to 1s
	maxRetries     int           // defaults to 5
	commandFactory func(ctx context.Context, name string, args ...string) *exec.Cmd

	// Callbacks for GUI event binding
	OnStateChange func(old, new TunnelState)
	OnLog         func(line string)
}

// NewTunnel creates a new tunnel manager.
func NewTunnel() *Tunnel {
	return &Tunnel{
		state:          TunnelStopped,
		warmupDuration: 3 * time.Second,
		backoffBase:    time.Second,
		maxRetries:     5,
	}
}

// Mode returns the active tunnel mode ("proxy" or "tun").
func (t *Tunnel) Mode() string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	if t.userCfg != nil && t.userCfg.TUN.Mode != "" {
		return t.userCfg.TUN.Mode
	}
	return "tun"
}

// ListenPort returns the active local proxy listen port (default 7891).
func (t *Tunnel) ListenPort() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	if t.userCfg != nil && t.userCfg.TUN.ListenPort > 0 {
		return t.userCfg.TUN.ListenPort
	}
	return 7891
}

// Start launches the sing-box process with the given user config.
// GUI: Call this from a "Connect" button.
func (t *Tunnel) Start(userCfg *config.UserConfig) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.state == TunnelRunning || t.state == TunnelStarting || t.state == TunnelReconnecting {
		return fmt.Errorf("tunnel is already active (state: %s)", t.state)
	}

	t.userCfg = userCfg
	t.attempt = 0
	t.runID++
	runID := t.runID

	lifecycleCtx, lifecycleCancel := context.WithCancel(context.Background())
	t.cancel = lifecycleCancel

	if err := t.startProcessLocked(lifecycleCtx, runID, userCfg); err != nil {
		lifecycleCancel()
		t.cancel = nil
		return err
	}

	return nil
}

// startProcessLocked spawns sing-box for the given runID and lifecycleCtx.
// Caller MUST hold t.mu.
func (t *Tunnel) startProcessLocked(lifecycleCtx context.Context, runID uint64, userCfg *config.UserConfig) error {
	// Ensure sing-box binary exists
	binStatus := ensureSingBoxFunc()
	if !binStatus.Installed {
		return fmt.Errorf("sing-box not available: %s", binStatus.Error)
	}

	// Generate sing-box JSON config
	jsonBytes, err := config.GenerateJSON(userCfg)
	if err != nil {
		return fmt.Errorf("generate config: %w", err)
	}

	// Write config with owner-only permissions (contains plaintext password)
	configDir := t.configDir
	if configDir == "" {
		home, _ := os.UserHomeDir()
		configDir = filepath.Join(home, ".vibe-pairing")
	}
	if err := os.MkdirAll(configDir, 0700); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	configPath := filepath.Join(configDir, "singbox-config.json")

	if err := os.WriteFile(configPath, jsonBytes, 0600); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	t.configPath = configPath

	// Close any previous log file before opening a new one
	if t.logFile != nil {
		_ = t.logFile.Close()
		t.logFile = nil
	}

	logPath := filepath.Join(configDir, "singbox.log")
	logFile, _ := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	t.logFile = logFile

	// Start sing-box as subprocess bound to lifecycleCtx
	cmdFactory := t.commandFactory
	if cmdFactory == nil {
		cmdFactory = exec.CommandContext
	}
	cmd := cmdFactory(lifecycleCtx, binStatus.Path, "run", "-c", configPath)
	sysutil.HideCmdWindow(cmd)

	lw := &logWriter{f: logFile, onLog: t.OnLog}
	cmd.Stdout = lw
	cmd.Stderr = lw

	// 1. Inject OS kill switch creation flags before start
	BindToOSKillSwitch(cmd)

	if err := cmd.Start(); err != nil {
		if t.logFile != nil {
			_ = t.logFile.Close()
			t.logFile = nil
		}
		t.setState(TunnelError)
		return fmt.Errorf("start sing-box: %w", err)
	}

	// 2. Assign the running process to the OS kill switch
	if err := AssignProcessToOSKillSwitch(cmd.Process.Pid); err != nil {
		fmt.Printf("[OS Binding] Warning: assign process failed: %v\n", err)
	}

	exitedCh := make(chan struct{})
	t.cmd = cmd
	t.exitedCh = exitedCh
	t.startTime = time.Now()
	t.setState(TunnelStarting)

	warmup := t.warmupDuration
	if warmup <= 0 {
		warmup = 3 * time.Second
	}

	// Sole owner of cmd.Wait() for this subprocess
	go t.monitor(lifecycleCtx, runID, cmd, exitedCh)

	// Transition Starting -> Running after warmup if still the same generation
	go func() {
		timer := time.NewTimer(warmup)
		defer timer.Stop()
		select {
		case <-lifecycleCtx.Done():
			return
		case <-exitedCh:
			return
		case <-timer.C:
		}
		t.mu.Lock()
		if t.runID == runID && t.state == TunnelStarting {
			t.setState(TunnelRunning)
			t.attempt = 0 // Reset backoff attempt on successful start
		}
		t.mu.Unlock()
	}()

	return nil
}

// Stop gracefully shuts down the sing-box process and cancels any pending reconnects.
// GUI: Call this from a "Disconnect" button.
func (t *Tunnel) Stop() error {
	t.mu.Lock()
	if t.state == TunnelStopped && t.cmd == nil && t.cancel == nil {
		t.mu.Unlock()
		return nil
	}

	// Invalidate all in-flight monitor/warmup goroutines immediately
	t.runID++
	cancel := t.cancel
	cmd := t.cmd
	exitedCh := t.exitedCh
	logFile := t.logFile
	configPath := t.configPath

	t.cancel = nil
	t.cmd = nil
	t.exitedCh = nil
	t.logFile = nil
	t.attempt = 0
	t.setState(TunnelStopped)
	t.mu.Unlock()

	// Cancel lifecycle context (terminates subprocess and any reconnect backoff)
	if cancel != nil {
		cancel()
	}

	// Wait for monitor()'s cmd.Wait() to complete — never call cmd.Wait() twice
	if exitedCh != nil {
		timer := time.NewTimer(5 * time.Second)
		select {
		case <-exitedCh:
			timer.Stop()
		case <-timer.C:
			if cmd != nil && cmd.Process != nil {
				_ = cmd.Process.Kill()
			}
			<-exitedCh
		}
	}

	// Safe to close log file now that subprocess stdout/stderr pipes are drained
	if logFile != nil {
		_ = logFile.Close()
	}

	// Clean up generated config file containing credentials
	if configPath != "" {
		_ = os.Remove(configPath)
	}

	return nil
}

// Status returns the current tunnel status.
// GUI: Poll this periodically to update the UI status panel.
func (t *Tunnel) Status() *TunnelStatus {
	t.mu.RLock()
	defer t.mu.RUnlock()

	status := &TunnelStatus{
		State:      t.state,
		ConfigPath: t.configPath,
	}

	if t.cmd != nil && t.cmd.Process != nil {
		status.PID = t.cmd.Process.Pid
	}

	if t.state == TunnelRunning && !t.startTime.IsZero() {
		status.Uptime = time.Since(t.startTime).Round(time.Second).String()
	}

	return status
}

// IsRunning returns whether the tunnel is active.
func (t *Tunnel) IsRunning() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.state == TunnelRunning
}

// monitor is the sole goroutine that calls cmd.Wait() for a spawned subprocess.
// It closes exitedCh as soon as Wait() returns and handles cancellable auto-reconnect.
func (t *Tunnel) monitor(lifecycleCtx context.Context, runID uint64, cmd *exec.Cmd, exitedCh chan struct{}) {
	err := cmd.Wait()
	close(exitedCh)

	t.mu.Lock()
	if t.runID != runID || lifecycleCtx.Err() != nil || t.state == TunnelStopped {
		t.mu.Unlock()
		return
	}

	if err == nil {
		t.cmd = nil
		t.exitedCh = nil
		if t.logFile != nil {
			_ = t.logFile.Close()
			t.logFile = nil
		}
		t.setState(TunnelStopped)
		t.mu.Unlock()
		return
	}

	maxRetries := t.maxRetries
	if maxRetries <= 0 {
		maxRetries = 5
	}
	backoffBase := t.backoffBase
	if backoffBase <= 0 {
		backoffBase = time.Second
	}

	t.attempt++
	if t.attempt > maxRetries {
		fmt.Printf("[Tunnel] Max retries exhausted. Tunnel error.\n")
		t.cmd = nil
		t.exitedCh = nil
		if t.logFile != nil {
			_ = t.logFile.Close()
			t.logFile = nil
		}
		t.setState(TunnelError)
		t.mu.Unlock()
		return
	}

	delay := backoffBase * time.Duration(1<<t.attempt)
	attempt := t.attempt
	userCfg := t.userCfg
	t.cmd = nil
	t.exitedCh = nil
	t.setState(TunnelReconnecting)
	t.mu.Unlock()

	fmt.Printf("[Tunnel] Process exited with error: %v. Retrying in %v (Attempt %d/%d)...\n", err, delay, attempt, maxRetries)

	timer := time.NewTimer(delay)
	select {
	case <-lifecycleCtx.Done():
		timer.Stop()
		return
	case <-timer.C:
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	if t.runID != runID || lifecycleCtx.Err() != nil || t.state == TunnelStopped {
		return
	}

	if restartErr := t.startProcessLocked(lifecycleCtx, runID, userCfg); restartErr != nil {
		fmt.Printf("[Tunnel] Restart failed: %v\n", restartErr)
		t.setState(TunnelError)
	}
}

// setState updates the tunnel state and fires the callback.
func (t *Tunnel) setState(newState TunnelState) {
	old := t.state
	t.state = newState
	if t.OnStateChange != nil && old != newState {
		go t.OnStateChange(old, newState)
	}
}

type logWriter struct {
	mu    sync.Mutex
	f     *os.File
	onLog func(string)
}

func (l *logWriter) Write(p []byte) (n int, err error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.onLog != nil {
		l.onLog(string(p))
	}
	if l.f != nil {
		return l.f.Write(p)
	}
	return len(p), nil
}
