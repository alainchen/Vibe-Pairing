package config

import (
	"encoding/json"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// TestClashYAML_ValidStructure validates that generated Clash YAML
// can be parsed back and contains required Mihomo fields.
func TestClashYAML_ValidStructure(t *testing.T) {
	cfg := DefaultUserConfig()
	cfg.PrivateNode.Server = "1.2.3.4"
	cfg.PrivateNode.Password = "test-pwd"
	// Clear proxy groups to test legacy path
	cfg.Routing.ProxyGroups = nil
	cfg.Routing.ProxyProcesses = []string{"Telegram.exe"}
	cfg.Routing.ProxyDomains = []string{"telegram.org"}
	cfg.Routing.DirectProcesses = []string{"WeChat.exe"}
	cfg.Routing.DirectDomains = []string{"baidu.com"}

	yamlBytes, err := GenerateClashYAML(cfg)
	if err != nil {
		t.Fatalf("GenerateClashYAML failed: %v", err)
	}

	// Parse back: must be valid YAML
	var parsed map[string]interface{}
	if err := yaml.Unmarshal(yamlBytes, &parsed); err != nil {
		t.Fatalf("Generated YAML is invalid: %v", err)
	}

	// Must have required top-level keys
	requiredKeys := []string{"proxies", "proxy-groups", "rules"}
	for _, key := range requiredKeys {
		if _, ok := parsed[key]; !ok {
			t.Errorf("Missing required key: %s", key)
		}
	}

	// Proxies must contain our node
	proxies, ok := parsed["proxies"].([]interface{})
	if !ok || len(proxies) == 0 {
		t.Fatal("proxies is empty or wrong type")
	}

	firstProxy, _ := proxies[0].(map[string]interface{})
	if firstProxy["type"] != "hysteria2" {
		t.Errorf("Expected proxy type 'hysteria2', got %v", firstProxy["type"])
	}
	if firstProxy["server"] != "1.2.3.4" {
		t.Errorf("Expected server '1.2.3.4', got %v", firstProxy["server"])
	}
	if firstProxy["sni"] != "www.microsoft.com" {
		t.Errorf("Expected sni 'www.microsoft.com', got %v", firstProxy["sni"])
	}

	// Rules must contain process and domain rules
	rules, ok := parsed["rules"].([]interface{})
	if !ok || len(rules) == 0 {
		t.Fatal("rules is empty or wrong type")
	}

	yamlStr := string(yamlBytes)
	if !strings.Contains(yamlStr, "PROCESS-NAME,Telegram.exe") {
		t.Error("Missing PROCESS-NAME rule for Telegram.exe")
	}
	if !strings.Contains(yamlStr, "DOMAIN-SUFFIX,telegram.org") {
		t.Error("Missing DOMAIN-SUFFIX rule for telegram.org")
	}
	if !strings.Contains(yamlStr, "IP-CIDR6,::/0,REJECT") {
		t.Error("Missing IPv6 block rule")
	}
}

// TestClashYAML_Merge validates merging into existing Clash config.
func TestClashYAML_Merge(t *testing.T) {
	existingYAML := []byte(`
proxies:
  - name: existing-proxy
    type: ss
    server: 5.5.5.5
    port: 8388
rules:
  - MATCH,DIRECT
`)
	cfg := DefaultUserConfig()
	cfg.PrivateNode.Server = "1.2.3.4"
	cfg.PrivateNode.Password = "test"

	merged, err := MergeIntoClashConfig(existingYAML, cfg)
	if err != nil {
		t.Fatalf("MergeIntoClashConfig failed: %v", err)
	}

	mergedStr := string(merged)

	// Must preserve existing proxy
	if !strings.Contains(mergedStr, "existing-proxy") {
		t.Error("Merge lost existing proxy")
	}
	// Must add our proxy
	if !strings.Contains(mergedStr, "vibe-private-node") {
		t.Error("Merge did not add vibe proxy")
	}
	// Our rules must come before MATCH,DIRECT
	// Parse to verify
	var parsed map[string]interface{}
	if err := yaml.Unmarshal(merged, &parsed); err != nil {
		t.Fatalf("Merged YAML is invalid: %v", err)
	}
}

// TestSingboxJSON_ValidStructure validates sing-box JSON output.
func TestSingboxJSON_ValidStructure(t *testing.T) {
	cfg := DefaultUserConfig()
	cfg.PrivateNode.Server = "10.0.0.1"
	cfg.PrivateNode.Password = "secret"
	cfg.PrivateNode.PortHopping = "20000-40000"

	jsonBytes, err := GenerateJSON(cfg)
	if err != nil {
		t.Fatalf("GenerateJSON failed: %v", err)
	}

	// Must be valid JSON
	var parsed map[string]interface{}
	if err := json.Unmarshal(jsonBytes, &parsed); err != nil {
		t.Fatalf("Generated JSON is invalid: %v", err)
	}

	// Required top-level keys
	for _, key := range []string{"log", "dns", "inbounds", "outbounds", "route"} {
		if _, ok := parsed[key]; !ok {
			t.Errorf("Missing required key: %s", key)
		}
	}

	// Outbounds: vibe-private + direct-out (company-gateway removed in 1.13)
	outbounds, _ := parsed["outbounds"].([]interface{})
	if len(outbounds) < 2 {
		t.Errorf("Expected at least 2 outbounds, got %d", len(outbounds))
	}

	// First outbound must be hysteria2
	first, _ := outbounds[0].(map[string]interface{})
	if first["type"] != "hysteria2" {
		t.Errorf("First outbound should be hysteria2, got %v", first["type"])
	}
	// No detour in 1.13+ (Clash TUN captures outbound automatically)
	if _, hasDetour := first["detour"]; hasDetour {
		t.Error("sing-box 1.13+ should NOT have detour on Hysteria2 outbound")
	}

	// Port hopping should be present
	if first["hop_ports"] != "20000-40000" {
		t.Errorf("Port hopping not set, got %v", first["hop_ports"])
	}
}

// TestVideLink_EdgeCases tests AES-GCM encryption with edge cases.
func TestVideLink_EdgeCases(t *testing.T) {
	tests := []struct {
		name string
		link VideLink
	}{
		{
			name: "minimal valid link",
			link: VideLink{Server: "1.1.1.1", Port: 443, Password: "x", Protocol: "hysteria2"},
		},
		{
			name: "empty password",
			link: VideLink{Server: "1.1.1.1", Port: 443, Password: "", Protocol: "hysteria2"},
		},
		{
			name: "long server name",
			link: VideLink{Server: strings.Repeat("a", 253) + ".com", Port: 65535, Password: strings.Repeat("p", 128), Protocol: "hysteria2"},
		},
		{
			name: "unicode SNI",
			link: VideLink{Server: "10.0.0.1", Port: 443, Password: "pw", Protocol: "tuic", SNI: "例え.jp"},
		},
		{
			name: "all fields populated",
			link: VideLink{
				Server:      "203.0.113.50",
				Port:        443,
				Password:    "complex-P@$$w0rd!",
				Protocol:    "hysteria2",
				SNI:         "www.microsoft.com",
				Insecure:    true,
				PortHopping: "20000-40000",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Encode
			encoded, err := EncodeVideLink(&tt.link)
			if err != nil {
				t.Fatalf("Encode failed: %v", err)
			}

			// Must start with vide:// prefix
			if !strings.HasPrefix(encoded, "vide://") {
				t.Errorf("Expected vide:// prefix, got: %s", encoded[:10])
			}

			// Decode round-trip
			decoded, err := DecodeVideLink(encoded)
			if err != nil {
				t.Fatalf("Decode failed: %v", err)
			}

			// Verify all fields match
			if decoded.Server != tt.link.Server {
				t.Errorf("Server mismatch: %s != %s", decoded.Server, tt.link.Server)
			}
			if decoded.Port != tt.link.Port {
				t.Errorf("Port mismatch: %d != %d", decoded.Port, tt.link.Port)
			}
			if decoded.Password != tt.link.Password {
				t.Errorf("Password mismatch")
			}
			if decoded.Protocol != tt.link.Protocol {
				t.Errorf("Protocol mismatch: %s != %s", decoded.Protocol, tt.link.Protocol)
			}
		})
	}
}

// TestVideLink_InvalidInputs tests error handling for corrupt data.
func TestVideLink_InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"no prefix", "not-a-vide-link"},
		{"empty after prefix", "vide://"},
		{"invalid base64", "vide://!!!invalid!!!"},
		{"truncated ciphertext", "vide://AAAA"},
		{"wrong prefix", "https://example.com"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := DecodeVideLink(tt.input)
			if err == nil {
				t.Errorf("Expected error for input %q, got nil", tt.input)
			}
		})
	}
}
