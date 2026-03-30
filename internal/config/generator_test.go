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

	t.Run("detour_chain_exists", func(t *testing.T) {
		// The critical nesting logic: Hysteria2 outbound must detour through company-gateway
		if !strings.Contains(jsonStr, `"detour": "company-gateway"`) {
			t.Error("missing detour chain: vibe-private should detour through company-gateway")
		}
	})

	t.Run("outbound_tags_present", func(t *testing.T) {
		requiredTags := []string{"vibe-private", "company-gateway", "direct-out", "block-out", "dns-out"}
		for _, tag := range requiredTags {
			if !strings.Contains(jsonStr, `"tag": "`+tag+`"`) {
				t.Errorf("missing outbound tag: %s", tag)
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

	t.Run("ipv6_blocked", func(t *testing.T) {
		if !strings.Contains(jsonStr, `"ip_version": 6`) {
			t.Error("IPv6 should be blocked to prevent leakage")
		}
	})

	t.Run("dns_fakeip", func(t *testing.T) {
		if !strings.Contains(jsonStr, `"dns-fakeip"`) {
			t.Error("Fake-IP DNS server should be present")
		}
	})

	t.Run("dns_hijack_rule", func(t *testing.T) {
		if !strings.Contains(jsonStr, `"protocol": "dns"`) {
			t.Error("DNS hijack route rule should be present")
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
		if !strings.Contains(jsonStr, `"sniff": true`) {
			t.Error("TUN sniff should be enabled")
		}
	})

	t.Run("mtu_set", func(t *testing.T) {
		if !strings.Contains(jsonStr, `"mtu": 1400`) {
			t.Error("MTU should be set to 1400")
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
