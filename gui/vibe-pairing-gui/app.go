package main

import (
	"context"
	"fmt"
	"time"

	"github.com/AlainChen/vibe-pairing/internal/probe"
	"github.com/AlainChen/vibe-pairing/internal/security"
)

// App is the Wails v3 service binding.
// All exported methods are auto-exposed to the Vue frontend.
type App struct {
	ctx context.Context
}

// NewApp creates a new App service.
func NewApp() *App {
	return &App{}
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
	// For now, check outbound IP as a proxy for connection state
	info, err := probe.DetectOutbound()
	if err != nil {
		return ConnectionStatus{Connected: false}
	}
	return ConnectionStatus{
		Connected: true,
		IP:        info.IP,
		ISP:       info.Org,
		Country:   info.Country,
		City:      info.City,
	}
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

// --- Utility ---

// GetAppInfo returns version and build info.
func (a *App) GetAppInfo() map[string]string {
	return map[string]string{
		"version": "0.3.0",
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
