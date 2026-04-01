package config

import (
	"encoding/json"
	"fmt"
)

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
	Rules             []interface{} `json:"rules"`
	Final             string        `json:"final"`
	AutoDetectInterface bool        `json:"auto_detect_interface"`
}

// GenerateSingboxConfig generates a complete sing-box JSON configuration
// that implements the nested proxy chain:
//   App -> TUN -> Hysteria2(Remote L2 Node) --detour--> Direct(L1 Gateway) -> Internet
func GenerateSingboxConfig(cfg *UserConfig) (*SingboxConfig, error) {
	if cfg == nil {
		return nil, fmt.Errorf("user config is nil")
	}

	if cfg.PrivateNode.Server == "" {
		return nil, fmt.Errorf("private node server address is required")
	}

	sbConfig := &SingboxConfig{
		Log: LogConfig{
			Level:     "info",
			Timestamp: true,
		},
		DNS:       buildDNS(cfg),
		Inbounds:  buildInbounds(cfg),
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
func buildDNS(cfg *UserConfig) SingboxDNS {
	fakeIPv4Range := cfg.DNS.FakeIPv4Range
	if fakeIPv4Range == "" {
		fakeIPv4Range = "198.18.0.0/15"
	}

	remoteDNS := cfg.DNS.RemoteDNS
	if remoteDNS == "" {
		remoteDNS = "https://1.1.1.1/dns-query"
	}

	servers := []interface{}{
		// Primary: encrypted DNS through the tunnel (no leak)
		map[string]interface{}{
			"tag":      "dns-remote",
			"address":  remoteDNS,
			"detour":   "vibe-private",
			"strategy": "prefer_ipv4",
		},
		// Backup: DoT for resilience
		map[string]interface{}{
			"tag":      "dns-remote-backup",
			"address":  "tls://8.8.8.8",
			"detour":   "vibe-private",
			"strategy": "prefer_ipv4",
		},
	}

	// Add Fake-IP server if enabled
	if cfg.DNS.FakeIP {
		servers = append(servers, map[string]interface{}{
			"tag":     "dns-fakeip",
			"address": "fakeip",
		})
	}

	// Local DNS ONLY for resolving outbound server addresses (anti-loop)
	servers = append(servers, map[string]interface{}{
		"tag":     "dns-local",
		"address": "local",
		"detour":  "direct-out",
	})

	rules := []interface{}{
		// Route sing-box's own outbound DNS through local (prevent loop)
		map[string]interface{}{
			"outbound": "any",
			"server":   "dns-local",
		},
	}

	if cfg.DNS.FakeIP {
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
func buildInbounds(cfg *UserConfig) []interface{} {
	mtu := cfg.TUN.MTU
	if mtu <= 0 {
		mtu = 1400 // Safe default for nested tunnels
	}

	tunInbound := map[string]interface{}{
		"type":                     "tun",
		"tag":                      "tun-in",
		"interface_name":           "vibe-tun",
		"mtu":                      mtu,
		"inet4_address":            "172.19.0.1/30",
		"auto_route":               true,
		"strict_route":             true,
		"sniff":                    true,
		"sniff_override_destination": true,
		"stack":                    "system", // Use system stack for Wintun compatibility
	}

	return []interface{}{tunInbound}
}

// buildOutbounds constructs the outbound chain:
//   vibe-private (Hysteria2) --detour--> company-gateway (Direct) --> Internet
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
		// KEY: detour through company gateway (L1)
		"detour": "company-gateway",
	}

	// Add port hopping if configured
	if node.PortHopping != "" {
		privateOutbound["hop_ports"] = node.PortHopping
		privateOutbound["hop_interval"] = "30s"
	}

	// L1: Company gateway (transparent, direct connection)
	companyGateway := map[string]interface{}{
		"type": "direct",
		"tag":  "company-gateway",
	}

	// Direct outbound for bypassed traffic
	directOut := map[string]interface{}{
		"type": "direct",
		"tag":  "direct-out",
	}

	// Block outbound for rejected traffic (IPv6, etc.)
	blockOut := map[string]interface{}{
		"type": "block",
		"tag":  "block-out",
	}

	// DNS outbound
	dnsOut := map[string]interface{}{
		"type": "dns",
		"tag":  "dns-out",
	}

	return []interface{}{
		privateOutbound,
		companyGateway,
		directOut,
		blockOut,
		dnsOut,
	}
}

// buildRoute constructs the routing rules.
func buildRoute(cfg *UserConfig) SingboxRoute {
	rules := []interface{}{
		// DNS hijacking: force all DNS through sing-box
		map[string]interface{}{
			"protocol": "dns",
			"outbound": "dns-out",
		},
	}

	// Block IPv6 to prevent leakage
	if cfg.Routing.BlockIPv6 {
		rules = append(rules, map[string]interface{}{
			"ip_version": 6,
			"outbound":   "block-out",
		})
	}

	// Process-based routing: proxy specific processes
	if len(cfg.Routing.ProxyProcesses) > 0 {
		rules = append(rules, map[string]interface{}{
			"process_name": cfg.Routing.ProxyProcesses,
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

	// Domain-based routing: proxy specific domains
	if len(cfg.Routing.ProxyDomains) > 0 {
		rules = append(rules, map[string]interface{}{
			"domain_suffix": cfg.Routing.ProxyDomains,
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
	}
}
