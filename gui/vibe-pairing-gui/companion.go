package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/alainchen/vibe-pairing/internal/config"
	"github.com/alainchen/vibe-pairing/internal/probe"
	"github.com/alainchen/vibe-pairing/internal/runtime"
)

// CompanionStatus is the unified runtime snapshot combining the local routing
// controller (Companion Mode) and the standalone sing-box tunnel.
type CompanionStatus struct {
	ControllerAvailable bool   `json:"controller_available"`
	CoreVersion         string `json:"core_version"`
	Endpoint            string `json:"endpoint"`
	ProxyAddr           string `json:"proxy_addr"`
	TUNEnabled          bool   `json:"tun_enabled"`
	GroupCount          int    `json:"group_count"`
	ActiveAIGroup       string `json:"active_ai_group"`
	ActiveAILeaf        string `json:"active_ai_leaf"`
	ActiveDirectGroup   string `json:"active_direct_group"`
	ActiveDirectLeaf    string `json:"active_direct_leaf"`
	Error               string `json:"error,omitempty"`

	StandaloneState  string `json:"standalone_state"`
	StandaloneMode   string `json:"standalone_mode"`
	StandalonePort   int    `json:"standalone_port"`
	StandalonePID    int    `json:"standalone_pid"`
	StandaloneUptime string `json:"standalone_uptime"`
}

// MatrixProbeResponse wraps probe.MatrixReport with an explicit error string for Wails IPC.
type MatrixProbeResponse struct {
	Report *probe.MatrixReport `json:"report,omitempty"`
	Error  string              `json:"error,omitempty"`
}

// ConsistencyAuditResponse wraps probe.ConsistencyReport with an explicit error string.
type ConsistencyAuditResponse struct {
	Report *probe.ConsistencyReport `json:"report,omitempty"`
	Error  string                   `json:"error,omitempty"`
}

// ClashIntegrationInfo exposes local profile integration status to the GUI.
type ClashIntegrationInfo struct {
	Installed  bool   `json:"installed"`
	DataDir    string `json:"data_dir"`
	ActiveName string `json:"active_name"`
	ActiveUID  string `json:"active_uid"`
	VPInjected bool   `json:"vp_injected"`
	Error      string `json:"error,omitempty"`
}

// ActivityEvent is emitted to the frontend Logs / Overview timeline.
type ActivityEvent struct {
	Time     string `json:"time"`
	Category string `json:"category"` // CONTROLLER, MATRIX, AUDIT, TUNNEL, CONFIG, SYSTEM
	Level    string `json:"level"`    // info, ok, warn, error
	Message  string `json:"message"`
}

func (a *App) emitActivity(category, level, message string) {
	if a.wailsApp == nil {
		return
	}
	a.wailsApp.Event.Emit("activity_event", ActivityEvent{
		Time:     time.Now().Format("15:04:05"),
		Category: category,
		Level:    level,
		Message:  message,
	})
}

func (a *App) resolveControllerAndProxy() (*probe.MihomoClient, *probe.ClashRuntimeInfo, string) {
	settings := a.GetSettings()
	rtInfo, _ := probe.DiscoverClashRuntime()

	var client *probe.MihomoClient
	if strings.TrimSpace(settings.ControllerURL) != "" {
		client = probe.NewMihomoTCPClient(settings.ControllerURL, settings.ControllerSecret)
	} else if rtInfo != nil {
		if strings.TrimSpace(settings.ControllerSecret) != "" {
			rtInfo.Secret = settings.ControllerSecret
		}
		client, _ = probe.NewMihomoClient(rtInfo)
	}

	proxyAddr := strings.TrimSpace(settings.ProxyAddr)
	if proxyAddr == "" {
		if rtInfo != nil && rtInfo.MixedPort > 0 {
			proxyAddr = rtInfo.ProxyAddr()
		} else if a.tunnel.IsRunning() && a.tunnel.Mode() == "proxy" {
			proxyAddr = fmt.Sprintf("127.0.0.1:%d", a.tunnel.ListenPort())
		} else {
			proxyAddr = "127.0.0.1:7891"
		}
	}

	return client, rtInfo, proxyAddr
}

// GetCompanionStatus returns the live unified status of both the local routing
// controller (Companion Mode) and the standalone sing-box tunnel.
func (a *App) GetCompanionStatus() CompanionStatus {
	tunStatus := a.tunnel.Status()
	res := CompanionStatus{
		StandaloneState:  string(tunStatus.State),
		StandaloneMode:   a.tunnel.Mode(),
		StandalonePort:   a.tunnel.ListenPort(),
		StandalonePID:    tunStatus.PID,
		StandaloneUptime: tunStatus.Uptime,
	}

	client, rtInfo, proxyAddr := a.resolveControllerAndProxy()
	res.ProxyAddr = proxyAddr
	if rtInfo != nil {
		res.TUNEnabled = rtInfo.TUNEnabled
	}
	if client == nil {
		res.Error = "No local routing controller detected"
		return res
	}
	res.Endpoint = client.Endpoint()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	ver, err := client.Version(ctx)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	res.ControllerAvailable = true
	res.CoreVersion = ver.Version

	proxies, err := client.GetProxies(ctx)
	if err != nil {
		return res
	}

	for name, p := range proxies {
		if !p.IsGroup() || strings.EqualFold(name, "GLOBAL") {
			continue
		}
		res.GroupCount++
		lower := strings.ToLower(name)
		_, leaf := probe.ResolveGroupLeaf(proxies, name)
		if res.ActiveAIGroup == "" && (strings.Contains(lower, "claude") || strings.Contains(lower, "ai") || strings.Contains(lower, "vibe")) {
			res.ActiveAIGroup = name
			res.ActiveAILeaf = leaf
		} else if res.ActiveDirectGroup == "" && (strings.Contains(lower, "直出") || strings.Contains(lower, "容灾") || strings.Contains(lower, "兜底") || strings.Contains(lower, "proxy")) {
			res.ActiveDirectGroup = name
			res.ActiveDirectLeaf = leaf
		}
	}

	return res
}

// RunMatrixProbe probes every relay x transport path via the local routing controller.
func (a *App) RunMatrixProbe(groupFilter string) MatrixProbeResponse {
	client, _, _ := a.resolveControllerAndProxy()
	if client == nil {
		return MatrixProbeResponse{Error: "Local routing controller not available. Configure a controller URL in Settings or start Clash Verge Rev."}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	report, err := probe.ProbeMatrix(ctx, client, probe.MatrixOptions{
		GroupFilter: strings.TrimSpace(groupFilter),
		TimeoutMs:   3000,
	})
	if err != nil {
		a.emitActivity("MATRIX", "error", fmt.Sprintf("Matrix probe failed: %v", err))
		return MatrixProbeResponse{Error: err.Error()}
	}

	alive, total := 0, 0
	for _, g := range report.Groups {
		alive += g.AliveNodes
		total += g.TotalNodes
	}
	level := "ok"
	if len(report.Diagnoses) > 0 {
		level = "warn"
	}
	a.emitActivity("MATRIX", level, fmt.Sprintf("Matrix probe complete: %d group(s), %d/%d paths alive", len(report.Groups), alive, total))
	return MatrixProbeResponse{Report: report}
}

// SwitchControllerNode switches the active node inside a Selector proxy group.
func (a *App) SwitchControllerNode(groupName, proxyName string) string {
	client, _, _ := a.resolveControllerAndProxy()
	if client == nil {
		return "Local routing controller not available"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.SwitchProxy(ctx, groupName, proxyName); err != nil {
		a.emitActivity("CONTROLLER", "error", fmt.Sprintf("Switch %s -> %s failed: %v", groupName, proxyName, err))
		return err.Error()
	}

	a.invalidateOutboundCache()
	a.emitActivity("CONTROLLER", "ok", fmt.Sprintf("Switched [%s] -> %s", groupName, proxyName))
	return ""
}

// RunExitConsistencyAudit runs the 4-layer multi-exit consistency & session audit.
func (a *App) RunExitConsistencyAudit() ConsistencyAuditResponse {
	client, _, proxyAddr := a.resolveControllerAndProxy()

	// Only attach controller client if reachable (don't fail audit if standalone mode is used)
	var liveClient *probe.MihomoClient
	if client != nil {
		vCtx, vCancel := context.WithTimeout(context.Background(), 2*time.Second)
		if _, err := client.Version(vCtx); err == nil {
			liveClient = client
		}
		vCancel()
	}

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	report, err := probe.RunConsistencyAudit(ctx, probe.ConsistencyOptions{
		ProxyAddr: proxyAddr,
		Client:    liveClient,
		Timeout:   8 * time.Second,
	})
	if err != nil {
		a.emitActivity("AUDIT", "error", fmt.Sprintf("Exit audit failed: %v", err))
		return ConsistencyAuditResponse{Error: err.Error()}
	}

	if report.Ready {
		ip := "--"
		if report.AIExit != nil {
			ip = report.AIExit.IP
		}
		a.emitActivity("AUDIT", "ok", fmt.Sprintf("Exit audit PASSED — AI IP: %s (Dual-Exit: %v)", ip, report.DualExitActive))
	} else {
		a.emitActivity("AUDIT", "warn", fmt.Sprintf("Exit audit found %d warning(s)", len(report.Warnings)))
	}
	return ConsistencyAuditResponse{Report: report}
}

// GetClashIntegrationStatus checks local Clash Verge Rev installation and VP injection state.
func (a *App) GetClashIntegrationStatus() ClashIntegrationInfo {
	info, err := config.DetectClashVerge()
	res := ClashIntegrationInfo{}
	if info != nil {
		res.Installed = info.Installed
		res.DataDir = info.DataDir
		res.ActiveName = info.ActiveName
		res.ActiveUID = info.ActiveUID
		res.VPInjected = info.VPInjected
	}
	if err != nil {
		res.Error = err.Error()
	}
	return res
}

func (a *App) loadFullUserConfig() (*config.UserConfig, error) {
	home, _ := os.UserHomeDir()
	cfgPath := filepath.Join(home, ".vibe-pairing", "config.yaml")
	cfg := config.DefaultUserConfig()
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return nil, fmt.Errorf("save your node config first (%v)", err)
	}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config.yaml: %w", err)
	}
	return cfg, nil
}

// InjectClashConfig idempotently merges the saved node config into Clash Verge Rev's active subscription.
func (a *App) InjectClashConfig() string {
	info, err := config.DetectClashVerge()
	if err != nil || !info.Installed {
		return fmt.Sprintf("Clash Verge Rev not detected: %v", err)
	}
	cfg, err := a.loadFullUserConfig()
	if err != nil {
		return err.Error()
	}
	if err := config.InjectVPConfig(info, cfg); err != nil {
		a.emitActivity("CONFIG", "error", fmt.Sprintf("Profile inject failed: %v", err))
		return err.Error()
	}
	a.emitActivity("CONFIG", "ok", fmt.Sprintf("Injected egress node into profile %s (reload profile to apply)", info.ActiveName))
	return ""
}

// RemoveClashConfig restores Clash Verge Rev's active subscription enhancement files from .bak backups.
func (a *App) RemoveClashConfig() string {
	info, err := config.DetectClashVerge()
	if err != nil || !info.Installed {
		return fmt.Sprintf("Clash Verge Rev not detected: %v", err)
	}
	if err := config.RemoveVPConfig(info); err != nil {
		a.emitActivity("CONFIG", "error", fmt.Sprintf("Profile restore failed: %v", err))
		return err.Error()
	}
	a.emitActivity("CONFIG", "ok", fmt.Sprintf("Restored original profile %s from backup", info.ActiveName))
	return ""
}

// ExportStandaloneClash writes a minimal standalone YAML config to ~/.vibe-pairing/vibe-clash.yaml.
func (a *App) ExportStandaloneClash() (string, string) {
	cfg, err := a.loadFullUserConfig()
	if err != nil {
		return "", err.Error()
	}
	outBytes, err := config.GenerateStandaloneClashConfig(cfg)
	if err != nil {
		return "", err.Error()
	}
	home, _ := os.UserHomeDir()
	outDir := filepath.Join(home, ".vibe-pairing")
	_ = os.MkdirAll(outDir, 0700)
	outPath := filepath.Join(outDir, "vibe-clash.yaml")
	if err := os.WriteFile(outPath, outBytes, 0600); err != nil {
		return "", err.Error()
	}
	a.emitActivity("CONFIG", "ok", fmt.Sprintf("Exported standalone YAML to %s", outPath))
	return outPath, ""
}

// ensure runtime package is referenced cleanly
var _ = runtime.TunnelStopped
