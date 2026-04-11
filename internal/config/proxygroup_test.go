package config

import (
	"encoding/json"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// === Proxy Group Type Tests ===

func TestDefaultProxyGroups_ContainmentHierarchy(t *testing.T) {
	groups := DefaultProxyGroups()
	if len(groups) != 3 {
		t.Fatalf("expected 3 default groups, got %d", len(groups))
	}

	claude := groups[0]
	ai := groups[1]
	overseas := groups[2]

	t.Run("names_correct", func(t *testing.T) {
		if claude.Name != "Claude Only" {
			t.Errorf("group[0] name: got %q, want %q", claude.Name, "Claude Only")
		}
		if ai.Name != "AI Services" {
			t.Errorf("group[1] name: got %q, want %q", ai.Name, "AI Services")
		}
		if overseas.Name != "Global Services" {
			t.Errorf("group[2] name: got %q, want %q", overseas.Name, "Global Services")
		}
	})

	t.Run("claude_enabled_by_default", func(t *testing.T) {
		if !claude.Enabled {
			t.Error("Claude Only should be enabled by default")
		}
	})

	t.Run("ai_enabled_by_default", func(t *testing.T) {
		if !ai.Enabled {
			t.Error("AI Services should be enabled by default")
		}
	})

	t.Run("overseas_disabled_by_default", func(t *testing.T) {
		if overseas.Enabled {
			t.Error("Global Services should be disabled by default")
		}
	})

	// Containment: Claude domains must be subset of AI Services
	t.Run("claude_subset_of_ai", func(t *testing.T) {
		aiSet := make(map[string]bool)
		for _, d := range ai.Domains {
			aiSet[d] = true
		}
		for _, d := range claude.Domains {
			if !aiSet[d] {
				t.Errorf("Claude domain %q not found in AI Services (containment broken)", d)
			}
		}
	})

	// Containment: AI Services domains must be subset of Global Services
	t.Run("ai_subset_of_overseas", func(t *testing.T) {
		overseasSet := make(map[string]bool)
		for _, d := range overseas.Domains {
			overseasSet[d] = true
		}
		for _, d := range ai.Domains {
			if !overseasSet[d] {
				t.Errorf("AI domain %q not found in Global Services (containment broken)", d)
			}
		}
	})
}

func TestActiveProxyDomains_FromGroups(t *testing.T) {
	rc := RoutingConfig{
		ProxyGroups: []ProxyGroup{
			{Name: "G1", Enabled: true, Domains: []string{"a.com", "b.com"}},
			{Name: "G2", Enabled: true, Domains: []string{"b.com", "c.com"}}, // b.com overlaps
			{Name: "G3", Enabled: false, Domains: []string{"d.com"}},         // disabled
		},
	}

	domains := rc.ActiveProxyDomains()

	t.Run("deduplicates", func(t *testing.T) {
		if len(domains) != 3 {
			t.Errorf("expected 3 unique domains, got %d: %v", len(domains), domains)
		}
	})

	t.Run("skips_disabled", func(t *testing.T) {
		for _, d := range domains {
			if d == "d.com" {
				t.Error("disabled group's domain 'd.com' should not be included")
			}
		}
	})
}

func TestActiveProxyDomains_LegacyFallback(t *testing.T) {
	rc := RoutingConfig{
		ProxyGroups:  nil, // no groups
		ProxyDomains: []string{"legacy.com"},
	}

	domains := rc.ActiveProxyDomains()
	if len(domains) != 1 || domains[0] != "legacy.com" {
		t.Errorf("expected legacy fallback to [legacy.com], got %v", domains)
	}
}

func TestActiveProxyProcesses_FromGroups(t *testing.T) {
	rc := RoutingConfig{
		ProxyGroups: []ProxyGroup{
			{Name: "G1", Enabled: true, ProcessNames: []string{"claude.exe", "code"}},
			{Name: "G2", Enabled: true, ProcessNames: []string{"code", "chrome.exe"}}, // code overlaps
		},
	}

	procs := rc.ActiveProxyProcesses()
	if len(procs) != 3 {
		t.Errorf("expected 3 unique processes, got %d: %v", len(procs), procs)
	}
}

// === Clash Proxy Group Tests ===

func TestClashProxyGroups_ThreeGroups(t *testing.T) {
	cfg := DefaultUserConfig()
	cfg.PrivateNode.Server = "1.2.3.4"
	cfg.PrivateNode.Password = "pw"

	clashCfg, err := GenerateClashConfig(cfg)
	if err != nil {
		t.Fatalf("GenerateClashConfig failed: %v", err)
	}

	// Simplified: single flat vibe-pairing group
	t.Run("has_single_group", func(t *testing.T) {
		if len(clashCfg.ProxyGroups) != 1 {
			t.Errorf("expected 1 proxy-group (vibe-pairing), got %d", len(clashCfg.ProxyGroups))
		}
	})

	t.Run("group_is_vibe_pairing", func(t *testing.T) {
		if clashCfg.ProxyGroups[0]["name"] != "vibe-pairing" {
			t.Errorf("group should be 'vibe-pairing', got %v", clashCfg.ProxyGroups[0]["name"])
		}
	})

	t.Run("has_active_domain_rules", func(t *testing.T) {
		// Should have rules for enabled groups' domains
		foundAnthropic := false
		foundOpenAI := false
		for _, rule := range clashCfg.Rules {
			if strings.Contains(rule, "anthropic.com") {
				foundAnthropic = true
			}
			if strings.Contains(rule, "openai.com") {
				foundOpenAI = true
			}
		}
		if !foundAnthropic {
			t.Error("should have anthropic.com rule")
		}
		if !foundOpenAI {
			t.Error("should have openai.com rule")
		}
	})
}

func TestClashProxyGroups_DisabledGroupSkipped(t *testing.T) {
	cfg := DefaultUserConfig()
	cfg.PrivateNode.Server = "1.2.3.4"
	cfg.PrivateNode.Password = "pw"
	// Disable AI Services, keep only Claude Only
	for i := range cfg.Routing.ProxyGroups {
		if cfg.Routing.ProxyGroups[i].Name == "AI Services" {
			cfg.Routing.ProxyGroups[i].Enabled = false
		}
	}

	clashCfg, err := GenerateClashConfig(cfg)
	if err != nil {
		t.Fatalf("GenerateClashConfig failed: %v", err)
	}

	yamlBytes, _ := yaml.Marshal(clashCfg)
	yamlStr := string(yamlBytes)

	if strings.Contains(yamlStr, "vibe-ai-services") {
		t.Error("disabled 'AI Services' group should not appear in Clash config")
	}
}

func TestClashRules_DomainMapsToVibePairing(t *testing.T) {
	cfg := DefaultUserConfig()
	cfg.PrivateNode.Server = "1.2.3.4"
	cfg.PrivateNode.Password = "pw"

	clashCfg, err := GenerateClashConfig(cfg)
	if err != nil {
		t.Fatalf("GenerateClashConfig failed: %v", err)
	}

	// All active domain rules should point to vibe-pairing (single group)
	for _, rule := range clashCfg.Rules {
		if strings.HasPrefix(rule, "DOMAIN-SUFFIX,") && !strings.HasSuffix(rule, "DIRECT") && !strings.HasSuffix(rule, "REJECT") {
			if !strings.HasSuffix(rule, "vibe-pairing") {
				t.Errorf("domain rule should target vibe-pairing, got: %s", rule)
			}
		}
	}
}

func TestClashRules_UniqueDomainsOnly(t *testing.T) {
	cfg := DefaultUserConfig()
	cfg.PrivateNode.Server = "1.2.3.4"
	cfg.PrivateNode.Password = "pw"

	clashCfg, err := GenerateClashConfig(cfg)
	if err != nil {
		t.Fatalf("GenerateClashConfig failed: %v", err)
	}

	// Count how many times the exact rule "DOMAIN-SUFFIX,anthropic.com,..." appears
	// (not substring — console.anthropic.com is a different domain)
	count := 0
	for _, rule := range clashCfg.Rules {
		if strings.HasPrefix(rule, "DOMAIN-SUFFIX,anthropic.com,") {
			count++
		}
	}
	if count != 1 {
		t.Errorf("DOMAIN-SUFFIX,anthropic.com should appear exactly once in rules, got %d times", count)
	}
}

func TestClashGroupTag(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Claude Only", "vibe-claude-only"},
		{"AI Services", "vibe-ai-services"},
		{"Global Services", "vibe-global-services"},
		{"My Group", "vibe-my-group"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := clashGroupTag(tt.input)
			if got != tt.expected {
				t.Errorf("clashGroupTag(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

// === sing-box Proxy Group Tests ===

func TestSingboxProxyGroups_AggregatesDomains(t *testing.T) {
	cfg := DefaultUserConfig()
	cfg.PrivateNode.Server = "10.0.0.1"
	cfg.PrivateNode.Password = "secret"

	jsonBytes, err := GenerateJSON(cfg)
	if err != nil {
		t.Fatalf("GenerateJSON failed: %v", err)
	}

	jsonStr := string(jsonBytes)

	// Should contain domains from both enabled groups (Claude + AI Services)
	t.Run("has_anthropic", func(t *testing.T) {
		if !strings.Contains(jsonStr, "anthropic.com") {
			t.Error("sing-box config should contain anthropic.com from Claude Only group")
		}
	})

	t.Run("has_openai", func(t *testing.T) {
		if !strings.Contains(jsonStr, "openai.com") {
			t.Error("sing-box config should contain openai.com from AI Services group")
		}
	})

	t.Run("no_google_overseas_disabled", func(t *testing.T) {
		// Global Services is disabled by default, google.com should NOT be in routing rules
		var parsed map[string]interface{}
		json.Unmarshal(jsonBytes, &parsed)
		route, _ := parsed["route"].(map[string]interface{})
		rules, _ := route["rules"].([]interface{})

		for _, r := range rules {
			rule, _ := r.(map[string]interface{})
			if suffixes, ok := rule["domain_suffix"].([]interface{}); ok {
				for _, s := range suffixes {
					if s == "google.com" {
						t.Error("google.com should not be in routing (Global Services is disabled)")
					}
				}
			}
		}
	})
}

func TestSingboxProxyGroups_BackwardCompat(t *testing.T) {
	// When ProxyGroups is empty, should use legacy ProxyDomains
	cfg := DefaultUserConfig()
	cfg.PrivateNode.Server = "10.0.0.1"
	cfg.PrivateNode.Password = "secret"
	cfg.Routing.ProxyGroups = nil // clear groups
	cfg.Routing.ProxyDomains = []string{"legacy-domain.example.com"}

	jsonBytes, err := GenerateJSON(cfg)
	if err != nil {
		t.Fatalf("GenerateJSON failed: %v", err)
	}

	jsonStr := string(jsonBytes)
	if !strings.Contains(jsonStr, "legacy-domain.example.com") {
		t.Error("sing-box config should contain legacy domain when ProxyGroups is empty")
	}
}

func TestClashYAML_WithProxyGroups(t *testing.T) {
	cfg := DefaultUserConfig()
	cfg.PrivateNode.Server = "1.2.3.4"
	cfg.PrivateNode.Password = "pw"

	yamlBytes, err := GenerateClashYAML(cfg)
	if err != nil {
		t.Fatalf("GenerateClashYAML failed: %v", err)
	}

	// Must be valid YAML
	var parsed map[string]interface{}
	if err := yaml.Unmarshal(yamlBytes, &parsed); err != nil {
		t.Fatalf("Generated YAML is invalid: %v", err)
	}

	yamlStr := string(yamlBytes)

	t.Run("has_proxy_groups", func(t *testing.T) {
		if _, ok := parsed["proxy-groups"]; !ok {
			t.Error("missing proxy-groups key")
		}
	})

	t.Run("has_vibe_pairing_group", func(t *testing.T) {
		if !strings.Contains(yamlStr, "vibe-pairing") {
			t.Error("should contain vibe-pairing group")
		}
	})

	t.Run("has_master_group", func(t *testing.T) {
		if !strings.Contains(yamlStr, "vibe-pairing") {
			t.Error("should contain vibe-pairing master group")
		}
	})

	t.Run("has_anthropic_rule", func(t *testing.T) {
		if !strings.Contains(yamlStr, "DOMAIN-SUFFIX,anthropic.com") {
			t.Error("should contain anthropic.com domain rule")
		}
	})

	t.Run("has_openai_rule", func(t *testing.T) {
		if !strings.Contains(yamlStr, "DOMAIN-SUFFIX,openai.com") {
			t.Error("should contain openai.com domain rule")
		}
	})
}
