package config

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestGenerateJSON_ValidConfig(t *testing.T) {
	cfg := &UserConfig{
		PrivateNode: VideLink{
			Server:   "203.0.113.1",
			Port:     443,
			Password: "test-password",
			Protocol: "hysteria2",
			SNI:      "www.microsoft.com",
			Insecure: true,
		},
		Routing: RoutingConfig{
			DefaultAction:   "proxy",
			BlockIPv6:       true,
			ProxyProcesses:  []string{"Telegram.exe", "Discord.exe"},
			DirectProcesses: []string{"WeChat.exe"},
		},
		DNS: DNSConfig{
			FakeIP:        true,
			FakeIPv4Range: "198.18.0.0/15",
			RemoteDNS:     "https://8.8.8.8/dns-query",
		},
		TUN: TUNConfig{
			MTU:     1400,
			AutoMTU: false,
		},
	}

	jsonBytes, err := GenerateJSON(cfg)
	if err != nil {
		t.Fatalf("GenerateJSON failed: %v", err)
	}

	jsonStr := string(jsonBytes)

	// Verify it's valid JSON
	var parsed map[string]interface{}
	if err := json.Unmarshal(jsonBytes, &parsed); err != nil {
		t.Fatalf("Output is not valid JSON: %v", err)
	}

	// Core structure checks
	t.Run("has_all_top_level_keys", func(t *testing.T) {
		for _, key := range []string{"log", "dns", "inbounds", "outbounds", "route"} {
			if _, ok := parsed[key]; !ok {
				t.Errorf("missing top-level key: %s", key)
			}
		}
	})

	// detour chain removed: sing-box 1.13+ rejects empty direct detour.
	// With Clash TUN, traffic is automatically captured by L1.

	t.Run("outbound_tags_present", func(t *testing.T) {
		requiredTags := []string{"vibe-private", "direct-out"}
		for _, tag := range requiredTags {
			if !strings.Contains(jsonStr, `"tag": "`+tag+`"`) {
				t.Errorf("missing outbound tag: %s", tag)
			}
		}
		// block-out and dns-out removed in sing-box 1.13 — now use rule actions
		for _, removedTag := range []string{"block-out", "dns-out"} {
			if strings.Contains(jsonStr, `"tag": "`+removedTag+`"`) {
				t.Errorf("legacy outbound tag should be removed: %s", removedTag)
			}
		}
	})

	t.Run("hysteria2_protocol", func(t *testing.T) {
		if !strings.Contains(jsonStr, `"type": "hysteria2"`) {
			t.Error("private outbound should be hysteria2 type")
		}
	})

	t.Run("tls_configured", func(t *testing.T) {
		if !strings.Contains(jsonStr, `"server_name": "www.microsoft.com"`) {
			t.Error("TLS SNI should be set for camouflage")
		}
	})

	t.Run("dns_hijack_rule", func(t *testing.T) {
		if !strings.Contains(jsonStr, `"action": "hijack-dns"`) {
			t.Error("DNS hijack-dns route rule action should be present (replaces legacy dns outbound)")
		}
	})

	t.Run("sniff_rule_action", func(t *testing.T) {
		if !strings.Contains(jsonStr, `"action": "sniff"`) {
			t.Error("sniff rule action should be present (replaces legacy inbound sniff field)")
		}
	})

	t.Run("ipv6_reject_action", func(t *testing.T) {
		if !strings.Contains(jsonStr, `"action": "reject"`) {
			t.Error("IPv6 should be rejected via rule action, not block outbound")
		}
	})

	t.Run("process_routing", func(t *testing.T) {
		if !strings.Contains(jsonStr, "Telegram.exe") {
			t.Error("process-based routing for Telegram.exe should be present")
		}
		if !strings.Contains(jsonStr, "WeChat.exe") {
			t.Error("process-based routing for WeChat.exe should be present")
		}
	})

	t.Run("tun_inbound", func(t *testing.T) {
		if !strings.Contains(jsonStr, `"type": "tun"`) {
			t.Error("TUN inbound should be present")
		}
		// sniff moved to route rule actions in 1.11+
		if strings.Contains(jsonStr, `"sniff": true`) {
			t.Error("TUN sniff field should NOT be present (moved to route rule action)")
		}
		// inet4_address renamed to address in 1.10+
		if strings.Contains(jsonStr, `"inet4_address"`) {
			t.Error("TUN should use 'address' not legacy 'inet4_address'")
		}
	})

	t.Run("dns_type_based_format", func(t *testing.T) {
		// DNS servers must use type-based format in 1.12+
		var parsed map[string]interface{}
		json.Unmarshal(jsonBytes, &parsed)
		dnsSection := parsed["dns"].(map[string]interface{})
		servers := dnsSection["servers"].([]interface{})
		for _, s := range servers {
			srv := s.(map[string]interface{})
			if _, hasType := srv["type"]; !hasType {
				t.Errorf("DNS server %v should have 'type' field (new format)", srv["tag"])
			}
			if _, hasAddr := srv["address"]; hasAddr {
				t.Errorf("DNS server %v should not have legacy 'address' field", srv["tag"])
			}
		}
	})
}

func TestGenerateJSON_NilConfig(t *testing.T) {
	_, err := GenerateJSON(nil)
	if err == nil {
		t.Error("GenerateJSON should fail with nil config")
	}
}

func TestGenerateJSON_MissingServer(t *testing.T) {
	cfg := &UserConfig{
		PrivateNode: VideLink{
			Protocol: "hysteria2",
			// Server is empty
		},
	}

	_, err := GenerateJSON(cfg)
	if err == nil {
		t.Error("GenerateJSON should fail when server address is missing")
	}
}

func TestGenerateJSON_DefaultMTU(t *testing.T) {
	cfg := &UserConfig{
		PrivateNode: VideLink{
			Server:   "1.2.3.4",
			Port:     443,
			Password: "test",
			Protocol: "hysteria2",
		},
		TUN: TUNConfig{
			MTU: 0, // Should default to 1400
		},
	}

	jsonBytes, err := GenerateJSON(cfg)
	if err != nil {
		t.Fatalf("GenerateJSON failed: %v", err)
	}

	if !strings.Contains(string(jsonBytes), `"mtu": 1400`) {
		t.Error("default MTU should be 1400 for nested tunnel safety")
	}
}

func TestGenerateJSON_DirectDefaultAction(t *testing.T) {
	cfg := &UserConfig{
		PrivateNode: VideLink{
			Server:   "1.2.3.4",
			Port:     443,
			Password: "test",
			Protocol: "hysteria2",
		},
		Routing: RoutingConfig{
			DefaultAction: "direct",
		},
	}

	jsonBytes, err := GenerateJSON(cfg)
	if err != nil {
		t.Fatalf("GenerateJSON failed: %v", err)
	}

	var parsed SingboxConfig
	json.Unmarshal(jsonBytes, &parsed)

	if parsed.Route.Final != "direct-out" {
		t.Errorf("route.final should be 'direct-out' when default action is 'direct', got: %s", parsed.Route.Final)
	}
}

func TestGenerateJSON_PortHopping(t *testing.T) {
	cfg := &UserConfig{
		PrivateNode: VideLink{
			Server:      "1.2.3.4",
			Port:        443,
			Password:    "test",
			Protocol:    "hysteria2",
			PortHopping: "20000-40000",
		},
	}

	jsonBytes, err := GenerateJSON(cfg)
	if err != nil {
		t.Fatalf("GenerateJSON failed: %v", err)
	}

	if !strings.Contains(string(jsonBytes), "20000-40000") {
		t.Error("port hopping range should be present in config")
	}
}

// DNS Anti-Leak Tests
// These verify that DNS queries never leak to the system/ISP resolver.

func TestDNSAntiLeak_DefaultEncryptedDNS(t *testing.T) {
	cfg := &UserConfig{
		PrivateNode: VideLink{
			Server:   "1.2.3.4",
			Port:     443,
			Password: "test",
			Protocol: "hysteria2",
		},
		// No DNS config — should use secure defaults
	}

	jsonBytes, err := GenerateJSON(cfg)
	if err != nil {
		t.Fatalf("GenerateJSON failed: %v", err)
	}
	jsonStr := string(jsonBytes)

	t.Run("default_dns_is_encrypted_doh", func(t *testing.T) {
		// In new format, DoH is represented as type:https + server:1.1.1.1
		if !strings.Contains(jsonStr, `"type": "https"`) {
			t.Error("default DNS should use type 'https' (DoH)")
		}
		if !strings.Contains(jsonStr, `"server": "1.1.1.1"`) {
			t.Error("default DNS server should be 1.1.1.1")
		}
	})

	t.Run("has_backup_dot_server", func(t *testing.T) {
		// In new format, DoT is represented as type:tls + server:8.8.8.8
		if !strings.Contains(jsonStr, `"type": "tls"`) {
			t.Error("should have DoT backup DNS server (type: tls)")
		}
		if !strings.Contains(jsonStr, `"server": "8.8.8.8"`) {
			t.Error("backup DNS server should be 8.8.8.8")
		}
	})

	t.Run("dns_routed_through_tunnel", func(t *testing.T) {
		// Both dns-remote and dns-remote-backup must route via the tunnel
		if !strings.Contains(jsonStr, `"dns-remote"`) {
			t.Error("should have dns-remote server tag")
		}
		if !strings.Contains(jsonStr, `"dns-remote-backup"`) {
			t.Error("should have dns-remote-backup server tag")
		}
		// The detour must be vibe-private (through tunnel), not direct
		var parsed map[string]interface{}
		json.Unmarshal(jsonBytes, &parsed)
		dnsSection := parsed["dns"].(map[string]interface{})
		servers := dnsSection["servers"].([]interface{})
		for _, s := range servers {
			srv := s.(map[string]interface{})
			tag := srv["tag"].(string)
			if tag == "dns-remote" || tag == "dns-remote-backup" {
				detour, ok := srv["detour"].(string)
				if !ok || detour != "vibe-private" {
					t.Errorf("DNS server %s must detour through 'vibe-private' (tunnel), got: %s", tag, detour)
				}
			}
		}
	})

	t.Run("final_dns_is_remote_not_local", func(t *testing.T) {
		var parsed SingboxConfig
		json.Unmarshal(jsonBytes, &parsed)
		if parsed.DNS.Final != "dns-remote" {
			t.Errorf("DNS final should be 'dns-remote' (encrypted), not '%s' — prevents ISP DNS leak", parsed.DNS.Final)
		}
	})

	t.Run("dns_local_not_final", func(t *testing.T) {
		var parsed SingboxConfig
		json.Unmarshal(jsonBytes, &parsed)
		if parsed.DNS.Final == "dns-local" {
			t.Error("dns-local must NOT be the final resolver — that leaks DNS to system/ISP")
		}
	})
}

func TestDNSAntiLeak_CustomRemoteDNS(t *testing.T) {
	cfg := &UserConfig{
		PrivateNode: VideLink{
			Server:   "1.2.3.4",
			Port:     443,
			Password: "test",
			Protocol: "hysteria2",
		},
		DNS: DNSConfig{
			RemoteDNS: "https://dns.quad9.net/dns-query",
		},
	}

	jsonBytes, err := GenerateJSON(cfg)
	if err != nil {
		t.Fatalf("GenerateJSON failed: %v", err)
	}

	if !strings.Contains(string(jsonBytes), "dns.quad9.net") {
		t.Error("custom remote DNS should be respected in config")
	}
}

// TestGenerateJSON_ProxyMode validates SOCKS5/HTTP proxy mode (non-TUN).
func TestGenerateJSON_ProxyMode(t *testing.T) {
	cfg := &UserConfig{
		PrivateNode: VideLink{
			Server:   "203.0.113.1",
			Port:     443,
			Password: "test-password",
			Protocol: "hysteria2",
			SNI:      "www.microsoft.com",
			Insecure: true,
		},
		Routing: RoutingConfig{
			DefaultAction: "proxy",
			BlockIPv6:     true,
		},
		DNS: DNSConfig{
			FakeIP:    true,
			RemoteDNS: "https://8.8.8.8/dns-query",
		},
		TUN: TUNConfig{
			Mode:       "proxy",
			ListenPort: 7891,
		},
	}

	jsonBytes, err := GenerateJSON(cfg)
	if err != nil {
		t.Fatalf("GenerateJSON failed: %v", err)
	}

	jsonStr := string(jsonBytes)

	t.Run("uses_mixed_inbound", func(t *testing.T) {
		if !strings.Contains(jsonStr, `"type": "mixed"`) {
			t.Error("proxy mode should use 'mixed' inbound type")
		}
	})

	t.Run("no_tun_inbound", func(t *testing.T) {
		if strings.Contains(jsonStr, `"type": "tun"`) {
			t.Error("proxy mode should NOT have TUN inbound")
		}
	})

	t.Run("listens_on_localhost", func(t *testing.T) {
		if !strings.Contains(jsonStr, `"listen": "127.0.0.1"`) {
			t.Error("proxy should listen on 127.0.0.1")
		}
	})

	t.Run("listen_port", func(t *testing.T) {
		if !strings.Contains(jsonStr, `"listen_port": 7891`) {
			t.Error("proxy should listen on port 7891")
		}
	})

	t.Run("still_has_outbounds", func(t *testing.T) {
		if !strings.Contains(jsonStr, `"vibe-private"`) {
			t.Error("proxy mode should still have proxy outbounds")
		}
	})

	t.Run("still_has_dns", func(t *testing.T) {
		if !strings.Contains(jsonStr, `"dns-remote"`) {
			t.Error("proxy mode should still have DNS servers")
		}
	})

	// Regression: fake-IP must be disabled in proxy mode.
	// When enabled, SOCKS5 clients receive fake IPs that the remote Hysteria2 server
	// cannot resolve, causing a 5-second connection timeout.
	t.Run("no_fakeip_in_proxy_mode", func(t *testing.T) {
		if strings.Contains(jsonStr, `"type": "fakeip"`) {
			t.Error("proxy mode must NOT include fakeip DNS server — SOCKS5 clients send domain names directly, fake IPs cause Hysteria2 timeout")
		}
		if strings.Contains(jsonStr, `"dns-fakeip"`) {
			t.Error("proxy mode must NOT reference dns-fakeip in DNS rules")
		}
	})
}

// TestGenerateJSON_TUNMode_FakeIPEnabled validates that fake-IP IS enabled in TUN mode.
// TUN mode intercepts all DNS queries, so fake-IP works correctly there.
func TestGenerateJSON_TUNMode_FakeIPEnabled(t *testing.T) {
	cfg := &UserConfig{
		PrivateNode: VideLink{
			Server:   "203.0.113.1",
			Port:     443,
			Password: "test-password",
			Protocol: "hysteria2",
		},
		DNS: DNSConfig{
			FakeIP:    true,
			RemoteDNS: "https://8.8.8.8/dns-query",
		},
		TUN: TUNConfig{
			Mode: "tun", // explicit TUN mode
		},
	}

	jsonBytes, err := GenerateJSON(cfg)
	if err != nil {
		t.Fatalf("GenerateJSON failed: %v", err)
	}

	jsonStr := string(jsonBytes)

	t.Run("has_tun_inbound", func(t *testing.T) {
		if !strings.Contains(jsonStr, `"type": "tun"`) {
			t.Error("TUN mode should use 'tun' inbound type")
		}
	})

	t.Run("fakeip_enabled_in_tun_mode", func(t *testing.T) {
		if !strings.Contains(jsonStr, `"type": "fakeip"`) {
			t.Error("TUN mode with FakeIP:true should include fakeip DNS server")
		}
	})

	t.Run("fakeip_rule_present", func(t *testing.T) {
		if !strings.Contains(jsonStr, `"dns-fakeip"`) {
			t.Error("TUN mode should have dns-fakeip rule")
		}
	})
}

// TestDefaultUserConfig_DirectFirst verifies the new safe default:
// TUN mode must NOT route all traffic through proxy by default.
// DefaultAction must be "direct" so only ProxyDomains go through the tunnel.
func TestDefaultUserConfig_DirectFirst(t *testing.T) {
	cfg := DefaultUserConfig()

	t.Run("default_action_is_direct", func(t *testing.T) {
		if cfg.Routing.DefaultAction != "direct" {
			t.Errorf("DefaultAction must be 'direct' to prevent TUN from killing tools like Antigravity; got: %q", cfg.Routing.DefaultAction)
		}
	})

	t.Run("has_ai_proxy_domains", func(t *testing.T) {
		if len(cfg.Routing.ProxyDomains) == 0 {
			t.Error("DefaultUserConfig must include AI service proxy domains; got empty list")
		}
	})

	t.Run("includes_anthropic", func(t *testing.T) {
		found := false
		for _, d := range cfg.Routing.ProxyDomains {
			if d == "anthropic.com" {
				found = true
				break
			}
		}
		if !found {
			t.Error("DefaultUserConfig proxy domains must include 'anthropic.com'")
		}
	})

	t.Run("includes_claude_ai", func(t *testing.T) {
		found := false
		for _, d := range cfg.Routing.ProxyDomains {
			if d == "claude.ai" {
				found = true
				break
			}
		}
		if !found {
			t.Error("DefaultUserConfig proxy domains must include 'claude.ai'")
		}
	})
}

// TestGenerateJSON_TUN_DirectFirst validates TUN mode with direct-first routing.
// This is the key design: most traffic goes direct, only AI domains go through tunnel.
func TestGenerateJSON_TUN_DirectFirst(t *testing.T) {
	cfg := DefaultUserConfig()
	cfg.PrivateNode = VideLink{
		Server:   "119.230.1.1",
		Port:     443,
		Password: "test",
		Protocol: "hysteria2",
		SNI:      "www.microsoft.com",
		Insecure: true,
	}
	cfg.TUN.Mode = "tun"
	// DefaultAction = "direct" is already set by DefaultUserConfig

	jsonBytes, err := GenerateJSON(cfg)
	if err != nil {
		t.Fatalf("GenerateJSON failed: %v", err)
	}

	var parsed SingboxConfig
	if err := json.Unmarshal(jsonBytes, &parsed); err != nil {
		t.Fatalf("Output is not valid JSON: %v", err)
	}

	t.Run("route_final_is_direct_out", func(t *testing.T) {
		if parsed.Route.Final != "direct-out" {
			t.Errorf("TUN direct-first: route.final must be 'direct-out', got: %q — all unlisted traffic should go direct, not through proxy", parsed.Route.Final)
		}
	})

	t.Run("ai_domains_have_proxy_rule", func(t *testing.T) {
		jsonStr := string(jsonBytes)
		// The ProxyDomains should generate a domain_suffix rule pointing to vibe-private
		if !strings.Contains(jsonStr, "anthropic.com") {
			t.Error("AI domains (e.g. anthropic.com) should appear in route rules as proxy targets")
		}
		if !strings.Contains(jsonStr, "vibe-private") {
			t.Error("route rules must reference 'vibe-private' outbound for AI domains")
		}
	})

	t.Run("has_tun_inbound", func(t *testing.T) {
		jsonStr := string(jsonBytes)
		if !strings.Contains(jsonStr, `"type": "tun"`) {
			t.Error("TUN mode should use 'tun' inbound")
		}
	})
}

// TestDefaultAIProxyDomains validates the built-in AI domain list.
// Only Anthropic/Claude is required — other services are opt-in (accessible via transparent proxy).
func TestDefaultAIProxyDomains(t *testing.T) {
	required := map[string]string{
		"anthropic.com": "Claude/Anthropic API — commonly geo-blocked in China",
		"claude.ai":     "Claude web interface",
	}

	domainSet := make(map[string]bool)
	for _, d := range DefaultAIProxyDomains {
		domainSet[d] = true
	}

	for domain, desc := range required {
		t.Run("has_"+strings.ReplaceAll(domain, ".", "_"), func(t *testing.T) {
			if !domainSet[domain] {
				t.Errorf("DefaultAIProxyDomains must include %q (%s)", domain, desc)
			}
		})
	}

	t.Run("not_empty", func(t *testing.T) {
		if len(DefaultAIProxyDomains) == 0 {
			t.Error("DefaultAIProxyDomains must not be empty")
		}
	})
}

// TestGenerateJSON_TUN_ProxyDomainsRule verifies that ProxyDomains generate
// a domain_suffix route rule pointing to vibe-private outbound.
func TestGenerateJSON_TUN_ProxyDomainsRule(t *testing.T) {
	cfg := &UserConfig{
		PrivateNode: VideLink{
			Server:   "1.2.3.4",
			Port:     443,
			Password: "test",
			Protocol: "hysteria2",
		},
		Routing: RoutingConfig{
			DefaultAction: "direct",
			ProxyDomains:  []string{"anthropic.com", "openai.com"},
		},
		TUN: TUNConfig{Mode: "tun"},
	}

	jsonBytes, err := GenerateJSON(cfg)
	if err != nil {
		t.Fatalf("GenerateJSON failed: %v", err)
	}

	jsonStr := string(jsonBytes)

	t.Run("domain_suffix_rule_present", func(t *testing.T) {
		if !strings.Contains(jsonStr, "domain_suffix") {
			t.Error("ProxyDomains should generate a 'domain_suffix' route rule")
		}
	})

	t.Run("anthropic_in_rule", func(t *testing.T) {
		if !strings.Contains(jsonStr, "anthropic.com") {
			t.Error("anthropic.com should appear in route rules")
		}
	})

	t.Run("openai_in_rule", func(t *testing.T) {
		if !strings.Contains(jsonStr, "openai.com") {
			t.Error("openai.com should appear in route rules")
		}
	})

	t.Run("rule_outbound_is_vibe_private", func(t *testing.T) {
		// Parse route rules and verify the domain_suffix rule uses vibe-private
		var parsed SingboxConfig
		json.Unmarshal(jsonBytes, &parsed)
		found := false
		for _, rule := range parsed.Route.Rules {
			ruleMap, ok := rule.(map[string]interface{})
			if !ok { continue }
			if _, hasDomain := ruleMap["domain_suffix"]; hasDomain {
				if outbound, _ := ruleMap["outbound"].(string); outbound == "vibe-private" {
					found = true
					break
				}
			}
		}
		if !found {
			t.Error("ProxyDomains route rule must have outbound 'vibe-private'")
		}
	})
}
