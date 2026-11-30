package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestGenerateProxiesEnhancement(t *testing.T) {
	cfg := &UserConfig{
		PrivateNode: VideLink{
			Server:   "1.2.3.4",
			Port:     443,
			Password: "test-password",
			Protocol: "hysteria2",
			SNI:      "www.example.com",
			Insecure: true,
		},
		TUN: TUNConfig{
			DialerProxy: "Proxy Group",
		},
	}

	content := generateProxiesEnhancement(cfg)

	// Check VP marker
	if !strings.Contains(content, vpMarker) {
		t.Error("missing VP marker")
	}
	// Check proxy fields
	if !strings.Contains(content, "name: vibe-private-node") {
		t.Error("missing proxy name")
	}
	if !strings.Contains(content, "server: 1.2.3.4") {
		t.Error("missing server")
	}
	if !strings.Contains(content, "password: test-password") {
		t.Error("missing password")
	}
	if !strings.Contains(content, `dialer-proxy: "Proxy Group"`) {
		t.Error("missing dialer-proxy")
	}
	if !strings.Contains(content, "sni: www.example.com") {
		t.Error("missing SNI")
	}
	if !strings.Contains(content, "prepend:") {
		t.Error("missing prepend key")
	}
}

func TestGenerateProxiesEnhancementNoDialer(t *testing.T) {
	cfg := &UserConfig{
		PrivateNode: VideLink{
			Server:   "5.6.7.8",
			Port:     8443,
			Password: "pwd",
			Protocol: "hysteria2",
		},
	}

	content := generateProxiesEnhancement(cfg)

	if strings.Contains(content, "dialer-proxy") {
		t.Error("dialer-proxy should not be present when not configured")
	}
}

func TestGenerateGroupsEnhancement(t *testing.T) {
	cfg := &UserConfig{
		TUN: TUNConfig{
			DialerProxy: "International",
		},
	}

	content := generateGroupsEnhancement(cfg)

	if !strings.Contains(content, "name: vibe-pairing") {
		t.Error("missing group name")
	}
	if !strings.Contains(content, "type: select") {
		t.Error("missing group type")
	}
	if !strings.Contains(content, "vibe-private-node") {
		t.Error("missing proxy in group")
	}
	if !strings.Contains(content, `"International"`) {
		t.Error("missing dialer proxy in group proxies")
	}
}

func TestGenerateRulesEnhancement(t *testing.T) {
	cfg := &UserConfig{
		Routing: RoutingConfig{
			ProxyGroups: []ProxyGroup{
				{
					Name:    "Test",
					Enabled: true,
					Domains: []string{"anthropic.com", "claude.ai"},
					ProcessNames: []string{"claude.exe"},
				},
			},
		},
	}

	content := generateRulesEnhancement(cfg)

	if !strings.Contains(content, "DOMAIN-SUFFIX,anthropic.com,vibe-pairing") {
		t.Error("missing anthropic rule")
	}
	if !strings.Contains(content, "DOMAIN-SUFFIX,claude.ai,vibe-pairing") {
		t.Error("missing claude.ai rule")
	}
	if !strings.Contains(content, "PROCESS-NAME,claude.exe,vibe-pairing") {
		t.Error("missing process rule")
	}
}

func TestGenerateStandaloneClashConfig(t *testing.T) {
	cfg := &UserConfig{
		PrivateNode: VideLink{
			Server:   "10.0.0.1",
			Port:     443,
			Password: "test-pwd",
			Protocol: "hysteria2",
			SNI:      "www.example.com",
			Insecure: true,
		},
		Routing: RoutingConfig{
			ProxyGroups: []ProxyGroup{
				{
					Name:    "Claude",
					Enabled: true,
					Domains: []string{"anthropic.com", "claude.ai"},
				},
			},
		},
		TUN: TUNConfig{
			ListenPort: 7891,
		},
	}

	data, err := GenerateStandaloneClashConfig(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content := string(data)

	// Check structure
	if !strings.Contains(content, "mixed-port: 7891") {
		t.Error("missing mixed-port")
	}
	if !strings.Contains(content, "mode: rule") {
		t.Error("missing mode")
	}
	if !strings.Contains(content, "name: vibe-private-node") {
		t.Error("missing proxy name")
	}
	if !strings.Contains(content, "name: vibe-pairing") {
		t.Error("missing proxy group")
	}
	if !strings.Contains(content, "DOMAIN-SUFFIX,anthropic.com,vibe-pairing") {
		t.Error("missing domain rule")
	}
	if !strings.Contains(content, "MATCH,DIRECT") {
		t.Error("missing catch-all DIRECT rule")
	}
}

func TestGenerateStandaloneClashConfigNil(t *testing.T) {
	_, err := GenerateStandaloneClashConfig(nil)
	if err == nil {
		t.Error("expected error for nil config")
	}
}

func TestGenerateStandaloneClashConfigNoServer(t *testing.T) {
	_, err := GenerateStandaloneClashConfig(&UserConfig{})
	if err == nil {
		t.Error("expected error for empty server")
	}
}

func TestClashVergeProfilesParsing(t *testing.T) {
	// Create temp profiles.yaml
	tmpDir := t.TempDir()
	profilesDir := filepath.Join(tmpDir, "profiles")
	os.MkdirAll(profilesDir, 0755)

	content := `current: abc123
items:
- uid: abc123
  type: remote
  name: TestSub
  file: abc123.yaml
  option:
    proxies: px001
    groups: gp001
    rules: ru001
`
	os.WriteFile(filepath.Join(tmpDir, "profiles.yaml"), []byte(content), 0644)

	// Create empty enhancement files
	os.WriteFile(filepath.Join(profilesDir, "px001.yaml"), []byte("prepend: []"), 0644)
	os.WriteFile(filepath.Join(profilesDir, "gp001.yaml"), []byte("prepend: []"), 0644)
	os.WriteFile(filepath.Join(profilesDir, "ru001.yaml"), []byte("prepend: []"), 0644)

	// Manually test parsing since DetectClashVerge uses OS paths
	data, _ := os.ReadFile(filepath.Join(tmpDir, "profiles.yaml"))
	var profiles ClashVergeProfiles
	if err := yaml.Unmarshal(data, &profiles); err != nil {
		t.Fatalf("parse error: %v", err)
	}

	if profiles.Current != "abc123" {
		t.Errorf("expected current abc123, got %s", profiles.Current)
	}
	if len(profiles.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(profiles.Items))
	}
	if profiles.Items[0].Option.Proxies != "px001" {
		t.Error("wrong proxies UID")
	}
	if profiles.Items[0].Option.Groups != "gp001" {
		t.Error("wrong groups UID")
	}
	if profiles.Items[0].Option.Rules != "ru001" {
		t.Error("wrong rules UID")
	}
}

func TestIsVPInjected(t *testing.T) {
	tmpDir := t.TempDir()
	proxiesFile := filepath.Join(tmpDir, "proxies.yaml")
	groupsFile := filepath.Join(tmpDir, "groups.yaml")
	rulesFile := filepath.Join(tmpDir, "rules.yaml")

	// Not injected
	os.WriteFile(proxiesFile, []byte("prepend: []"), 0644)
	os.WriteFile(groupsFile, []byte("prepend: []"), 0644)
	os.WriteFile(rulesFile, []byte("prepend: []"), 0644)

	info := &ClashVergeInfo{
		ProxiesFile: proxiesFile,
		GroupsFile:  groupsFile,
		RulesFile:   rulesFile,
	}
	if isVPInjected(info) {
		t.Error("should not be detected as injected")
	}

	// Inject marker
	os.WriteFile(proxiesFile, []byte(vpMarker+"\nprepend:\n  - test"), 0644)
	if !isVPInjected(info) {
		t.Error("should be detected as injected")
	}
}

func TestInjectAndRemoveVPConfig(t *testing.T) {
	tmpDir := t.TempDir()
	profilesDir := filepath.Join(tmpDir, "profiles")
	os.MkdirAll(profilesDir, 0755)

	proxiesFile := filepath.Join(profilesDir, "px.yaml")
	groupsFile := filepath.Join(profilesDir, "gp.yaml")
	rulesFile := filepath.Join(profilesDir, "ru.yaml")

	original := "# Original content\nprepend: []\nappend: []\ndelete: []\n"
	os.WriteFile(proxiesFile, []byte(original), 0644)
	os.WriteFile(groupsFile, []byte(original), 0644)
	os.WriteFile(rulesFile, []byte(original), 0644)

	info := &ClashVergeInfo{
		Installed:   true,
		ProxiesFile: proxiesFile,
		GroupsFile:  groupsFile,
		RulesFile:   rulesFile,
	}

	cfg := &UserConfig{
		PrivateNode: VideLink{
			Server:   "10.0.0.1",
			Port:     443,
			Password: "test",
			SNI:      "www.example.com",
			Insecure: true,
		},
		Routing: RoutingConfig{
			ProxyGroups: []ProxyGroup{
				{Name: "Test", Enabled: true, Domains: []string{"example.com"}},
			},
		},
	}

	// Inject
	if err := InjectVPConfig(info, cfg); err != nil {
		t.Fatalf("inject error: %v", err)
	}

	// Verify injection
	data, _ := os.ReadFile(proxiesFile)
	if !strings.Contains(string(data), "vibe-private-node") {
		t.Error("proxies not injected")
	}

	data, _ = os.ReadFile(groupsFile)
	if !strings.Contains(string(data), "vibe-pairing") {
		t.Error("groups not injected")
	}

	data, _ = os.ReadFile(rulesFile)
	if !strings.Contains(string(data), "DOMAIN-SUFFIX,example.com,vibe-pairing") {
		t.Error("rules not injected")
	}

	// Verify backups exist
	if _, err := os.Stat(proxiesFile + ".bak"); err != nil {
		t.Error("proxies backup not created")
	}

	// Remove (restore)
	if err := RemoveVPConfig(info); err != nil {
		t.Fatalf("remove error: %v", err)
	}

	// Verify restoration
	data, _ = os.ReadFile(proxiesFile)
	if string(data) != original {
		t.Errorf("proxies not restored, got: %s", string(data))
	}
}

func TestInjectVPConfig_YAMLSpecialCharsAndIdempotentMerge(t *testing.T) {
	tmpDir := t.TempDir()
	proxiesFile := filepath.Join(tmpDir, "px.yaml")
	groupsFile := filepath.Join(tmpDir, "gp.yaml")
	rulesFile := filepath.Join(tmpDir, "ru.yaml")

	origProxies := "prepend:\n  - name: my-custom-node\n    type: ss\n    server: 198.51.100.1\n    port: 8388\nappend: []\ndelete:\n  - dead-node\n"
	origGroups := "prepend:\n  - name: my-custom-group\n    type: select\n    proxies:\n      - DIRECT\nappend: []\ndelete: []\n"
	origRules := "prepend:\n  - DOMAIN-SUFFIX,internal.corp,DIRECT\nappend:\n  - DOMAIN-SUFFIX,extra.example,DIRECT\ndelete: []\n"

	os.WriteFile(proxiesFile, []byte(origProxies), 0644)
	os.WriteFile(groupsFile, []byte(origGroups), 0644)
	os.WriteFile(rulesFile, []byte(origRules), 0644)

	info := &ClashVergeInfo{
		Installed:   true,
		ProxiesFile: proxiesFile,
		GroupsFile:  groupsFile,
		RulesFile:   rulesFile,
	}

	specialPwd := `p@ss:word #1 "quoted" 'single' {braces}`
	cfg := &UserConfig{
		PrivateNode: VideLink{
			Server:   "203.0.113.50",
			Port:     443,
			Password: specialPwd,
			SNI:      "www.microsoft.com",
			Insecure: true,
		},
		TUN: TUNConfig{
			DialerProxy: `Global "Proxy"`,
		},
		Routing: RoutingConfig{
			ProxyGroups: []ProxyGroup{
				{Name: "Claude", Enabled: true, Domains: []string{"anthropic.com"}},
			},
		},
	}

	// First inject
	if err := InjectVPConfig(info, cfg); err != nil {
		t.Fatalf("first inject failed: %v", err)
	}

	// Re-inject with updated password — must NOT overwrite original .bak or duplicate VP entries
	cfg.PrivateNode.Password = `second:pass #2`
	if err := InjectVPConfig(info, cfg); err != nil {
		t.Fatalf("second inject failed: %v", err)
	}

	// Verify proxies YAML parses cleanly, preserves user's custom proxy and delete list, and has only 1 VP node
	pxBytes, err := os.ReadFile(proxiesFile)
	if err != nil {
		t.Fatalf("read proxies: %v", err)
	}
	var pxEnh ClashVergeEnhancement
	if err := yaml.Unmarshal(pxBytes, &pxEnh); err != nil {
		t.Fatalf("proxies YAML invalid: %v\ncontent:\n%s", err, string(pxBytes))
	}
	if len(pxEnh.Prepend) != 2 {
		t.Fatalf("expected 2 prepend proxies (VP + custom), got %d: %#v", len(pxEnh.Prepend), pxEnh.Prepend)
	}
	vpProxy := pxEnh.Prepend[0].(map[string]interface{})
	if vpProxy["password"] != `second:pass #2` {
		t.Errorf("password mismatch: got %q", vpProxy["password"])
	}
	if vpProxy["dialer-proxy"] != `Global "Proxy"` {
		t.Errorf("dialer-proxy mismatch: got %q", vpProxy["dialer-proxy"])
	}
	if mapEntryName(pxEnh.Prepend[1]) != "my-custom-node" {
		t.Errorf("user custom proxy lost: %#v", pxEnh.Prepend[1])
	}
	if len(pxEnh.Delete) != 1 || pxEnh.Delete[0] != "dead-node" {
		t.Errorf("user delete list lost: %#v", pxEnh.Delete)
	}

	// Verify rules YAML preserves user's custom rules and append section
	ruBytes, _ := os.ReadFile(rulesFile)
	var ruEnh ClashVergeEnhancement
	if err := yaml.Unmarshal(ruBytes, &ruEnh); err != nil {
		t.Fatalf("rules YAML invalid: %v", err)
	}
	if len(ruEnh.Prepend) != 2 {
		t.Fatalf("expected 2 prepend rules (VP + custom), got %d: %#v", len(ruEnh.Prepend), ruEnh.Prepend)
	}
	if len(ruEnh.Append) != 1 || ruEnh.Append[0] != "DOMAIN-SUFFIX,extra.example,DIRECT" {
		t.Errorf("user append rules lost: %#v", ruEnh.Append)
	}

	// Verify RemoveVPConfig restores the ORIGINAL pre-first-inject file (not the first-inject VP file)
	if err := RemoveVPConfig(info); err != nil {
		t.Fatalf("remove failed: %v", err)
	}
	restoredPx, _ := os.ReadFile(proxiesFile)
	if string(restoredPx) != origProxies {
		t.Errorf("original backup was corrupted on re-inject!\nwant:\n%s\ngot:\n%s", origProxies, string(restoredPx))
	}
}

func TestGenerateStandaloneClashConfig_SpecialPasswordValidYAML(t *testing.T) {
	specialPwd := `abc:def #comment "quote" {x: 1}`
	cfg := &UserConfig{
		PrivateNode: VideLink{
			Server:   "203.0.113.50",
			Port:     443,
			Password: specialPwd,
			Protocol: "hysteria2",
			SNI:      "www.microsoft.com",
			Insecure: true,
		},
		Routing: RoutingConfig{
			ProxyGroups: []ProxyGroup{
				{Name: "Claude", Enabled: true, Domains: []string{"anthropic.com"}},
			},
		},
	}

	data, err := GenerateStandaloneClashConfig(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var parsed map[string]interface{}
	if err := yaml.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("standalone YAML invalid: %v\n%s", err, string(data))
	}
	proxies := parsed["proxies"].([]interface{})
	first := proxies[0].(map[string]interface{})
	if first["password"] != specialPwd {
		t.Errorf("password round-trip failed: want %q, got %q", specialPwd, first["password"])
	}
}
