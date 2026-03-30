package dns

// FakeIPConfig generates the DNS configuration section for sing-box
// that enables Fake-IP mode and hijacks all DNS queries.
//
// This ensures:
// 1. All DNS queries are resolved through the proxy (no corporate DNS leakage)
// 2. Fake-IP returns virtual IPs for domains, enabling transparent proxying
// 3. UDP 53 traffic is intercepted and processed by sing-box
type FakeIPConfig struct {
	// Enable Fake-IP mode
	Enabled bool
	// IPv4 CIDR range for Fake-IP (default: 198.18.0.0/15)
	IPv4Range string
	// IPv6 CIDR range for Fake-IP (default: fc00::/18)
	IPv6Range string
	// Remote DNS server URL (resolved through proxy)
	RemoteDNS string
	// Proxy outbound tag to use for remote DNS resolution
	ProxyTag string
}

// DefaultFakeIPConfig returns the default Fake-IP configuration.
func DefaultFakeIPConfig() *FakeIPConfig {
	return &FakeIPConfig{
		Enabled:   true,
		IPv4Range: "198.18.0.0/15",
		IPv6Range: "fc00::/18",
		RemoteDNS: "https://8.8.8.8/dns-query",
		ProxyTag:  "vibe-private",
	}
}

// BuildDNSServers generates the DNS servers array for sing-box config.
func (f *FakeIPConfig) BuildDNSServers() []map[string]interface{} {
	servers := []map[string]interface{}{}

	// Fake-IP server (responds with virtual IPs)
	if f.Enabled {
		servers = append(servers, map[string]interface{}{
			"tag":         "dns-fakeip",
			"address":     "fakeip",
		})
	}

	// Remote DNS (resolved through the private proxy, no leakage)
	remoteDNS := f.RemoteDNS
	if remoteDNS == "" {
		remoteDNS = "https://8.8.8.8/dns-query"
	}
	servers = append(servers, map[string]interface{}{
		"tag":      "dns-remote",
		"address":  remoteDNS,
		"detour":   f.ProxyTag,
		"strategy": "prefer_ipv4",
	})

	// Local DNS (for direct-routed traffic only)
	servers = append(servers, map[string]interface{}{
		"tag":     "dns-local",
		"address": "local",
		"detour":  "direct-out",
	})

	return servers
}

// BuildDNSRules generates the DNS rules array for sing-box config.
func (f *FakeIPConfig) BuildDNSRules() []map[string]interface{} {
	rules := []map[string]interface{}{
		// Direct outbound DNS uses local resolver
		{
			"outbound": "any",
			"server":   "dns-local",
		},
	}

	if f.Enabled {
		// All A/AAAA queries get Fake-IP responses
		rules = append(rules, map[string]interface{}{
			"query_type": []string{"A", "AAAA"},
			"server":     "dns-fakeip",
		})
	}

	return rules
}

// BuildFakeIPSection generates the fakeip section for the DNS config.
func (f *FakeIPConfig) BuildFakeIPSection() map[string]interface{} {
	if !f.Enabled {
		return nil
	}

	ipv4Range := f.IPv4Range
	if ipv4Range == "" {
		ipv4Range = "198.18.0.0/15"
	}

	return map[string]interface{}{
		"enabled":    true,
		"inet4_range": ipv4Range,
		"inet6_range": f.IPv6Range,
	}
}

// BuildRouteRule generates the DNS hijack route rule.
// This rule MUST be the first route rule to ensure all DNS traffic
// is captured by sing-box before any other routing decisions.
func BuildDNSHijackRule() map[string]interface{} {
	return map[string]interface{}{
		"protocol": "dns",
		"outbound": "dns-out",
	}
}
