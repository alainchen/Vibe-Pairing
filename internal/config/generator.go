package config

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

// parseDNSServer converts a DNS address string (e.g. "https://8.8.8.8/dns-query")
// to the new sing-box 1.12+ type-based server format.
func parseDNSServer(address, tag, detour string) map[string]interface{} {
	result := map[string]interface{}{
		"tag": tag,
	}
	if detour != "" {
		result["detour"] = detour
	}

	switch {
	case strings.HasPrefix(address, "https://"):
		u, err := url.Parse(address)
		if err == nil {
			result["type"] = "https"
			result["server"] = u.Hostname()
			if u.Path != "" && u.Path != "/" {
				result["path"] = u.Path
			}
		} else {
			result["type"] = "https"
			result["server"] = strings.TrimPrefix(address, "https://")
		}
	case strings.HasPrefix(address, "tls://"):
		result["type"] = "tls"
		result["server"] = strings.TrimPrefix(address, "tls://")
	case strings.HasPrefix(address, "quic://"):
		result["type"] = "quic"
		result["server"] = strings.TrimPrefix(address, "quic://")
	case address == "local":
		result["type"] = "local"
	case address == "fakeip":
		result["type"] = "fakeip"
	default:
		// Plain IP like "8.8.8.8" → UDP DNS
		result["type"] = "udp"
		result["server"] = address
	}

	return result
}

// SingboxConfig represents a complete sing-box configuration.
type SingboxConfig struct {
	Log       LogConfig        `json:"log"`
	DNS       SingboxDNS       `json:"dns"`
	Inbounds  []interface{}    `json:"inbounds"`
	Outbounds []interface{}    `json:"outbounds"`
	Route     SingboxRoute     `json:"route"`
}

// LogConfig defines sing-box logging behavior.
type LogConfig struct {
	Level     string `json:"level"`
	Timestamp bool   `json:"timestamp"`
}

// SingboxDNS defines the DNS section of sing-box config.
type SingboxDNS struct {
	Servers []interface{} `json:"servers"`
	Rules   []interface{} `json:"rules"`
	Final   string        `json:"final"`
}

// SingboxRoute defines the route section of sing-box config.
type SingboxRoute struct {
	Rules                 []interface{}          `json:"rules"`
	Final                 string                 `json:"final"`
	AutoDetectInterface   bool                   `json:"auto_detect_interface"`
	DefaultDomainResolver map[string]interface{} `json:"default_domain_resolver,omitempty"`
}

// GenerateSingboxConfig generates a complete sing-box JSON configuration
// that implements the nested proxy chain:
//   App -> TUN/Proxy -> Hysteria2(Remote L2 Node) --detour--> Direct(L1 Gateway) -> Internet
func GenerateSingboxConfig(cfg *UserConfig) (*SingboxConfig, error) {
	if cfg == nil {
		return nil, fmt.Errorf("user config is nil")
	}

	if cfg.PrivateNode.Server == "" {
		return nil, fmt.Errorf("private node server address is required")
	}

	mode := cfg.TUN.Mode
	if mode == "" {
		mode = "tun" // default
	}

	var inbounds []interface{}
	switch mode {
	case "proxy":
		inbounds = buildMixedInbound(cfg)
	default:
		inbounds = buildInbounds(cfg)
	}

	sbConfig := &SingboxConfig{
		Log: LogConfig{
			Level:     "info",
			Timestamp: true,
		},
		DNS:       buildDNS(cfg, mode),
		Inbounds:  inbounds,
		Outbounds: buildOutbounds(cfg),
		Route:     buildRoute(cfg),
	}

	return sbConfig, nil
}

// GenerateJSON generates the sing-box configuration as formatted JSON bytes.
func GenerateJSON(cfg *UserConfig) ([]byte, error) {
	sbConfig, err := GenerateSingboxConfig(cfg)
	if err != nil {
		return nil, err
	}

	data, err := json.MarshalIndent(sbConfig, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal config: %w", err)
	}

	return data, nil
}

// buildDNS constructs the DNS section with anti-leak DoH/DoT.
// Uses sing-box 1.12+ new DNS server format (type-based, not address-based).
// In proxy mode, fake-IP is disabled: SOCKS5 clients send domain names directly,
// so fake-IP would cause the remote server to receive unresolvable fake addresses.
func buildDNS(cfg *UserConfig, mode string) SingboxDNS {
	fakeIPv4Range := cfg.DNS.FakeIPv4Range
	if fakeIPv4Range == "" {
		fakeIPv4Range = "198.18.0.0/15"
	}

	// Parse remote DNS to determine type and server
	remoteDNS := cfg.DNS.RemoteDNS
	if remoteDNS == "" {
		remoteDNS = "https://1.1.1.1/dns-query"
	}

	remoteServer := parseDNSServer(remoteDNS, "dns-remote", "vibe-private")

	servers := []interface{}{
		// Primary: encrypted DNS through the tunnel (no leak)
		remoteServer,
		// Backup: DoT for resilience
		map[string]interface{}{
			"type":   "tls",
			"tag":    "dns-remote-backup",
			"server": "8.8.8.8",
			"detour": "vibe-private",
		},
	}

	// Fake-IP only works in TUN mode (where sing-box intercepts all DNS queries).
	// In proxy mode, apps send domain names through SOCKS5 directly — fake-IP is harmful.
	useFakeIP := cfg.DNS.FakeIP && mode != "proxy"

	if useFakeIP {
		servers = append(servers, map[string]interface{}{
			"type": "fakeip",
			"tag":  "dns-fakeip",
		})
	}

	// Local DNS ONLY for resolving outbound server addresses (anti-loop)
	servers = append(servers, map[string]interface{}{
		"type":   "local",
		"tag":    "dns-local",
		"detour": "direct-out",
	})

	rules := []interface{}{}

	if useFakeIP {
		rules = append(rules, map[string]interface{}{
			"query_type": []string{"A", "AAAA"},
			"server":     "dns-fakeip",
		})
	}

	// Default: ALL user DNS goes through encrypted remote (anti-leak)
	finalDNS := "dns-remote"

	return SingboxDNS{
		Servers: servers,
		Rules:   rules,
		Final:   finalDNS,
	}
}

// buildInbounds constructs the inbound section (TUN mode).
// Uses sing-box 1.10+ merged address field and 1.11+ rule-based sniff.
func buildInbounds(cfg *UserConfig) []interface{} {
	mtu := cfg.TUN.MTU
	if mtu <= 0 {
		mtu = 1400 // Safe default for nested tunnels
	}

	tunInbound := map[string]interface{}{
		"type":           "tun",
		"tag":            "tun-in",
		"interface_name": "vibe-tun",
		"mtu":            mtu,
		"address":        []string{"172.19.0.1/30"},
		"auto_route":     true,
		"strict_route":   true,
		"stack":          "system",
	}

	return []interface{}{tunInbound}
}

// buildMixedInbound constructs a mixed (HTTP+SOCKS5) inbound on localhost.
// This is an alternative to TUN mode — only proxies apps that set HTTPS_PROXY.
func buildMixedInbound(cfg *UserConfig) []interface{} {
	port := cfg.TUN.ListenPort
	if port <= 0 {
		port = 7891
	}

	mixedInbound := map[string]interface{}{
		"type":        "mixed",
		"tag":         "mixed-in",
		"listen":      "127.0.0.1",
		"listen_port": port,
	}

	return []interface{}{mixedInbound}
}

// buildOutbounds constructs the outbound chain.
// In proxy mode with an existing L1 (e.g. Clash TUN), sing-box's outbound
// traffic is automatically captured by L1 — no explicit detour needed.
// sing-box 1.13+ rejects detour to an empty direct outbound.
func buildOutbounds(cfg *UserConfig) []interface{} {
	node := cfg.PrivateNode

	// L2: Private proxy (Remote residential node)
	privateOutbound := map[string]interface{}{
		"type":        node.Protocol,
		"tag":         "vibe-private",
		"server":      node.Server,
		"server_port": node.Port,
		"password":    node.Password,
		"tls": map[string]interface{}{
			"enabled":     true,
			"insecure":    node.Insecure,
			"server_name": node.SNI,
		},
	}

	// When coexisting with another TUN (e.g. Clash Verge), bind to the
	// physical NIC so Hy2 UDP bypasses the other TUN's routing table.
	if cfg.TUN.BindInterface != "" {
		privateOutbound["bind_interface"] = cfg.TUN.BindInterface
	}

	// Add port hopping if configured
	if node.PortHopping != "" {
		privateOutbound["hop_ports"] = node.PortHopping
		privateOutbound["hop_interval"] = "30s"
	}

	// Direct outbound for bypassed traffic and DNS resolution
	directOut := map[string]interface{}{
		"type": "direct",
		"tag":  "direct-out",
	}

	return []interface{}{
		privateOutbound,
		directOut,
	}
}


// buildRoute constructs the routing rules.
// Uses sing-box 1.11+ rule actions (sniff, hijack-dns, reject) instead of legacy outbounds.
//
// v0.8.0+: When ProxyGroups are defined, uses ActiveProxyDomains()/ActiveProxyProcesses()
// to aggregate all enabled groups into deduplicated routing rules.
// sing-box only has one proxy outbound (vibe-private), so groups are flattened.
func buildRoute(cfg *UserConfig) SingboxRoute {
	rules := []interface{}{
		// Sniff: detect protocol for all inbound traffic (replaces inbound sniff field)
		map[string]interface{}{
			"action": "sniff",
		},
		// DNS hijacking: intercept DNS and handle via sing-box DNS engine
		map[string]interface{}{
			"protocol": "dns",
			"action":   "hijack-dns",
		},
	}

	// Block IPv6 to prevent leakage (using reject action, not block outbound)
	if cfg.Routing.BlockIPv6 {
		rules = append(rules, map[string]interface{}{
			"ip_version": 6,
			"action":     "reject",
		})
	}

	// Localhost / private network direct — MUST come before process rules.
	// Without this, TUN + PROCESS-NAME rules would route local traffic
	// (e.g., LiteLLM gateway on 127.0.0.1:4000) through the tunnel.
	rules = append(rules, map[string]interface{}{
		"ip_cidr": []string{
			"127.0.0.0/8",
			"10.0.0.0/8",
			"172.16.0.0/12",
			"192.168.0.0/16",
		},
		"outbound": "direct-out",
	})

	// Proxy process routing (v0.8.0+: aggregated from enabled ProxyGroups)
	// In TUN mode, PROCESS-NAME captures ALL traffic from the process
	// regardless of destination domain — this guarantees complete coverage
	// for Claude/AI traffic including CDN/edge endpoints.
	proxyProcs := cfg.Routing.ActiveProxyProcesses()
	if len(proxyProcs) > 0 {
		rules = append(rules, map[string]interface{}{
			"process_name": proxyProcs,
			"outbound":     "vibe-private",
		})
	}

	// Process-based routing: direct specific processes
	if len(cfg.Routing.DirectProcesses) > 0 {
		rules = append(rules, map[string]interface{}{
			"process_name": cfg.Routing.DirectProcesses,
			"outbound":     "direct-out",
		})
	}

	// Proxy domain routing (v0.8.0+: aggregated from enabled ProxyGroups)
	proxyDomains := cfg.Routing.ActiveProxyDomains()
	if len(proxyDomains) > 0 {
		rules = append(rules, map[string]interface{}{
			"domain_suffix": proxyDomains,
			"outbound":      "vibe-private",
		})
	}

	// Domain-based routing: direct specific domains
	if len(cfg.Routing.DirectDomains) > 0 {
		rules = append(rules, map[string]interface{}{
			"domain_suffix": cfg.Routing.DirectDomains,
			"outbound":      "direct-out",
		})
	}

	// Determine final/default action
	finalOutbound := "vibe-private"
	if cfg.Routing.DefaultAction == "direct" {
		finalOutbound = "direct-out"
	}

	return SingboxRoute{
		Rules:               rules,
		Final:               finalOutbound,
		AutoDetectInterface: true,
		DefaultDomainResolver: map[string]interface{}{
			"server": "dns-local",
		},
	}
}
