package dns

import (
	"testing"
)

func TestDefaultFakeIPConfig(t *testing.T) {
	cfg := DefaultFakeIPConfig()

	if !cfg.Enabled {
		t.Error("Fake-IP should be enabled by default")
	}
	if cfg.IPv4Range != "198.18.0.0/15" {
		t.Errorf("IPv4Range: got %s, want 198.18.0.0/15", cfg.IPv4Range)
	}
	if cfg.ProxyTag != "vibe-private" {
		t.Errorf("ProxyTag: got %s, want vibe-private", cfg.ProxyTag)
	}
}

func TestBuildDNSServers(t *testing.T) {
	cfg := DefaultFakeIPConfig()
	servers := cfg.BuildDNSServers()

	if len(servers) < 3 {
		t.Fatalf("expected at least 3 DNS servers, got %d", len(servers))
	}

	t.Run("has_fakeip_server", func(t *testing.T) {
		found := false
		for _, s := range servers {
			if s["tag"] == "dns-fakeip" {
				found = true
				if s["address"] != "fakeip" {
					t.Errorf("fakeip server address should be 'fakeip', got: %v", s["address"])
				}
			}
		}
		if !found {
			t.Error("missing dns-fakeip server")
		}
	})

	t.Run("remote_dns_through_proxy", func(t *testing.T) {
		found := false
		for _, s := range servers {
			if s["tag"] == "dns-remote" {
				found = true
				if s["detour"] != "vibe-private" {
					t.Errorf("remote DNS detour should be 'vibe-private', got: %v", s["detour"])
				}
			}
		}
		if !found {
			t.Error("missing dns-remote server")
		}
	})

	t.Run("has_local_dns", func(t *testing.T) {
		found := false
		for _, s := range servers {
			if s["tag"] == "dns-local" {
				found = true
			}
		}
		if !found {
			t.Error("missing dns-local server")
		}
	})
}

func TestBuildDNSRules(t *testing.T) {
	cfg := DefaultFakeIPConfig()
	rules := cfg.BuildDNSRules()

	if len(rules) < 2 {
		t.Fatalf("expected at least 2 DNS rules, got %d", len(rules))
	}

	t.Run("has_any_outbound_rule", func(t *testing.T) {
		firstRule := rules[0]
		if firstRule["outbound"] != "any" {
			t.Error("first rule should match outbound 'any'")
		}
	})

	t.Run("has_fakeip_query_type_rule", func(t *testing.T) {
		found := false
		for _, r := range rules {
			if r["server"] == "dns-fakeip" {
				found = true
				queryTypes, ok := r["query_type"].([]string)
				if !ok {
					t.Error("query_type should be a string slice")
				} else if len(queryTypes) != 2 || queryTypes[0] != "A" {
					t.Errorf("query_type should be [A, AAAA], got: %v", queryTypes)
				}
			}
		}
		if !found {
			t.Error("missing fakeip query type rule")
		}
	})
}

func TestBuildFakeIPSection(t *testing.T) {
	cfg := DefaultFakeIPConfig()
	section := cfg.BuildFakeIPSection()

	if section == nil {
		t.Fatal("fakeip section should not be nil when enabled")
	}

	if section["enabled"] != true {
		t.Error("fakeip should be enabled")
	}
	if section["inet4_range"] != "198.18.0.0/15" {
		t.Errorf("inet4_range: got %v, want 198.18.0.0/15", section["inet4_range"])
	}
}

func TestBuildFakeIPSection_Disabled(t *testing.T) {
	cfg := DefaultFakeIPConfig()
	cfg.Enabled = false
	section := cfg.BuildFakeIPSection()

	if section != nil {
		t.Error("fakeip section should be nil when disabled")
	}
}

func TestBuildDNSHijackRule(t *testing.T) {
	rule := BuildDNSHijackRule()

	if rule["protocol"] != "dns" {
		t.Errorf("hijack rule protocol: got %v, want dns", rule["protocol"])
	}
	if rule["outbound"] != "dns-out" {
		t.Errorf("hijack rule outbound: got %v, want dns-out", rule["outbound"])
	}
}
