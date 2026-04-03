package runtime

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"

	"github.com/AlainChen/vibe-pairing/internal/config"
	"github.com/AlainChen/vibe-pairing/internal/probe"
	"github.com/AlainChen/vibe-pairing/internal/security"
)

// ensureSingBoxFunc is the function used to check/download sing-box.
// Tests can override this to avoid real network calls.
var ensureSingBoxFunc = EnsureSingBox

// LaunchStep represents one step of the launch pipeline.
type LaunchStep struct {
	Name    string `json:"name"`
	Status  string `json:"status"` // pending, running, done, failed, skipped
	Message string `json:"message,omitempty"`
}

// LaunchResult is the full result of the launch pipeline.
type LaunchResult struct {
	Success bool         `json:"success"`
	Steps   []LaunchStep `json:"steps"`
	Error   string       `json:"error,omitempty"`
}

// LaunchOptions configures the one-click launch pipeline.
type LaunchOptions struct {
	ConfigPath      string `json:"config_path"`
	Country         string `json:"country"`
	App             string `json:"app"`
	AutoFixTimezone bool   `json:"auto_fix_timezone"`
	SkipHealthCheck bool   `json:"skip_health_check"`
}

// LaunchPipeline executes the full one-click connect pipeline.
func LaunchPipeline(opts *LaunchOptions, tunnel *Tunnel, onStep func(step LaunchStep)) *LaunchResult {
	result := &LaunchResult{
		Steps: make([]LaunchStep, 0),
	}

	emit := func(name, status, message string) {
		step := LaunchStep{Name: name, Status: status, Message: message}
		result.Steps = append(result.Steps, step)
		if onStep != nil {
			onStep(step)
		}
	}

	// Load user config
	var userCfg config.UserConfig
	cfgData, err := os.ReadFile(opts.ConfigPath)
	if err != nil {
		emit("Load Config", "failed", fmt.Sprintf("read: %v", err))
		result.Error = err.Error()
		return result
	}
	if err := yamlUnmarshal(cfgData, &userCfg); err != nil {
		emit("Load Config", "failed", fmt.Sprintf("parse: %v", err))
		result.Error = err.Error()
		return result
	}
	emit("Load Config", "done", opts.ConfigPath)

	// Step 1: Ensure sing-box binary
	emit("Check sing-box", "running", "")
	binStatus := ensureSingBoxFunc()
	if !binStatus.Installed {
		emit("Check sing-box", "failed", binStatus.Error)
		result.Error = binStatus.Error
		return result
	}
	emit("Check sing-box", "done", fmt.Sprintf("v%s ready", binStatus.Version))

	// Step 2: Health check (optional)
	if !opts.SkipHealthCheck {
		emit("Health Check", "running", "")
		sni := userCfg.PrivateNode.SNI
		if sni == "" {
			sni = "www.microsoft.com"
		}
		health := probe.CheckHealth(userCfg.PrivateNode.Server, userCfg.PrivateNode.Port, sni)
		switch health.Status {
		case probe.StatusOnline:
			emit("Health Check", "done", fmt.Sprintf("Online (RTT: %dms)", health.RTT.Milliseconds()))
		case probe.StatusDegraded:
			emit("Health Check", "done", fmt.Sprintf("Degraded (RTT: %dms)", health.RTT.Milliseconds()))
		case probe.StatusOffline:
			emit("Health Check", "failed", fmt.Sprintf("Offline: %s", health.Error))
			result.Error = "remote node is offline"
			return result
		}
	} else {
		emit("Health Check", "skipped", "")
	}

	// Step 3: Start tunnel
	emit("Start Tunnel", "running", "")
	if err := tunnel.Start(&userCfg); err != nil {
		emit("Start Tunnel", "failed", err.Error())
		result.Error = err.Error()
		return result
	}
	emit("Start Tunnel", "done", fmt.Sprintf("PID: %d", tunnel.Status().PID))

	// Step 4: Wait for establishment + auto-detect exit IP
	emit("Detect Exit IP", "running", "Waiting for tunnel...")
	time.Sleep(3 * time.Second)

	// Detect exit IP: TUN mode = direct, proxy mode = via SOCKS5
	var exitInfo *probe.OutboundInfo
	var detectErr error
	mode := userCfg.TUN.Mode
	listenPort := userCfg.TUN.ListenPort
	if listenPort <= 0 {
		listenPort = 7891
	}

	if mode == "proxy" {
		// Proxy mode: route detection through the SOCKS5 proxy
		proxyAddr := fmt.Sprintf("127.0.0.1:%d", listenPort)
		exitInfo, detectErr = probe.DetectOutboundViaProxy(proxyAddr)
	} else {
		// TUN mode: all traffic already goes through tunnel
		exitInfo, detectErr = probe.DetectOutbound()
	}

	detectedCountry := ""
	if detectErr != nil {
		emit("Detect Exit IP", "done", fmt.Sprintf("Detection failed: %v (continuing)", detectErr))
	} else {
		detectedCountry = exitInfo.Country
		emit("Detect Exit IP", "done", fmt.Sprintf("%s (%s, %s)", exitInfo.IP, exitInfo.Country, exitInfo.City))
	}

	// Auto-fill country if not manually specified
	if opts.Country == "" && detectedCountry != "" {
		opts.Country = detectedCountry
	}

	// Step 5: Security audit
	emit("Security Audit", "running", "")
	audit := security.RunFullAudit()
	if audit.Ready {
		emit("Security Audit", "done", "All checks passed")
	} else {
		emit("Security Audit", "done", fmt.Sprintf("Some checks failed: %s", audit.Summary))
	}

	// Step 6: Fix timezone
	if opts.Country != "" && !audit.TimezoneCheck.Pass && opts.AutoFixTimezone {
		emit("Fix Timezone", "running", "")
		cmd, tzErr := security.FixSystemTimezone(opts.Country)
		if tzErr == nil && runtime.GOOS == "windows" {
			execCmd := exec.Command("powershell", "-Command", "Start-Process", "cmd",
				"-ArgumentList", fmt.Sprintf("'/c %s'", cmd), "-Verb", "RunAs", "-Wait")
			if execErr := execCmd.Run(); execErr != nil {
				emit("Fix Timezone", "failed", execErr.Error())
			} else {
				emit("Fix Timezone", "done", fmt.Sprintf("Set to %s", opts.Country))
			}
		} else if tzErr != nil {
			emit("Fix Timezone", "failed", tzErr.Error())
		} else {
			emit("Fix Timezone", "skipped", fmt.Sprintf("Run: %s", cmd))
		}
	} else if audit.TimezoneCheck.Pass {
		emit("Fix Timezone", "skipped", "Already matched")
	}

	// Step 7: Launch app with per-process timezone
	if opts.App != "" {
		emit("Launch App", "running", "")
		if err := launchApp(opts.App, opts.Country); err != nil {
			emit("Launch App", "failed", err.Error())
		} else {
			profile := security.CountryToProfile(opts.Country)
			emit("Launch App", "done", fmt.Sprintf("%s (TZ=%s)", opts.App, profile.Timezone))
		}
	}

	result.Success = true
	return result
}

func launchApp(app string, country string) error {
	profile := security.CountryToProfile(country)

	switch app {
	case "browser":
		return security.LaunchSafeBrowser(profile)
	case "claude-cli", "claude":
		cmd := exec.Command("claude")
		cmd.Env = injectTimezone(profile.Timezone)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin
		return cmd.Start()
	default:
		cmd := exec.Command(app)
		cmd.Env = injectTimezone(profile.Timezone)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Start()
	}
}

// injectTimezone returns the current environment with TZ overridden.
// This sets per-process timezone without changing the system setting.
func injectTimezone(tz string) []string {
	env := os.Environ()
	// Remove existing TZ if any
	filtered := make([]string, 0, len(env)+1)
	for _, e := range env {
		if len(e) < 3 || e[:3] != "TZ=" {
			filtered = append(filtered, e)
		}
	}
	if tz != "" {
		filtered = append(filtered, "TZ="+tz)
	}
	return filtered
}
