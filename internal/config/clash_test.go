package config

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestGenerateClashConfig_Valid(t *testing.T) {
	cfg := &UserConfig{
		PrivateNode: VideLink{
			Server:   "203.0.113.50",
			Port:     443,
			Password: "test-pw",
			Protocol: "hysteria2",
			SNI:      "www.microsoft.com",
			Insecure: true,
		},
		Routing: RoutingConfig{
			DefaultAction:   "proxy",
			BlockIPv6:       true,
			ProxyProcesses:  []string{"Telegram.exe"},
			DirectProcesses: []string{"WeChat.exe"},
			ProxyDomains:    []string{"telegram.org"},
			DirectDomains:   []string{"baidu.com"},
		},
	}

	clashCfg, err := GenerateClashConfig(cfg)
	if err != nil {
		t.Fatalf("GenerateClashConfig failed: %v", err)
	}

	t.Run("has_hysteria2_proxy", func(t *testing.T) {
		if len(clashCfg.Proxies) == 0 {
			t.Fatal("should have at least 1 proxy")
		}
		proxy := clashCfg.Proxies[0]
		if proxy["type"] != "hysteria2" {
			t.Errorf("proxy type: got %v, want hysteria2", proxy["type"])
		}
		if proxy["name"] != "vibe-private-node" {
			t.Errorf("proxy name: got %v, want vibe-private-node", proxy["name"])
		}
		if proxy["server"] != "203.0.113.50" {
			t.Errorf("proxy server: got %v", proxy["server"])
		}
	})

	t.Run("has_vide_proxy_group", func(t *testing.T) {
		if len(clashCfg.ProxyGroups) == 0 {
			t.Fatal("should have at least 1 proxy-group")
		}
		group := clashCfg.ProxyGroups[0]
		if group["name"] != "vibe-pairing" {
			t.Errorf("group name: got %v, want vibe-pairing", group["name"])
		}
	})

	t.Run("has_process_rules", func(t *testing.T) {
		foundTelegram := false
		foundWeChat := false
		for _, rule := range clashCfg.Rules {
			if strings.Contains(rule, "Telegram.exe") && strings.Contains(rule, "vibe-pairing") {
				foundTelegram = true
			}
			if strings.Contains(rule, "WeChat.exe") && strings.Contains(rule, "DIRECT") {
				foundWeChat = true
			}
		}
		if !foundTelegram {
			t.Error("missing Telegram.exe process rule")
		}
		if !foundWeChat {
			t.Error("missing WeChat.exe direct rule")
		}
	})

	t.Run("has_domain_rules", func(t *testing.T) {
		found := false
		for _, rule := range clashCfg.Rules {
			if strings.Contains(rule, "telegram.org") && strings.Contains(rule, "vibe-pairing") {
				found = true
			}
		}
		if !found {
			t.Error("missing telegram.org domain rule")
		}
	})

	t.Run("has_ipv6_block", func(t *testing.T) {
		found := false
		for _, rule := range clashCfg.Rules {
			if strings.Contains(rule, "IP-CIDR6") && strings.Contains(rule, "REJECT") {
				found = true
			}
		}
		if !found {
			t.Error("missing IPv6 block rule")
		}
	})
}

func TestGenerateClashYAML_Format(t *testing.T) {
	cfg := &UserConfig{
		PrivateNode: VideLink{
			Server:   "1.2.3.4",
			Port:     443,
			Password: "pw",
			Protocol: "hysteria2",
		},
	}

	yamlBytes, err := GenerateClashYAML(cfg)
	if err != nil {
		t.Fatalf("GenerateClashYAML failed: %v", err)
	}

	yamlStr := string(yamlBytes)

	t.Run("has_header", func(t *testing.T) {
		if !strings.Contains(yamlStr, "vibe-pairing") {
			t.Error("YAML should contain vibe-pairing header")
		}
	})

	t.Run("valid_yaml", func(t *testing.T) {
		// Strip the comment header, parse only the YAML content
		var parsed map[string]interface{}
		if err := yaml.Unmarshal(yamlBytes, &parsed); err != nil {
			t.Errorf("output is not valid YAML: %v", err)
		}
	})
}

func TestMergeIntoClashConfig(t *testing.T) {
	existingYAML := []byte(`
proxies:
  - name: existing-proxy
    type: ss
    server: 5.6.7.8
    port: 8388

proxy-groups:
  - name: Proxy
    type: select
    proxies:
      - existing-proxy
      - DIRECT

rules:
  - DOMAIN-SUFFIX,google.com,Proxy
  - MATCH,DIRECT
`)

	cfg := &UserConfig{
		PrivateNode: VideLink{
			Server:   "1.2.3.4",
			Port:     443,
			Password: "pw",
			Protocol: "hysteria2",
			SNI:      "www.microsoft.com",
			Insecure: true,
		},
		Routing: RoutingConfig{
			ProxyProcesses: []string{"Telegram.exe"},
		},
	}

	merged, err := MergeIntoClashConfig(existingYAML, cfg)
	if err != nil {
		t.Fatalf("MergeIntoClashConfig failed: %v", err)
	}

	mergedStr := string(merged)

	t.Run("retains_existing_proxy", func(t *testing.T) {
		if !strings.Contains(mergedStr, "existing-proxy") {
			t.Error("should retain existing proxy")
		}
	})

	t.Run("adds_vide_proxy", func(t *testing.T) {
		if !strings.Contains(mergedStr, "vibe-private-node") {
			t.Error("should add vibe-private-node proxy")
		}
	})

	t.Run("adds_vide_group", func(t *testing.T) {
		if !strings.Contains(mergedStr, "vibe-pairing") {
			t.Error("should add vibe-pairing proxy-group")
		}
	})

	t.Run("vide_rules_first", func(t *testing.T) {
		// Vide rules should come before existing rules
		telegramIdx := strings.Index(mergedStr, "Telegram.exe")
		googleIdx := strings.Index(mergedStr, "google.com")
		if telegramIdx < 0 || googleIdx < 0 {
			t.Error("should contain both Telegram and google rules")
		} else if telegramIdx > googleIdx {
			t.Error("Vide rules should be prepended before existing rules")
		}
	})
}

func TestGenerateClashConfig_NilConfig(t *testing.T) {
	_, err := GenerateClashConfig(nil)
	if err == nil {
		t.Error("should fail with nil config")
	}
}
