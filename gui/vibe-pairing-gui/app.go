package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/AlainChen/vibe-pairing/internal/config"
	"github.com/AlainChen/vibe-pairing/internal/probe"
	"github.com/AlainChen/vibe-pairing/internal/runtime"
	"github.com/AlainChen/vibe-pairing/internal/security"
)

// App is the Wails v3 service binding.
// All exported methods are auto-exposed to the Vue frontend.
type App struct {
	tunnel   *runtime.Tunnel
	wailsApp *application.App
}

// SetWailsApp injects the main application pointer so the service can emit events.
func (a *App) SetWailsApp(app *application.App) {
	a.wailsApp = app
}

// NewApp creates a new App service.
func NewApp() *App {
	a := &App{
		tunnel: runtime.NewTunnel(),
	}

	a.tunnel.OnStateChange = func(old, new runtime.TunnelState) {
		go func() {
			status := a.GetConnectionStatus()
			if a.wailsApp != nil {
				a.wailsApp.Event.Emit("tunnel_status_update", status)
			}
		}()
	}

	a.tunnel.OnLog = func(line string) {
		if a.wailsApp != nil {
			a.wailsApp.Event.Emit("tunnel_log", line)
		}
	}

	return a
}

// --- Connection ---

// ConnectionStatus represents the current tunnel state for the frontend.
type ConnectionStatus struct {
	Connected bool   `json:"connected"`
	IP        string `json:"ip"`
	ISP       string `json:"isp"`
	Country   string `json:"country"`
	City      string `json:"city"`
	RTT       int64  `json:"rtt_ms"`
	Uptime    string `json:"uptime"`
	PID       int    `json:"pid"`
}

// GetConnectionStatus returns the current connection state.
func (a *App) GetConnectionStatus() ConnectionStatus {
	// 1. Check if the local tunnel indicates it is running
	status := a.tunnel.Status()
	if status.State != runtime.TunnelRunning {
		return ConnectionStatus{Connected: false}
	}

	// 2. Fetch the outbound IP via probe to get proxy geo-info
	info, err := probe.DetectOutbound()
	if err != nil {
		return ConnectionStatus{Connected: true, IP: "--", ISP: "--", Country: "--", City: "--"}
	}
	return ConnectionStatus{
		Connected: true,
		IP:        info.IP,
		ISP:       info.Org,
		Country:   info.Country,
		City:      info.City,
		Uptime:    status.Uptime,
		PID:       status.PID,
	}
}

// StartTunnel starts the sing-box tunnel and returns an empty string on success, or an error message on failure.
func (a *App) StartTunnel(server string, port int, password string) string {
	cfg := config.DefaultUserConfig()
	cfg.PrivateNode.Server = server
	cfg.PrivateNode.Port = port
	cfg.PrivateNode.Password = password

	err := a.tunnel.Start(cfg)
	if err != nil {
		return err.Error()
	}
	return ""
}

// StopTunnel shuts down the tunnel.
func (a *App) StopTunnel() string {
	err := a.tunnel.Stop()
	if err != nil {
		return err.Error()
	}
	return ""
}

// --- Security Audit ---

// AuditResult wraps the security audit for the frontend.
type AuditResult struct {
	Ready    bool        `json:"ready"`
	Summary  string      `json:"summary"`
	Checks   []AuditItem `json:"checks"`
}

// AuditItem is a single audit check result.
type AuditItem struct {
	Name    string `json:"name"`
	Status  string `json:"status"` // pass, fail, warn
	Detail  string `json:"detail"`
}

// RunSecurityAudit executes the full 5-dimension audit.
func (a *App) RunSecurityAudit() AuditResult {
	r := security.RunFullAudit()

	checks := []AuditItem{
		{
			Name:   "IP Type",
			Status: boolToStatus(r.IPCheck.Pass),
			Detail: fmt.Sprintf("%s (%s, %s)", r.IPCheck.Type, r.IPCheck.ISP, r.IPCheck.City),
		},
		{
			Name:   "DNS Leak",
			Status: boolToStatus(r.DNSCheck.Pass),
			Detail: dnsSummary(r.DNSCheck.Pass, r.DNSCheck.LeakedDNS),
		},
		{
			Name:   "WebRTC",
			Status: webrtcStatus(r.WebRTCCheck.Pass),
			Detail: r.WebRTCCheck.Warning,
		},
		{
			Name:   "Timezone",
			Status: boolToStatus(r.TimezoneCheck.Pass),
			Detail: fmt.Sprintf("System: %s | IP: %s", r.TimezoneCheck.SystemTimezone, r.TimezoneCheck.IPCountry),
		},
		{
			Name:   "IPv6 Leak",
			Status: boolToStatus(r.IPv6Check.Pass),
			Detail: ipv6Summary(r.IPv6Check.Pass, r.IPv6Check.Reason),
		},
	}

	return AuditResult{
		Ready:   r.Ready,
		Summary: r.Summary,
		Checks:  checks,
	}
}

// --- Health Check ---

// HealthResult for the frontend.
type HealthResult struct {
	Status string `json:"status"`
	RTT    int64  `json:"rtt_ms"`
	Error  string `json:"error"`
}

// CheckHealth checks if the remote node is reachable.
func (a *App) CheckHealth(server string, port int, sni string) HealthResult {
	if sni == "" {
		sni = "www.microsoft.com"
	}
	r := probe.CheckHealth(server, port, sni)
	return HealthResult{
		Status: string(r.Status),
		RTT:    r.RTT.Milliseconds(),
		Error:  r.Error,
	}
}

// --- Kill Switch ---

// KillSwitchInfo for the frontend.
type KillSwitchInfo struct {
	State     string `json:"state"`
	FailCount int    `json:"fail_count"`
	LastRTT   int64  `json:"last_rtt_ms"`
}

// GetKillSwitchStatus returns current kill switch state.
func (a *App) GetKillSwitchStatus() KillSwitchInfo {
	return KillSwitchInfo{
		State:     "disabled",
		FailCount: 0,
		LastRTT:   0,
	}
}

// --- Config Management ---

// NodeConfig represents a simplified server config for the frontend.
type NodeConfig struct {
	Server   string `json:"server"`
	Port     int    `json:"port"`
	Password string `json:"password"`
	SNI      string `json:"sni"`
}

// SaveConfig persists the server config to disk.
func (a *App) SaveConfig(node NodeConfig) string {
	userCfg := config.DefaultUserConfig()
	userCfg.PrivateNode.Server = node.Server
	userCfg.PrivateNode.Port = node.Port
	userCfg.PrivateNode.Password = node.Password
	if node.SNI != "" {
		userCfg.PrivateNode.SNI = node.SNI
	}

	data, err := yaml.Marshal(userCfg)
	if err != nil {
		return fmt.Sprintf("marshal error: %v", err)
	}

	home, _ := os.UserHomeDir()
	cfgDir := filepath.Join(home, ".vibe-pairing")
	os.MkdirAll(cfgDir, 0755)
	cfgPath := filepath.Join(cfgDir, "config.yaml")

	if err := os.WriteFile(cfgPath, data, 0644); err != nil {
		return fmt.Sprintf("write error: %v", err)
	}
	return ""
}

// LoadConfig reads the saved server config from disk.
func (a *App) LoadConfig() NodeConfig {
	home, _ := os.UserHomeDir()
	cfgPath := filepath.Join(home, ".vibe-pairing", "config.yaml")

	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return NodeConfig{Port: 443, SNI: "www.microsoft.com"}
	}

	var userCfg config.UserConfig
	if err := yaml.Unmarshal(data, &userCfg); err != nil {
		return NodeConfig{Port: 443, SNI: "www.microsoft.com"}
	}

	return NodeConfig{
		Server:   userCfg.PrivateNode.Server,
		Port:     userCfg.PrivateNode.Port,
		Password: userCfg.PrivateNode.Password,
		SNI:      userCfg.PrivateNode.SNI,
	}
}

// ImportVideLink decodes a vide:// link and returns the node config.
func (a *App) ImportVideLink(code string) (NodeConfig, string) {
	link, err := config.DecodeVideLink(code)
	if err != nil {
		return NodeConfig{}, fmt.Sprintf("decode error: %v", err)
	}
	return NodeConfig{
		Server:   link.Server,
		Port:     link.Port,
		Password: link.Password,
		SNI:      link.SNI,
	}, ""
}

// ExportVideLink encodes current config as a shareable vide:// link.
func (a *App) ExportVideLink(node NodeConfig) (string, string) {
	link := &config.VideLink{
		Server:   node.Server,
		Port:     node.Port,
		Password: node.Password,
		Protocol: "hysteria2",
		SNI:      node.SNI,
	}
	encoded, err := config.EncodeVideLink(link)
	if err != nil {
		return "", fmt.Sprintf("encode error: %v", err)
	}
	return encoded, ""
}

// --- Settings ---

// AppSettings represents user preferences.
type AppSettings struct {
	Language      string `json:"language" yaml:"language"`
	Theme         string `json:"theme" yaml:"theme"`
	AutoConnect   bool   `json:"auto_connect" yaml:"auto_connect"`
	CheckInterval int    `json:"check_interval" yaml:"check_interval"`
	MaxFailures   int    `json:"max_failures" yaml:"max_failures"`
}

// GetSettings loads app preferences from disk.
func (a *App) GetSettings() AppSettings {
	home, _ := os.UserHomeDir()
	settingsPath := filepath.Join(home, ".vibe-pairing", "settings.yaml")

	data, err := os.ReadFile(settingsPath)
	if err != nil {
		return AppSettings{
			Language:      "en",
			Theme:         "dark",
			CheckInterval: 10,
			MaxFailures:   3,
		}
	}

	var settings AppSettings
	if err := yaml.Unmarshal(data, &settings); err != nil {
		return AppSettings{Language: "en", Theme: "dark", CheckInterval: 10, MaxFailures: 3}
	}
	return settings
}

// SaveSettings persists app preferences to disk.
func (a *App) SaveSettings(settings AppSettings) string {
	data, err := yaml.Marshal(settings)
	if err != nil {
		return fmt.Sprintf("marshal error: %v", err)
	}

	home, _ := os.UserHomeDir()
	cfgDir := filepath.Join(home, ".vibe-pairing")
	os.MkdirAll(cfgDir, 0755)

	if err := os.WriteFile(filepath.Join(cfgDir, "settings.yaml"), data, 0644); err != nil {
		return fmt.Sprintf("write error: %v", err)
	}
	return ""
}

// --- Utility ---

// GetAppInfo returns version and build info.
func (a *App) GetAppInfo() map[string]string {
	return map[string]string{
		"version": "0.4.0",
		"name":    "Vibe-Pairing",
		"go":      "1.26.1",
	}
}

// GetCurrentTime returns the formatted current time.
func (a *App) GetCurrentTime() string {
	return time.Now().Format("15:04:05")
}

func boolToStatus(pass bool) string {
	if pass {
		return "pass"
	}
	return "fail"
}

func webrtcStatus(pass bool) string {
	if pass {
		return "pass"
	}
	return "warn"
}

func dnsSummary(pass bool, leaked []string) string {
	if pass {
		return "Clean - no corporate DNS"
	}
	return fmt.Sprintf("Leaked: %v", leaked)
}

func ipv6Summary(pass bool, reason string) string {
	if pass {
		return "IPv6 blocked"
	}
	return reason
}

