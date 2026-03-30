package runtime

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"

	"github.com/AlainChen/vide-pairing/internal/config"
	"github.com/AlainChen/vide-pairing/internal/probe"
	"github.com/AlainChen/vide-pairing/internal/security"
)

// LaunchStep represents one step of the launch pipeline.
// GUI: Render these as a progress stepper with icons.
type LaunchStep struct {
	Name    string `json:"name"`
	Status  string `json:"status"` // "pending", "running", "done", "failed", "skipped"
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
	// Path to user config YAML
	ConfigPath string `json:"config_path"`
	// Target country code for timezone/browser alignment
	Country string `json:"country"`
	// Application to launch: "browser", "claude-cli", or custom path
	App string `json:"app"`
	// Whether to auto-fix timezone if mismatched
	AutoFixTimezone bool `json:"auto_fix_timezone"`
	// Whether to skip health check
	SkipHealthCheck bool `json:"skip_health_check"`
}

// LaunchPipeline executes the full one-click connect pipeline.
// GUI: Bind each step to a progress indicator.
//
// Pipeline:
//  1. Ensure sing-box binary
//  2. Check remote node health (optional)
//  3. Generate config + start tunnel
//  4. Wait for tunnel establishment
//  5. Run security audit
//  6. Fix timezone (if needed)
//  7. Launch target application
func LaunchPipeline(opts *LaunchOptions, tunnel *Tunnel, onStep func(step LaunchStep)) *LaunchResult {
	result := &LaunchResult{
		Steps: make([]LaunchStep, 0),
	}

	emitStep := func(name, status, message string) {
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
		emitStep("加载配置", "failed", fmt.Sprintf("读取配置失败: %v", err))
		result.Error = err.Error()
		return result
	}

	if err := parseYAML(cfgData, &userCfg); err != nil {
		emitStep("加载配置", "failed", fmt.Sprintf("解析配置失败: %v", err))
		result.Error = err.Error()
		return result
	}
	emitStep("加载配置", "done", opts.ConfigPath)

	// Step 1: Ensure sing-box
	emitStep("检查 sing-box", "running", "")
	binStatus := EnsureSingBox()
	if !binStatus.Installed {
		emitStep("检查 sing-box", "failed", binStatus.Error)
		result.Error = binStatus.Error
		return result
	}
	emitStep("检查 sing-box", "done", fmt.Sprintf("v%s ready", binStatus.Version))

	// Step 2: Health check (optional)
	if !opts.SkipHealthCheck {
		emitStep("远端节点检测", "running", "")
		health := probe.CheckHealth(
			userCfg.PrivateNode.Server,
			userCfg.PrivateNode.Port,
			userCfg.PrivateNode.SNI,
		)
		switch health.Status {
		case probe.StatusOnline:
			emitStep("远端节点检测", "done", fmt.Sprintf("Online (RTT: %dms)", health.RTT.Milliseconds()))
		case probe.StatusDegraded:
			emitStep("远端节点检测", "done", fmt.Sprintf("⚠️ Degraded (RTT: %dms)", health.RTT.Milliseconds()))
		case probe.StatusOffline:
			emitStep("远端节点检测", "failed", fmt.Sprintf("Offline: %s", health.Error))
			result.Error = "remote node is offline"
			return result
		}
	} else {
		emitStep("远端节点检测", "skipped", "")
	}

	// Step 3: Start tunnel
	emitStep("启动隧道", "running", "")
	if err := tunnel.Start(&userCfg); err != nil {
		emitStep("启动隧道", "failed", err.Error())
		result.Error = err.Error()
		return result
	}
	emitStep("启动隧道", "done", fmt.Sprintf("PID: %d", tunnel.Status().PID))

	// Step 4: Wait for tunnel establishment
	emitStep("等待隧道建立", "running", "验证出口 IP 切换...")
	time.Sleep(5 * time.Second) // Give TUN time to establish
	emitStep("等待隧道建立", "done", "")

	// Step 5: Security audit
	emitStep("安全审计", "running", "")
	audit := security.RunFullAudit()
	if audit.Ready {
		emitStep("安全审计", "done", "All checks passed")
	} else {
		emitStep("安全审计", "done", fmt.Sprintf("⚠️ %s — some checks failed", audit.Summary))
	}

	// Step 6: Fix timezone
	if opts.Country != "" && !audit.TimezoneCheck.Pass && opts.AutoFixTimezone {
		emitStep("修复时区", "running", "")
		cmd, tzErr := security.FixSystemTimezone(opts.Country)
		if tzErr == nil {
			if runtime.GOOS == "windows" {
				execCmd := exec.Command("powershell", "-Command", "Start-Process", "cmd",
					"-ArgumentList", fmt.Sprintf("'/c %s'", cmd), "-Verb", "RunAs", "-Wait")
				if execErr := execCmd.Run(); execErr != nil {
					emitStep("修复时区", "failed", execErr.Error())
				} else {
					emitStep("修复时区", "done", fmt.Sprintf("Set to %s", opts.Country))
				}
			} else {
				emitStep("修复时区", "skipped", fmt.Sprintf("Run manually: %s", cmd))
			}
		} else {
			emitStep("修复时区", "failed", tzErr.Error())
		}
	} else if audit.TimezoneCheck.Pass {
		emitStep("修复时区", "skipped", "时区已匹配")
	}

	// Step 7: Launch application
	if opts.App != "" {
		emitStep("启动应用", "running", "")
		if err := launchApp(opts.App, opts.Country); err != nil {
			emitStep("启动应用", "failed", err.Error())
		} else {
			emitStep("启动应用", "done", opts.App)
		}
	}

	result.Success = true
	return result
}

// launchApp starts the target application.
func launchApp(app string, country string) error {
	switch app {
	case "browser":
		profile := security.CountryToProfile(country)
		return security.LaunchSafeBrowser(profile)

	case "claude-cli", "claude":
		// Launch Claude CLI with proper environment
		cmd := exec.Command("claude")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin
		return cmd.Start()

	default:
		// Treat as custom executable path
		cmd := exec.Command(app)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Start()
	}
}

// parseYAML unmarshals YAML bytes into a struct.
func parseYAML(data []byte, v interface{}) error {
	// Import yaml inline to avoid circular dependency
	// We use a simple approach: the caller should use yaml.Unmarshal
	// For now, delegate to encoding
	return yamlUnmarshal(data, v)
}
