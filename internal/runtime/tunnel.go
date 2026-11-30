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
	mu         sync.RWMutex
	cmd        *exec.Cmd
	cancel     context.CancelFunc
	state      TunnelState
	startTime  time.Time
	configPath string
	logFile    *os.File
	userCfg    *config.UserConfig
	attempt    int

	// Callbacks for GUI event binding
	OnStateChange func(old, new TunnelState)
	OnLog         func(line string)
}

// NewTunnel creates a new tunnel manager.
func NewTunnel() *Tunnel {
	return &Tunnel{
		state: TunnelStopped,
	}
}

// Start launches the sing-box process with the given user config.
// GUI: Call this from a "Connect" button.
func (t *Tunnel) Start(userCfg *config.UserConfig) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.state == TunnelRunning {
		return fmt.Errorf("tunnel is already running")
	}

	t.userCfg = userCfg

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

	// Write config to temp file
	home, _ := os.UserHomeDir()
	configDir := filepath.Join(home, ".vibe-pairing")
	os.MkdirAll(configDir, 0755)
	configPath := filepath.Join(configDir, "singbox-config.json")

	if err := os.WriteFile(configPath, jsonBytes, 0644); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	t.configPath = configPath

	// Open log file
	logPath := filepath.Join(configDir, "singbox.log")
	t.logFile, _ = os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)

	// Start sing-box as subprocess
	ctx, cancel := context.WithCancel(context.Background())
	t.cancel = cancel

	t.cmd = exec.CommandContext(ctx, binStatus.Path, "run", "-c", configPath)
	sysutil.HideCmdWindow(t.cmd)
	
	lw := &logWriter{f: t.logFile, onLog: t.OnLog}
	t.cmd.Stdout = lw
	t.cmd.Stderr = lw

	// 1. Inject OS kill switch creation flags before start
	BindToOSKillSwitch(t.cmd)

	if err := t.cmd.Start(); err != nil {
		cancel()
		t.setState(TunnelError)
		return fmt.Errorf("start sing-box: %w", err)
	}

	// 2. Assign the running process to the OS kill switch
	if err := AssignProcessToOSKillSwitch(t.cmd.Process.Pid); err != nil {
		fmt.Printf("[OS Binding] Warning: assign process failed: %v\n", err)
	}

	t.startTime = time.Now()
	t.setState(TunnelStarting)

	// Monitor process in background
	go t.monitor()

	// Wait a moment for startup, then check
	go func() {
		time.Sleep(3 * time.Second)
		t.mu.Lock()
		if t.state == TunnelStarting {
			t.setState(TunnelRunning)
			t.attempt = 0 // Reset backoff attempt on successful start
		}
		t.mu.Unlock()
	}()

	return nil
}

// Stop gracefully shuts down the sing-box process.
// GUI: Call this from a "Disconnect" button.
func (t *Tunnel) Stop() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.state == TunnelStopped {
		return nil
	}

	if t.cancel != nil {
		t.cancel()
	}

	// Wait for process to exit
	if t.cmd != nil && t.cmd.Process != nil {
		done := make(chan error, 1)
		go func() { done <- t.cmd.Wait() }()

		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.cmd.Process.Kill()
		}
	}

	if t.logFile != nil {
		t.logFile.Close()
	}

	t.setState(TunnelStopped)
	t.attempt = 0

	// Clean up config file
	if t.configPath != "" {
		os.Remove(t.configPath)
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

// monitor watches the sing-box process and updates state on exit.
func (t *Tunnel) monitor() {
	if t.cmd == nil {
		return
	}

	err := t.cmd.Wait()

	t.mu.Lock()
	if t.state == TunnelStopped {
		t.mu.Unlock()
		return
	}

	if err != nil {
		t.attempt++
		if t.attempt > 5 {
			fmt.Printf("[Tunnel] Max retries exhausted. Tunnel error.\n")
			t.setState(TunnelError)
			t.mu.Unlock()
			return
		}
		
		// Exponential backoff
		delay := time.Duration(1<<t.attempt) * time.Second
		t.setState(TunnelReconnecting)
		userCfg := t.userCfg // Capture config before unlock
		t.mu.Unlock()

		fmt.Printf("[Tunnel] Process exited with error: %v. Retrying in %v (Attempt %d/5)...\n", err, delay, t.attempt)
		time.Sleep(delay)
		
		t.mu.Lock()
		if t.state == TunnelStopped {
			t.mu.Unlock()
			return
		}
		// Reset state so Start doesn't fail with "tunnel is already running"
		t.state = TunnelStopped 
		t.mu.Unlock()
		
		if err := t.Start(userCfg); err != nil {
			fmt.Printf("[Tunnel] Restart failed: %v\n", err)
			t.mu.Lock()
			t.setState(TunnelError)
			t.mu.Unlock()
		}
	} else {
		t.setState(TunnelStopped)
		t.mu.Unlock()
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
	f     *os.File
	onLog func(string)
}

func (l *logWriter) Write(p []byte) (n int, err error) {
	if l.onLog != nil {
		l.onLog(string(p))
	}
	if l.f != nil {
		return l.f.Write(p)
	}
	return len(p), nil
}
