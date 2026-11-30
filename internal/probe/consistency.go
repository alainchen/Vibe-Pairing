package probe

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// ConsistencyOptions configures the multi-exit consistency & anti-risk audit.
type ConsistencyOptions struct {
	ProxyAddr string        // Local HTTP/mixed proxy address (e.g. "127.0.0.1:7897")
	Client    *MihomoClient // Optional Mihomo controller client for rule/leaf verification
	Timeout   time.Duration // Per-request timeout (default: 8s)
}

// TraceProbeResult captures a live /cdn-cgi/trace probe proving the exact exit IP
// observed by a target service.
type TraceProbeResult struct {
	Domain    string `json:"domain"`
	Label     string `json:"label"`
	Category  string `json:"category"` // "ai", "oauth-cf"
	OK        bool   `json:"ok"`
	IP        string `json:"ip,omitempty"`
	Colo      string `json:"colo,omitempty"`
	Loc       string `json:"loc,omitempty"`
	TLS       string `json:"tls,omitempty"`
	LatencyMs int64  `json:"latency_ms"`
	Error     string `json:"error,omitempty"`
}

// ExitProfile summarizes an observed public exit IP and its ASN/ISP classification.
type ExitProfile struct {
	IP            string `json:"ip"`
	ASN           string `json:"asn,omitempty"`
	Org           string `json:"org,omitempty"`
	Country       string `json:"country,omitempty"`
	City          string `json:"city,omitempty"`
	Region        string `json:"region,omitempty"`
	Timezone      string `json:"timezone,omitempty"`
	IsResidential bool   `json:"is_residential"`
}

// RouteCheckResult records how Mihomo routes a specific domain down to its leaf proxy.
type RouteCheckResult struct {
	Domain      string   `json:"domain"`
	Category    string   `json:"category"` // "ai", "oauth", "dev", "direct"
	MatchedRule string   `json:"matched_rule"`
	TargetGroup string   `json:"target_group"`
	ActiveLeaf  string   `json:"active_leaf"`
	Chain       []string `json:"chain,omitempty"`
}

// EndpointProbeResult records live HTTPS reachability through the proxy for
// AI domains that do not expose /cdn-cgi/trace (e.g. Cursor, Gemini, Antigravity).
type EndpointProbeResult struct {
	Domain     string `json:"domain"`
	Label      string `json:"label"`
	OK         bool   `json:"ok"`
	StatusCode int    `json:"status_code,omitempty"`
	LatencyMs  int64  `json:"latency_ms"`
	Error      string `json:"error,omitempty"`
}

// ConsistencyReport is the full anti-risk exit consistency audit output.
type ConsistencyReport struct {
	ProxyAddr         string                `json:"proxy_addr"`
	CheckedAt         time.Time             `json:"checked_at"`
	Ready             bool                  `json:"ready"`
	AIExitConsistent  bool                  `json:"ai_exit_consistent"`
	AIExitResidential bool                  `json:"ai_exit_residential"`
	DualExitActive    bool                  `json:"dual_exit_active"`
	OAuthRouteAligned bool                  `json:"oauth_route_aligned"`
	IPv6Blocked       bool                  `json:"ipv6_blocked"`
	AIExit            *ExitProfile          `json:"ai_exit,omitempty"`
	FallbackExit      *ExitProfile          `json:"fallback_exit,omitempty"`
	TraceProbes       []TraceProbeResult    `json:"trace_probes"`
	EndpointChecks    []EndpointProbeResult `json:"endpoint_checks,omitempty"`
	RouteChecks       []RouteCheckResult    `json:"route_checks,omitempty"`
	Warnings          []string              `json:"warnings,omitempty"`
	Recommendations   []string              `json:"recommendations,omitempty"`
}

type traceTarget struct {
	Domain   string
	Label    string
	Category string
}

var defaultTraceTargets = []traceTarget{
	{Domain: "claude.ai", Label: "Claude (Anthropic)", Category: "ai"},
	{Domain: "challenges.cloudflare.com", Label: "Cloudflare Turnstile", Category: "oauth-cf"},
	{Domain: "chatgpt.com", Label: "ChatGPT (OpenAI)", Category: "ai"},
	{Domain: "grok.com", Label: "Grok (xAI)", Category: "ai"},
	{Domain: "perplexity.ai", Label: "Perplexity AI", Category: "ai"},
}

type endpointTarget struct {
	Domain string
	Label  string
}

var defaultEndpointTargets = []endpointTarget{
	{Domain: "cursor.com", Label: "Cursor IDE"},
	{Domain: "antigravity.google", Label: "Google Antigravity"},
	{Domain: "gemini.google.com", Label: "Google Gemini"},
	{Domain: "aistudio.google.com", Label: "Google AI Studio"},
	{Domain: "generativelanguage.googleapis.com", Label: "Gemini API"},
	{Domain: "x.ai", Label: "xAI (Grok API)"},
}

type routeAuditTarget struct {
	Domain   string
	Category string
}

var defaultRouteAuditTargets = []routeAuditTarget{
	// Core AI services
	{Domain: "claude.ai", Category: "ai"},
	{Domain: "api.anthropic.com", Category: "ai"},
	{Domain: "chatgpt.com", Category: "ai"},
	{Domain: "api.openai.com", Category: "ai"},
	{Domain: "grok.com", Category: "ai"},
	{Domain: "x.ai", Category: "ai"},
	{Domain: "cursor.com", Category: "ai"},
	{Domain: "api2.cursor.sh", Category: "ai"},
	{Domain: "antigravity.google", Category: "ai"},
	{Domain: "antigravity-unleash.goog", Category: "ai"},
	{Domain: "gemini.google.com", Category: "ai"},
	{Domain: "aistudio.google.com", Category: "ai"},
	{Domain: "generativelanguage.googleapis.com", Category: "ai"},
	{Domain: "cloudcode-pa.googleapis.com", Category: "ai"},
	// OAuth & anti-bot domains (must share the exact same exit leaf as AI)
	{Domain: "accounts.google.com", Category: "oauth"},
	{Domain: "oauth2.googleapis.com", Category: "oauth"},
	{Domain: "challenges.cloudflare.com", Category: "oauth"},
	{Domain: "auth0.com", Category: "oauth"},
	{Domain: "clerk.com", Category: "oauth"},
	// Dev / Streaming & Domestic Direct
	{Domain: "api.github.com", Category: "dev"},
	{Domain: "www.youtube.com", Category: "dev"},
	{Domain: "www.baidu.com", Category: "direct"},
}

// RunConsistencyAudit executes a multi-layer anti-risk consistency audit through the
// active Clash/Mihomo proxy and controller:
//  1. Live /cdn-cgi/trace exit IP proof across Claude, Cloudflare Turnstile, ChatGPT, Cursor
//  2. ASN/ISP residential classification of the observed AI exit IP
//  3. Dual-exit separation check (AI residential IP vs fallback/general exit IP)
//  4. Mihomo rule + active-leaf alignment check across AI & OAuth domains
//  5. IPv6 leak check
func RunConsistencyAudit(ctx context.Context, opts ConsistencyOptions) (*ConsistencyReport, error) {
	if opts.ProxyAddr == "" {
		return nil, fmt.Errorf("proxy address is required")
	}
	if opts.Timeout <= 0 {
		opts.Timeout = 8 * time.Second
	}

	httpClient, err := newHTTPProxyClient(opts.ProxyAddr, opts.Timeout)
	if err != nil {
		return nil, err
	}

	report := &ConsistencyReport{
		ProxyAddr: opts.ProxyAddr,
		CheckedAt: time.Now(),
	}

	// 1. Concurrent /cdn-cgi/trace probes via HTTP CONNECT proxy (domains sent directly to Clash)
	traceResults := make([]TraceProbeResult, len(defaultTraceTargets))
	endpointResults := make([]EndpointProbeResult, len(defaultEndpointTargets))
	var wg sync.WaitGroup
	for i, tgt := range defaultTraceTargets {
		wg.Add(1)
		go func(idx int, target traceTarget) {
			defer wg.Done()
			traceResults[idx] = probeCloudflareTrace(ctx, httpClient, target)
		}(i, tgt)
	}

	// Concurrently probe non-Cloudflare AI endpoints (Cursor, Antigravity, Gemini, xAI)
	for i, tgt := range defaultEndpointTargets {
		wg.Add(1)
		go func(idx int, target endpointTarget) {
			defer wg.Done()
			endpointResults[idx] = probeHTTPSEndpoint(ctx, httpClient, target)
		}(i, tgt)
	}

	// Concurrently fetch fallback/general exit IP via ipinfo.io through the proxy
	var fallbackInfo *OutboundInfo
	wg.Add(1)
	go func() {
		defer wg.Done()
		info, err := queryIPInfoURL(httpClient, "https://ipinfo.io/json")
		if err == nil && info.IP != "" {
			fallbackInfo = info
		}
	}()

	// Concurrently check IPv6 leak
	var hasIPv6 bool
	wg.Add(1)
	go func() {
		defer wg.Done()
		conn, err := net.DialTimeout("tcp6", "[2001:4860:4860::8888]:53", 2*time.Second)
		if err == nil {
			conn.Close()
			hasIPv6 = true
		}
	}()

	wg.Wait()
	report.TraceProbes = traceResults
	report.EndpointChecks = endpointResults
	report.IPv6Blocked = !hasIPv6

	// 2. Inspect AI exit IP metadata via ipinfo.io/<ip>/json if at least one trace succeeded
	var primaryAIIP string
	for _, tr := range traceResults {
		if tr.OK && tr.IP != "" {
			primaryAIIP = tr.IP
			break
		}
	}
	if primaryAIIP != "" {
		aiProfile := &ExitProfile{IP: primaryAIIP}
		if info, err := queryIPInfoURL(httpClient, fmt.Sprintf("https://ipinfo.io/%s/json", primaryAIIP)); err == nil && info.IP != "" {
			aiProfile.ASN = info.ASN
			aiProfile.Org = info.Org
			aiProfile.Country = info.Country
			aiProfile.City = info.City
			aiProfile.Region = info.Region
			aiProfile.Timezone = info.Timezone
			aiProfile.IsResidential = isResidentialOrg(info.Org)
		}
		report.AIExit = aiProfile
	}

	if fallbackInfo != nil {
		report.FallbackExit = &ExitProfile{
			IP:            fallbackInfo.IP,
			ASN:           fallbackInfo.ASN,
			Org:           fallbackInfo.Org,
			Country:       fallbackInfo.Country,
			City:          fallbackInfo.City,
			Region:        fallbackInfo.Region,
			Timezone:      fallbackInfo.Timezone,
			IsResidential: isResidentialOrg(fallbackInfo.Org),
		}
	}

	// 3. Mihomo controller rule & active-leaf consistency check (optional)
	if opts.Client != nil {
		proxies, pErr := opts.Client.GetProxies(ctx)
		rules, rErr := opts.Client.GetRules(ctx)
		if pErr == nil && rErr == nil {
			report.RouteChecks = evaluateRouteChecks(rules, proxies, defaultRouteAuditTargets)
		}
	}

	evaluateConsistencyReport(report)
	return report, nil
}

func newHTTPProxyClient(proxyAddr string, timeout time.Duration) (*http.Client, error) {
	raw := proxyAddr
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	proxyURL, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid proxy address %q: %w", proxyAddr, err)
	}
	transport := &http.Transport{
		Proxy:               http.ProxyURL(proxyURL),
		TLSHandshakeTimeout: timeout,
		TLSClientConfig:     &tls.Config{MinVersion: tls.VersionTLS12},
	}
	return &http.Client{
		Transport: transport,
		Timeout:   timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}, nil
}

func probeHTTPSEndpoint(ctx context.Context, client *http.Client, target endpointTarget) EndpointProbeResult {
	res := EndpointProbeResult{
		Domain: target.Domain,
		Label:  target.Label,
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodHead, "https://"+target.Domain+"/", nil)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	req.Header.Set("User-Agent", "curl/8.5.0")

	start := time.Now()
	resp, err := client.Do(req)
	res.LatencyMs = time.Since(start).Milliseconds()
	if err != nil {
		res.Error = err.Error()
		return res
	}
	resp.Body.Close()

	res.OK = true
	res.StatusCode = resp.StatusCode
	return res
}

func probeCloudflareTrace(ctx context.Context, client *http.Client, target traceTarget) TraceProbeResult {
	res := TraceProbeResult{
		Domain:   target.Domain,
		Label:    target.Label,
		Category: target.Category,
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://"+target.Domain+"/cdn-cgi/trace", nil)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	req.Header.Set("User-Agent", "curl/8.5.0")

	start := time.Now()
	resp, err := client.Do(req)
	res.LatencyMs = time.Since(start).Milliseconds()
	if err != nil {
		res.Error = err.Error()
		return res
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err != nil {
		res.Error = err.Error()
		return res
	}

	if resp.StatusCode != http.StatusOK {
		res.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)
		return res
	}

	kv := parseCloudflareTrace(string(body))
	res.IP = kv["ip"]
	res.Colo = kv["colo"]
	res.Loc = kv["loc"]
	res.TLS = kv["tls"]
	if res.IP == "" {
		res.Error = "trace response did not include ip field"
		return res
	}
	res.OK = true
	return res
}

// parseCloudflareTrace parses key=value lines returned by /cdn-cgi/trace.
func parseCloudflareTrace(body string) map[string]string {
	out := make(map[string]string)
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if idx := strings.IndexByte(line, '='); idx > 0 {
			out[line[:idx]] = line[idx+1:]
		}
	}
	return out
}

func isResidentialOrg(org string) bool {
	if strings.TrimSpace(org) == "" {
		return false
	}
	lower := strings.ToLower(org)
	dcKeywords := []string{
		"amazon", "aws", "google cloud", "microsoft azure", "digitalocean",
		"linode", "akamai", "vultr", "ovh", "hetzner", "cloudflare", "zenlayer",
		"alibaba", "aliyun", "tencent cloud", "huawei cloud", "oracle cloud",
		"xtom", "v.ps", "hosting", "datacenter", "data center", "colocation",
		"colo", "servers", "vps", "cloud", "cdn",
	}
	for _, kw := range dcKeywords {
		if strings.Contains(lower, kw) {
			return false
		}
	}
	return true
}

func evaluateRouteChecks(rules []RuleInfo, proxies map[string]ProxyInfo, targets []routeAuditTarget) []RouteCheckResult {
	out := make([]RouteCheckResult, 0, len(targets))
	for _, t := range targets {
		matchedRule, targetGroup := MatchDomainRule(rules, t.Domain)
		chain, leaf := ResolveGroupLeaf(proxies, targetGroup)
		out = append(out, RouteCheckResult{
			Domain:      t.Domain,
			Category:    t.Category,
			MatchedRule: matchedRule,
			TargetGroup: targetGroup,
			ActiveLeaf:  leaf,
			Chain:       chain,
		})
	}
	return out
}

// evaluateConsistencyReport computes the high-level pass/fail flags and human-readable warnings.
func evaluateConsistencyReport(report *ConsistencyReport) {
	// 1. Trace IP consistency across AI & Cloudflare challenge domains
	ipSet := make(map[string][]string)
	okCount := 0
	for _, tr := range report.TraceProbes {
		if tr.OK && tr.IP != "" {
			okCount++
			ipSet[tr.IP] = append(ipSet[tr.IP], tr.Domain)
		}
	}

	if okCount == 0 {
		report.AIExitConsistent = false
		report.Warnings = append(report.Warnings, "No AI / Cloudflare trace endpoints were reachable through proxy — check proxy port or upstream tunnel")
	} else if len(ipSet) == 1 {
		report.AIExitConsistent = true
	} else {
		report.AIExitConsistent = false
		var parts []string
		for ip, domains := range ipSet {
			parts = append(parts, fmt.Sprintf("%s (%s)", ip, strings.Join(domains, ", ")))
		}
		report.Warnings = append(report.Warnings, "Exit IP drift detected across AI/Cloudflare domains: "+strings.Join(parts, " vs "))
		report.Recommendations = append(report.Recommendations, "Ensure Claude, ChatGPT, Cursor, and challenges.cloudflare.com all route to the same residential proxy group")
	}

	// 2. Residential classification
	if report.AIExit != nil && report.AIExit.Org != "" {
		report.AIExitResidential = report.AIExit.IsResidential
		if !report.AIExit.IsResidential {
			report.Warnings = append(report.Warnings, fmt.Sprintf("AI exit IP %s belongs to a datacenter/hosting ISP (%s %s) — higher ban/captcha risk", report.AIExit.IP, report.AIExit.ASN, report.AIExit.Org))
			report.Recommendations = append(report.Recommendations, "Verify AI group is locked to your residential exit node rather than a VPS direct-out node")
		}
	}

	// 3. Dual-exit separation
	if report.AIExit != nil && report.FallbackExit != nil && report.AIExit.IP != "" && report.FallbackExit.IP != "" {
		report.DualExitActive = report.AIExit.IP != report.FallbackExit.IP
	}

	// 4. OAuth vs AI rule alignment (if Mihomo controller was queried)
	if len(report.RouteChecks) > 0 {
		var aiLeaf string
		aligned := true
		for _, rc := range report.RouteChecks {
			if rc.Category == "ai" && rc.ActiveLeaf != "" {
				if aiLeaf == "" {
					aiLeaf = rc.ActiveLeaf
				} else if rc.ActiveLeaf != aiLeaf {
					aligned = false
					report.Warnings = append(report.Warnings, fmt.Sprintf("AI domain %s resolves to %q instead of %q", rc.Domain, rc.ActiveLeaf, aiLeaf))
				}
			}
		}
		for _, rc := range report.RouteChecks {
			if rc.Category == "oauth" && aiLeaf != "" && rc.ActiveLeaf != "" && rc.ActiveLeaf != aiLeaf {
				aligned = false
				report.Warnings = append(report.Warnings, fmt.Sprintf("OAuth/anti-bot domain %s routes via %q instead of AI leaf %q — login/token IP mismatch risk", rc.Domain, rc.ActiveLeaf, aiLeaf))
				report.Recommendations = append(report.Recommendations, fmt.Sprintf("Add DOMAIN,%s to your AI proxy group", rc.Domain))
			}
		}
		report.OAuthRouteAligned = aligned && aiLeaf != ""
	} else {
		// Controller unavailable; don't block readiness on skipped rule check
		report.OAuthRouteAligned = true
	}

	// 5. IPv6 check
	if !report.IPv6Blocked {
		report.Warnings = append(report.Warnings, "Direct IPv6 connectivity detected — traffic may bypass IPv4 proxy rules or leak location")
		report.Recommendations = append(report.Recommendations, "Add IP-CIDR6,::/0,REJECT,no-resolve at the top of Clash rules and disable ipv6")
	}

	// Overall readiness: AI exit consistent + residential (if resolved) + OAuth aligned + IPv6 blocked
	residentialOK := report.AIExit == nil || report.AIExit.Org == "" || report.AIExitResidential
	report.Ready = report.AIExitConsistent && residentialOK && report.OAuthRouteAligned && report.IPv6Blocked
}
