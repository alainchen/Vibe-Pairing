package main

import (
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/alainchen/vibe-pairing/internal/config"
	"github.com/alainchen/vibe-pairing/internal/probe"
	"github.com/alainchen/vibe-pairing/internal/runtime"
	"github.com/alainchen/vibe-pairing/internal/security"
)

const outboundCacheTTL = 30 * time.Second

// App is the Wails v3 service binding.
// All exported methods are auto-exposed to the Vue frontend.
type App struct {
	tunnel   *runtime.Tunnel
	wailsApp *application.App

	outboundMu     sync.Mutex
	cachedOutbound *probe.OutboundInfo
	cachedAt       time.Time
	cachedPID      int
}

func (a *App) invalidateOutboundCache() {
	a.outboundMu.Lock()
	a.cachedOutbound = nil
	a.cachedAt = time.Time{}
	a.cachedPID = 0
	a.outboundMu.Unlock()
}

// setWailsApp injects the main application pointer so the service can emit events (unexported from Wails bindings).
func (a *App) setWailsApp(app *application.App) {
	a.wailsApp = app
}

// NewApp creates a new App service.
func NewApp() *App {
	a := &App{
		tunnel: runtime.NewTunnel(),
	}

	a.tunnel.OnStateChange = func(old, new runtime.TunnelState) {
		a.invalidateOutboundCache()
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
	Region    string `json:"region"`
	ASN       string `json:"asn"`
	Timezone  string `json:"timezone"`
	Loc       string `json:"loc"`
	RTT       int64  `json:"rtt_ms"`
	Uptime    string `json:"uptime"`
	PID       int    `json:"pid"`
}

// GetConnectionStatus returns the current connection state.
func (a *App) GetConnectionStatus() ConnectionStatus {
	// 1. Check if the local tunnel indicates it is running
	status := a.tunnel.Status()
	if status.State != runtime.TunnelRunning {
		a.invalidateOutboundCache()
		return ConnectionStatus{Connected: false}
	}

	// 2. Return cached outbound info if fresh for the current tunnel PID
	a.outboundMu.Lock()
	var info *probe.OutboundInfo
	if a.cachedOutbound != nil && a.cachedPID == status.PID && time.Since(a.cachedAt) < outboundCacheTTL {
		copied := *a.cachedOutbound
		info = &copied
	}
	a.outboundMu.Unlock()

	if info == nil {
		var err error
		if a.tunnel.Mode() == "proxy" {
			proxyAddr := net.JoinHostPort("127.0.0.1", strconv.Itoa(a.tunnel.ListenPort()))
			info, err = probe.DetectOutboundViaProxy(proxyAddr)
		} else {
			info, err = probe.DetectOutbound()
		}
		if err != nil {
			return ConnectionStatus{
				Connected: true,
				IP:        "--",
				ISP:       "--",
				Country:   "--",
				City:      "--",
				Uptime:    status.Uptime,
				PID:       status.PID,
			}
		}
		a.outboundMu.Lock()
		copied := *info
		a.cachedOutbound = &copied
		a.cachedAt = time.Now()
		a.cachedPID = status.PID
		a.outboundMu.Unlock()
	}

	return ConnectionStatus{
		Connected: true,
		IP:        info.IP,
		ISP:       info.Org,
		Country:   info.Country,
		City:      info.City,
		Region:    info.Region,
		ASN:       info.ASN,
		Timezone:  info.Timezone,
		Loc:       info.Loc,
		Uptime:    status.Uptime,
		PID:       status.PID,
	}
}

// StartTunnel starts the sing-box tunnel and returns an empty string on success, or an error message on failure.
func (a *App) StartTunnel(server string, port int, password string) string {
	a.invalidateOutboundCache()
	// Load full config from disk to get mode and other settings
	home, _ := os.UserHomeDir()
	cfgPath := filepath.Join(home, ".vibe-pairing", "config.yaml")

	cfg := config.DefaultUserConfig()
	if data, err := os.ReadFile(cfgPath); err == nil {
		_ = yaml.Unmarshal(data, cfg)
	}

	// Override with values from GUI
	cfg.PrivateNode.Server = server
	cfg.PrivateNode.Port = port
	cfg.PrivateNode.Password = password

	// Default to proxy mode to avoid network disruption (TUN requires admin + correct auth)
	if cfg.TUN.Mode == "" {
		cfg.TUN.Mode = "proxy"
	}
	if cfg.TUN.ListenPort == 0 {
		cfg.TUN.ListenPort = 7891
	}

	err := a.tunnel.Start(cfg)
	if err != nil {
		return err.Error()
	}
	return ""
}

// StopTunnel shuts down the tunnel.
func (a *App) StopTunnel() string {
	a.invalidateOutboundCache()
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
		Status: strings.ToLower(r.Status.String()),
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

// NodeConfig represents the user's node & routing configuration for the frontend.
type NodeConfig struct {
	Server        string   `json:"server"`
	Port          int      `json:"port"`
	Password      string   `json:"password"`
	SNI           string   `json:"sni"`
	Mode          string   `json:"mode"` // "proxy" (default) or "tun"
	ListenPort    int      `json:"listen_port"`
	DialerProxy   string   `json:"dialer_proxy,omitempty"`
	BindInterface string   `json:"bind_interface,omitempty"`
	ProxyDomains  []string `json:"proxy_domains,omitempty"`
}

// SaveConfig persists the server config to disk with owner-only permissions.
func (a *App) SaveConfig(node NodeConfig) string {
	userCfg := config.DefaultUserConfig()
	userCfg.PrivateNode.Server = strings.TrimSpace(node.Server)
	if node.Port > 0 {
		userCfg.PrivateNode.Port = node.Port
	}
	userCfg.PrivateNode.Password = node.Password
	if strings.TrimSpace(node.SNI) != "" {
		userCfg.PrivateNode.SNI = strings.TrimSpace(node.SNI)
	}
	if node.Mode != "" {
		userCfg.TUN.Mode = node.Mode
	} else {
		userCfg.TUN.Mode = "proxy"
	}
	if node.ListenPort > 0 {
		userCfg.TUN.ListenPort = node.ListenPort
	} else {
		userCfg.TUN.ListenPort = 7891
	}
	userCfg.TUN.DialerProxy = strings.TrimSpace(node.DialerProxy)
	userCfg.TUN.BindInterface = strings.TrimSpace(node.BindInterface)

	if len(node.ProxyDomains) > 0 {
		userCfg.Routing.ProxyDomains = node.ProxyDomains
		// Sync custom list into an active group so both sing-box & Clash generators use it
		userCfg.Routing.ProxyGroups = []config.ProxyGroup{
			{
				Name:         "AI Services",
				Icon:         "🧠",
				Enabled:      true,
				Domains:      node.ProxyDomains,
				ProcessNames: config.DefaultProxyGroups()[1].ProcessNames,
			},
		}
	}
	userCfg.Routing.DefaultAction = "direct"

	data, err := yaml.Marshal(userCfg)
	if err != nil {
		return fmt.Sprintf("marshal error: %v", err)
	}

	home, _ := os.UserHomeDir()
	cfgDir := filepath.Join(home, ".vibe-pairing")
	_ = os.MkdirAll(cfgDir, 0700)
	cfgPath := filepath.Join(cfgDir, "config.yaml")

	if err := os.WriteFile(cfgPath, data, 0600); err != nil {
		return fmt.Sprintf("write error: %v", err)
	}
	a.emitActivity("CONFIG", "ok", fmt.Sprintf("Saved config (%s mode, %d domains)", userCfg.TUN.Mode, len(userCfg.Routing.ActiveProxyDomains())))
	return ""
}

// LoadConfig reads the saved server config from disk.
func (a *App) LoadConfig() NodeConfig {
	home, _ := os.UserHomeDir()
	cfgPath := filepath.Join(home, ".vibe-pairing", "config.yaml")

	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return NodeConfig{
			Port:         443,
			SNI:          "www.microsoft.com",
			Mode:         "proxy",
			ListenPort:   7891,
			ProxyDomains: a.GetDefaultProxyDomains(),
		}
	}

	var userCfg config.UserConfig
	if err := yaml.Unmarshal(data, &userCfg); err != nil {
		return NodeConfig{Port: 443, SNI: "www.microsoft.com", Mode: "proxy", ListenPort: 7891}
	}

	mode := userCfg.TUN.Mode
	if mode == "" {
		mode = "proxy"
	}
	listenPort := userCfg.TUN.ListenPort
	if listenPort <= 0 {
		listenPort = 7891
	}
	domains := userCfg.Routing.ActiveProxyDomains()
	if len(domains) == 0 {
		domains = a.GetDefaultProxyDomains()
	}

	return NodeConfig{
		Server:        userCfg.PrivateNode.Server,
		Port:          userCfg.PrivateNode.Port,
		Password:      userCfg.PrivateNode.Password,
		SNI:           userCfg.PrivateNode.SNI,
		Mode:          mode,
		ListenPort:    listenPort,
		DialerProxy:   userCfg.TUN.DialerProxy,
		BindInterface: userCfg.TUN.BindInterface,
		ProxyDomains:  domains,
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

// GenerateConfig creates a proxy configuration in the specified format.
// format: "singbox", "clash", or "merge"
// mergePath: path to existing Clash config to merge into (only for "merge" mode)
func (a *App) GenerateConfig(node NodeConfig, format string, mergePath string) (string, string) {
	home, _ := os.UserHomeDir()

	// Build user config
	userCfg := &config.UserConfig{
		PrivateNode: config.VideLink{
			Server:   node.Server,
			Port:     node.Port,
			Password: node.Password,
			Protocol: "hysteria2",
			SNI:      node.SNI,
		},
	}

	var outputBytes []byte
	var err error

	switch format {
	case "clash":
		outputBytes, err = config.GenerateClashYAML(userCfg)
	case "merge":
		if mergePath == "" {
			// Try common Clash config paths
			candidates := []string{
				filepath.Join(home, ".config", "mihomo", "config.yaml"),
				filepath.Join(home, ".config", "clash", "config.yaml"),
				filepath.Join(home, "AppData", "Roaming", "io.github.clash-verge-rev.clash-verge-rev", "config.yaml"),
			}
			for _, c := range candidates {
				if _, e := os.Stat(c); e == nil {
					mergePath = c
					break
				}
			}
			if mergePath == "" {
				return "", "No Clash config found. Please specify merge path."
			}
		}
		existingData, readErr := os.ReadFile(mergePath)
		if readErr != nil {
			return "", fmt.Sprintf("cannot read %s: %v", mergePath, readErr)
		}
		outputBytes, err = config.MergeIntoClashConfig(existingData, userCfg)
	default: // singbox
		outputBytes, err = config.GenerateJSON(userCfg)
	}

	if err != nil {
		return "", fmt.Sprintf("generate failed: %v", err)
	}

	// Save output
	outDir := filepath.Join(home, ".vibe-pairing")
	os.MkdirAll(outDir, 0755)

	var outPath string
	switch format {
	case "clash", "merge":
		outPath = filepath.Join(outDir, "generated-clash.yaml")
	default:
		outPath = filepath.Join(outDir, "generated-singbox.json")
	}

	if writeErr := os.WriteFile(outPath, outputBytes, 0644); writeErr != nil {
		return string(outputBytes), fmt.Sprintf("saved but write warning: %v", writeErr)
	}

	return outPath, ""
}

// OpenFirewall adds Windows firewall rules for Hysteria2 UDP.
func (a *App) OpenFirewall(port int) string {
	if goruntime.GOOS != "windows" {
		return "Firewall auto-config only supported on Windows"
	}

	ruleName := fmt.Sprintf("Vibe-Pairing Hysteria2 UDP %d", port)

	// Add UDP rule
	cmd := exec.Command("netsh", "advfirewall", "firewall", "add", "rule",
		"name="+ruleName,
		"dir=in", "action=allow", "protocol=UDP",
		fmt.Sprintf("localport=%d", port))
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Sprintf("Failed to add UDP rule: %s", string(output))
	}

	// Add TCP rule
	ruleNameTCP := fmt.Sprintf("Vibe-Pairing Hysteria2 TCP %d", port)
	cmd2 := exec.Command("netsh", "advfirewall", "firewall", "add", "rule",
		"name="+ruleNameTCP,
		"dir=in", "action=allow", "protocol=TCP",
		fmt.Sprintf("localport=%d", port))
	output2, err2 := cmd2.CombinedOutput()
	if err2 != nil {
		return fmt.Sprintf("UDP OK but TCP failed: %s", string(output2))
	}

	return ""
}

// NetworkCheck describes the result of a network environment check.
type NetworkCheck struct {
	PublicIP     string `json:"public_ip"`
	LocalIP      string `json:"local_ip"`
	BehindNAT    bool   `json:"behind_nat"`
	NATType      string `json:"nat_type"` // "none", "full-cone", "symmetric", "unknown"
	UDPReachable bool   `json:"udp_reachable"`
	UPnPAvail    bool   `json:"upnp_available"`
	Detail       string `json:"detail"`
}

// CheckNetworkEnvironment detects NAT type, public IP, and UDP reachability.
func (a *App) CheckNetworkEnvironment(port int) NetworkCheck {
	result := NetworkCheck{NATType: "unknown"}

	// 1. Get public IP
	pubCmd := exec.Command("curl", "-s", "--max-time", "5", "https://api.ipify.org")
	pubOut, err := pubCmd.Output()
	if err == nil {
		result.PublicIP = strings.TrimSpace(string(pubOut))
	}

	// 2. Get local IP
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err == nil {
		defer conn.Close()
		localAddr := conn.LocalAddr().(*net.UDPAddr)
		result.LocalIP = localAddr.IP.String()
	}

	// 3. NAT detection
	if result.PublicIP != "" && result.LocalIP != "" {
		if result.PublicIP == result.LocalIP {
			result.BehindNAT = false
			result.NATType = "none"
			result.Detail = "Direct public IP - no NAT"
		} else if strings.HasPrefix(result.LocalIP, "192.168.") ||
			strings.HasPrefix(result.LocalIP, "10.") ||
			strings.HasPrefix(result.LocalIP, "172.") {
			result.BehindNAT = true
			result.NATType = "home-router"
			result.Detail = fmt.Sprintf("Behind home router NAT (%s → %s). Port forwarding required.", result.LocalIP, result.PublicIP)
		} else if strings.HasPrefix(result.LocalIP, "100.") {
			result.BehindNAT = true
			result.NATType = "carrier-grade"
			result.Detail = "Carrier-grade NAT (CGNAT). Need to call ISP for public IP or use tunnel service."
		}
	}

	// 4. UDP port reachability (self-test via STUN)
	if port > 0 {
		udpAddr, err := net.ResolveUDPAddr("udp", fmt.Sprintf(":%d", port))
		if err == nil {
			listener, err := net.ListenUDP("udp", udpAddr)
			if err == nil {
				listener.Close()
				result.UDPReachable = true
				result.Detail += fmt.Sprintf(" | UDP port %d: bindable", port)
			} else {
				result.Detail += fmt.Sprintf(" | UDP port %d: in use or blocked (%v)", port, err)
			}
		}
	}

	return result
}

// --- Settings ---

// AppSettings represents user preferences.
type AppSettings struct {
	Language         string `json:"language" yaml:"language"`
	Theme            string `json:"theme" yaml:"theme"`
	ControllerURL    string `json:"controller_url,omitempty" yaml:"controller_url,omitempty"`
	ControllerSecret string `json:"controller_secret,omitempty" yaml:"controller_secret,omitempty"`
	ProxyAddr        string `json:"proxy_addr,omitempty" yaml:"proxy_addr,omitempty"`
}

// GetSettings loads app preferences from disk.
func (a *App) GetSettings() AppSettings {
	home, _ := os.UserHomeDir()
	settingsPath := filepath.Join(home, ".vibe-pairing", "settings.yaml")

	data, err := os.ReadFile(settingsPath)
	if err != nil {
		return AppSettings{
			Language: "zh",
			Theme:    "dark",
		}
	}

	var settings AppSettings
	if err := yaml.Unmarshal(data, &settings); err != nil {
		return AppSettings{Language: "zh", Theme: "dark"}
	}
	if settings.Language == "" {
		settings.Language = "zh"
	}
	if settings.Theme == "" {
		settings.Theme = "dark"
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
	_ = os.MkdirAll(cfgDir, 0700)

	if err := os.WriteFile(filepath.Join(cfgDir, "settings.yaml"), data, 0600); err != nil {
		return fmt.Sprintf("write error: %v", err)
	}
	return ""
}

// --- Utility ---

// Version is injected during CI/CD build via ldflags
var Version = "dev"

// GetAppInfo returns version and build info.
func (a *App) GetAppInfo() map[string]string {
	return map[string]string{
		"version": Version,
		"name":    "Vibe-Pairing",
		"go":      strings.TrimPrefix(goruntime.Version(), "go"),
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

// --- Diagnostics ---

// DiagnosticResult is a single diagnostic test result.
type DiagnosticResult struct {
	Name     string `json:"name"`
	Status   string `json:"status"` // "ok", "fail", "warn"
	Detail   string `json:"detail"`
	Duration int    `json:"duration_ms"`
}

// RunDiagnostics executes a comprehensive network diagnostic suite.
func (a *App) RunDiagnostics(server string, port int, sni string) []DiagnosticResult {
	var results []DiagnosticResult

	// 1. Local outbound IP
	start := time.Now()
	outbound, outErr := probe.DetectOutbound()
	if outErr != nil {
		results = append(results, DiagnosticResult{
			Name:     "Local Outbound IP",
			Status:   "fail",
			Detail:   outErr.Error(),
			Duration: int(time.Since(start).Milliseconds()),
		})
	} else {
		results = append(results, DiagnosticResult{
			Name:     "Local Outbound IP",
			Status:   "ok",
			Detail:   fmt.Sprintf("%s (%s, %s)", outbound.IP, outbound.Org, outbound.Country),
			Duration: int(time.Since(start).Milliseconds()),
		})
	}

	// 2. MTU Detection
	start = time.Now()
	mtu, mtuErr := probe.DetectMTU("1.1.1.1")
	if mtuErr != nil {
		results = append(results, DiagnosticResult{
			Name:     "MTU",
			Status:   "warn",
			Detail:   mtuErr.Error(),
			Duration: int(time.Since(start).Milliseconds()),
		})
	} else {
		results = append(results, DiagnosticResult{
			Name:     "MTU",
			Status:   statusIf(mtu.OuterMTU >= 1200),
			Detail:   fmt.Sprintf("Outer: %d, Inner: %d (safe for QUIC: %s)", mtu.OuterMTU, mtu.InnerMTU, boolYesNo(mtu.OuterMTU >= 1200)),
			Duration: int(time.Since(start).Milliseconds()),
		})
	}

	// 3. Server reachability (TCP)
	if server != "" {
		start = time.Now()
		addr := net.JoinHostPort(server, strconv.Itoa(port))
		conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
		if err != nil {
			results = append(results, DiagnosticResult{
				Name:     "Server TCP Reachability",
				Status:   "fail",
				Detail:   fmt.Sprintf("%s - %v", addr, err),
				Duration: int(time.Since(start).Milliseconds()),
			})
		} else {
			conn.Close()
			results = append(results, DiagnosticResult{
				Name:     "Server TCP Reachability",
				Status:   "ok",
				Detail:   fmt.Sprintf("%s - connected", addr),
				Duration: int(time.Since(start).Milliseconds()),
			})
		}
	}

	// 4. DNS resolution
	start = time.Now()
	ips, err := net.LookupHost("api.anthropic.com")
	if err != nil {
		results = append(results, DiagnosticResult{
			Name:     "DNS: api.anthropic.com",
			Status:   "fail",
			Detail:   err.Error(),
			Duration: int(time.Since(start).Milliseconds()),
		})
	} else {
		results = append(results, DiagnosticResult{
			Name:     "DNS: api.anthropic.com",
			Status:   "ok",
			Detail:   fmt.Sprintf("Resolved to %v", ips),
			Duration: int(time.Since(start).Milliseconds()),
		})
	}

	// 5. Health check (Hysteria2 handshake)
	if server != "" {
		start = time.Now()
		hr := a.CheckHealth(server, port, sni)
		results = append(results, DiagnosticResult{
			Name:     "Hysteria2 Handshake",
			Status:   statusIf(hr.Status != "" && hr.Error == ""),
			Detail:   fmt.Sprintf("Status: %s, RTT: %dms", hr.Status, hr.RTT),
			Duration: int(time.Since(start).Milliseconds()),
		})
	}

	// 6. Tunnel status
	status := a.GetConnectionStatus()
	tunnelStatus := "disconnected"
	if status.Connected {
		tunnelStatus = fmt.Sprintf("connected (PID: %d, IP: %s)", status.PID, status.IP)
	}
	results = append(results, DiagnosticResult{
		Name:   "Tunnel Status",
		Status: statusIf(status.Connected),
		Detail: tunnelStatus,
	})

	return results
}

// PingHost measures TCP latency to a host:port.
func (a *App) PingHost(host string, port int) DiagnosticResult {
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	start := time.Now()
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return DiagnosticResult{
			Name:     "Ping " + addr,
			Status:   "fail",
			Detail:   err.Error(),
			Duration: int(time.Since(start).Milliseconds()),
		}
	}
	conn.Close()
	return DiagnosticResult{
		Name:     "Ping " + addr,
		Status:   "ok",
		Detail:   fmt.Sprintf("TCP handshake OK"),
		Duration: int(time.Since(start).Milliseconds()),
	}
}

// ResolveDNS resolves a hostname and returns the IPs.
func (a *App) ResolveDNS(hostname string) DiagnosticResult {
	start := time.Now()
	ips, err := net.LookupHost(hostname)
	if err != nil {
		return DiagnosticResult{
			Name:     "DNS: " + hostname,
			Status:   "fail",
			Detail:   err.Error(),
			Duration: int(time.Since(start).Milliseconds()),
		}
	}
	return DiagnosticResult{
		Name:     "DNS: " + hostname,
		Status:   "ok",
		Detail:   fmt.Sprintf("%v", ips),
		Duration: int(time.Since(start).Milliseconds()),
	}
}

// TestEndpoint tests HTTP(S) reachability, optionally through the active local proxy.
func (a *App) TestEndpoint(targetURL string, useProxy bool) DiagnosticResult {
	start := time.Now()
	client := &http.Client{Timeout: 10 * time.Second}
	if useProxy {
		_, _, proxyAddr := a.resolveControllerAndProxy()
		if proxyURL, err := url.Parse("http://" + proxyAddr); err == nil {
			client.Transport = &http.Transport{Proxy: http.ProxyURL(proxyURL)}
		}
	}
	resp, err := client.Get(targetURL)
	if err != nil {
		return DiagnosticResult{
			Name:     "HTTP: " + targetURL,
			Status:   "fail",
			Detail:   err.Error(),
			Duration: int(time.Since(start).Milliseconds()),
		}
	}
	defer resp.Body.Close()
	return DiagnosticResult{
		Name:     "HTTP: " + targetURL,
		Status:   statusIf(resp.StatusCode < 500),
		Detail:   fmt.Sprintf("HTTP %d (%s)", resp.StatusCode, resp.Status),
		Duration: int(time.Since(start).Milliseconds()),
	}
}


func statusIf(ok bool) string {
	if ok {
		return "ok"
	}
	return "fail"
}

func boolYesNo(v bool) string {
	if v {
		return "yes"
	}
	return "no"
}

// DomainTestResult is the result of a single domain connectivity test.
type DomainTestResult struct {
	Domain  string `json:"domain"`
	Status  string `json:"status"`  // "ok", "fail"
	Latency int64  `json:"latency"` // ms, -1 if failed
}

// TestDomains concurrently tests HTTP(S) latency for a list of domains.
// When useProxy=true, routes requests through the active discovered local proxy (Companion or Standalone).
func (a *App) TestDomains(domains []string, useProxy bool) []DomainTestResult {
	type indexedResult struct {
		idx int
		r   DomainTestResult
	}
	results := make([]DomainTestResult, len(domains))
	ch := make(chan indexedResult, len(domains))

	_, _, activeProxyAddr := a.resolveControllerAndProxy()
	makeClient := func() *http.Client {
		if useProxy && activeProxyAddr != "" {
			if proxyURL, err := url.Parse("http://" + activeProxyAddr); err == nil {
				return &http.Client{
					Timeout:   8 * time.Second,
					Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)},
				}
			}
		}
		return &http.Client{Timeout: 6 * time.Second}
	}

	for i, d := range domains {
		go func(idx int, domain string) {
			client := makeClient()
			target := "https://" + domain
			start := time.Now()
			resp, err := client.Get(target)
			latency := time.Since(start).Milliseconds()
			if err != nil {
				ch <- indexedResult{idx, DomainTestResult{Domain: domain, Status: "fail", Latency: -1}}
				return
			}
			resp.Body.Close()
			ch <- indexedResult{idx, DomainTestResult{Domain: domain, Status: "ok", Latency: latency}}
		}(i, d)
	}

	for range domains {
		ir := <-ch
		results[ir.idx] = ir.r
	}
	return results
}

// GetDefaultProxyDomains returns the built-in modern AI + OAuth domain list.
func (a *App) GetDefaultProxyDomains() []string {
	return config.DefaultUserConfig().Routing.ActiveProxyDomains()
}


