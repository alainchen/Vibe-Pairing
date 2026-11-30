package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"gopkg.in/yaml.v3"
)

// ClashVergeProfile represents a single profile entry in Clash Verge's profiles.yaml.
type ClashVergeProfile struct {
	UID     string                 `yaml:"uid"`
	Type    string                 `yaml:"type"`
	Name    *string                `yaml:"name"`
	File    string                 `yaml:"file"`
	Updated int64                  `yaml:"updated"`
	URL     string                 `yaml:"url,omitempty"`
	Option  *ClashVergeOption      `yaml:"option,omitempty"`
	Extra   map[string]interface{} `yaml:"extra,omitempty"`
}

// ClashVergeOption holds per-subscription enhancement UIDs.
type ClashVergeOption struct {
	Merge  string `yaml:"merge,omitempty"`
	Script string `yaml:"script,omitempty"`
	Rules  string `yaml:"rules,omitempty"`
	Proxies string `yaml:"proxies,omitempty"`
	Groups string `yaml:"groups,omitempty"`
}

// ClashVergeProfiles is the top-level profiles.yaml structure.
type ClashVergeProfiles struct {
	Current string              `yaml:"current"`
	Items   []ClashVergeProfile `yaml:"items"`
}

// ClashVergeEnhancement represents the per-subscription enhancement file format.
type ClashVergeEnhancement struct {
	Prepend []interface{} `yaml:"prepend"`
	Append  []interface{} `yaml:"append"`
	Delete  []interface{} `yaml:"delete"`
}

// ClashVergeInfo holds detected Clash Verge installation details.
type ClashVergeInfo struct {
	// Whether Clash Verge is installed
	Installed bool
	// Base directory for Clash Verge data
	DataDir string
	// Profiles directory
	ProfilesDir string
	// Active subscription UID
	ActiveUID string
	// Active subscription name
	ActiveName string
	// Enhancement file paths (proxies, groups, rules)
	ProxiesFile string
	GroupsFile  string
	RulesFile   string
	// Whether VP is already injected
	VPInjected bool
}

// vpMarker is the comment marker used to identify VP-injected content.
const vpMarker = "# Managed by Vibe-Pairing — do not edit manually"

// DetectClashVerge finds the Clash Verge Rev installation and returns
// the active subscription's enhancement file paths.
func DetectClashVerge() (*ClashVergeInfo, error) {
	info := &ClashVergeInfo{}

	// Find Clash Verge data directory
	dataDir, err := clashVergeDataDir()
	if err != nil {
		return info, err
	}

	profilesYAML := filepath.Join(dataDir, "profiles.yaml")
	if _, err := os.Stat(profilesYAML); os.IsNotExist(err) {
		return info, fmt.Errorf("Clash Verge profiles.yaml not found at %s", profilesYAML)
	}

	info.Installed = true
	info.DataDir = dataDir
	info.ProfilesDir = filepath.Join(dataDir, "profiles")

	// Parse profiles.yaml
	data, err := os.ReadFile(profilesYAML)
	if err != nil {
		return info, fmt.Errorf("read profiles.yaml: %w", err)
	}

	var profiles ClashVergeProfiles
	if err := yaml.Unmarshal(data, &profiles); err != nil {
		return info, fmt.Errorf("parse profiles.yaml: %w", err)
	}

	// Find active subscription
	var activeProfile *ClashVergeProfile
	for i, item := range profiles.Items {
		if item.UID == profiles.Current {
			activeProfile = &profiles.Items[i]
			break
		}
	}
	if activeProfile == nil {
		return info, fmt.Errorf("no active subscription found (current: %s)", profiles.Current)
	}

	info.ActiveUID = activeProfile.UID
	if activeProfile.Name != nil {
		info.ActiveName = *activeProfile.Name
	}

	// Locate enhancement files
	if activeProfile.Option == nil {
		return info, fmt.Errorf("active subscription has no enhancement options configured")
	}

	opt := activeProfile.Option
	if opt.Proxies != "" {
		info.ProxiesFile = filepath.Join(info.ProfilesDir, opt.Proxies+".yaml")
	}
	if opt.Groups != "" {
		info.GroupsFile = filepath.Join(info.ProfilesDir, opt.Groups+".yaml")
	}
	if opt.Rules != "" {
		info.RulesFile = filepath.Join(info.ProfilesDir, opt.Rules+".yaml")
	}

	// Check if VP is already injected
	info.VPInjected = isVPInjected(info)

	return info, nil
}

// InjectVPConfig injects Vibe-Pairing proxy/group/rules into Clash Verge's
// per-subscription enhancement files. It preserves existing user entries
// (idempotent merge), protects original .bak backups on re-inject, and rolls
// back partial writes on error.
func InjectVPConfig(info *ClashVergeInfo, cfg *UserConfig) error {
	if !info.Installed {
		return fmt.Errorf("Clash Verge is not installed")
	}

	if cfg == nil {
		return fmt.Errorf("user config is nil")
	}

	if cfg.PrivateNode.Server == "" {
		return fmt.Errorf("private node server address is required")
	}

	type injectionTarget struct {
		path    string
		content func(existing []byte) (string, error)
	}

	// Deterministic write order: proxies -> groups -> rules
	targets := []injectionTarget{
		{
			path: info.ProxiesFile,
			content: func(existing []byte) (string, error) {
				return mergeProxiesEnhancement(existing, cfg)
			},
		},
		{
			path: info.GroupsFile,
			content: func(existing []byte) (string, error) {
				return mergeGroupsEnhancement(existing, cfg)
			},
		},
		{
			path: info.RulesFile,
			content: func(existing []byte) (string, error) {
				return mergeRulesEnhancement(existing, cfg)
			},
		},
	}

	type rollbackEntry struct {
		path          string
		existed       bool
		originalBytes []byte
		createdBackup bool
	}

	var applied []rollbackEntry
	rollback := func() {
		for i := len(applied) - 1; i >= 0; i-- {
			entry := applied[i]
			if entry.existed {
				_ = os.WriteFile(entry.path, entry.originalBytes, 0600)
			} else {
				_ = os.Remove(entry.path)
			}
			if entry.createdBackup {
				_ = os.Remove(entry.path + ".bak")
			}
		}
	}

	for _, target := range targets {
		if target.path == "" {
			continue
		}

		existingData, readErr := os.ReadFile(target.path)
		existed := readErr == nil
		if readErr != nil && !os.IsNotExist(readErr) {
			rollback()
			return fmt.Errorf("read %s: %w", filepath.Base(target.path), readErr)
		}

		content, err := target.content(existingData)
		if err != nil {
			rollback()
			return fmt.Errorf("generate %s: %w", filepath.Base(target.path), err)
		}

		createdBak, err := backupFileOnce(target.path)
		if err != nil {
			rollback()
			return fmt.Errorf("backup %s: %w", filepath.Base(target.path), err)
		}

		if err := os.WriteFile(target.path, []byte(content), 0600); err != nil {
			if createdBak {
				_ = os.Remove(target.path + ".bak")
			}
			rollback()
			return fmt.Errorf("write %s: %w", filepath.Base(target.path), err)
		}

		applied = append(applied, rollbackEntry{
			path:          target.path,
			existed:       existed,
			originalBytes: existingData,
			createdBackup: createdBak,
		})
	}

	return nil
}

// RemoveVPConfig restores Clash Verge enhancement files from backups.
func RemoveVPConfig(info *ClashVergeInfo) error {
	if !info.Installed {
		return fmt.Errorf("Clash Verge is not installed")
	}

	files := []string{info.ProxiesFile, info.GroupsFile, info.RulesFile}
	for _, path := range files {
		if path == "" {
			continue
		}
		bakPath := path + ".bak"
		if _, err := os.Stat(bakPath); err == nil {
			if err := os.Rename(bakPath, path); err != nil {
				return fmt.Errorf("restore %s: %w", filepath.Base(path), err)
			}
		}
	}

	return nil
}

func parseEnhancementOrEmpty(existing []byte) ClashVergeEnhancement {
	enh := ClashVergeEnhancement{
		Prepend: []interface{}{},
		Append:  []interface{}{},
		Delete:  []interface{}{},
	}
	if len(existing) == 0 {
		return enh
	}
	var parsed ClashVergeEnhancement
	if err := yaml.Unmarshal(existing, &parsed); err != nil {
		return enh
	}
	if parsed.Prepend != nil {
		enh.Prepend = parsed.Prepend
	}
	if parsed.Append != nil {
		enh.Append = parsed.Append
	}
	if parsed.Delete != nil {
		enh.Delete = parsed.Delete
	}
	return enh
}

func marshalEnhancement(header string, enh ClashVergeEnhancement) (string, error) {
	if enh.Prepend == nil {
		enh.Prepend = []interface{}{}
	}
	if enh.Append == nil {
		enh.Append = []interface{}{}
	}
	if enh.Delete == nil {
		enh.Delete = []interface{}{}
	}

	data, err := yaml.Marshal(&enh)
	if err != nil {
		return "", err
	}
	return vpMarker + "\n" + header + "\n\n" + string(data), nil
}

func buildVPProxyNode(cfg *UserConfig) *yaml.Node {
	node := cfg.PrivateNode
	m := &yaml.Node{Kind: yaml.MappingNode}

	addKV := func(k string, v *yaml.Node) {
		m.Content = append(m.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: k},
			v,
		)
	}
	strNode := func(val string) *yaml.Node {
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: val}
	}
	quotedStrNode := func(val string) *yaml.Node {
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: val, Style: yaml.DoubleQuotedStyle}
	}
	intNode := func(val int) *yaml.Node {
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: fmt.Sprintf("%d", val)}
	}
	boolNode := func(val bool) *yaml.Node {
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: fmt.Sprintf("%t", val)}
	}

	addKV("name", strNode("vibe-private-node"))
	addKV("type", strNode("hysteria2"))
	addKV("server", strNode(node.Server))
	addKV("port", intNode(node.Port))
	addKV("password", strNode(node.Password))
	if node.SNI != "" {
		addKV("sni", strNode(node.SNI))
	}
	addKV("skip-cert-verify", boolNode(node.Insecure))
	if node.PortHopping != "" {
		addKV("ports", strNode(node.PortHopping))
	}
	if cfg.TUN.DialerProxy != "" {
		addKV("dialer-proxy", quotedStrNode(cfg.TUN.DialerProxy))
	}
	return m
}

func buildVPGroupNode(cfg *UserConfig) *yaml.Node {
	proxiesSeq := &yaml.Node{Kind: yaml.SequenceNode}
	proxiesSeq.Content = append(proxiesSeq.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "vibe-private-node"},
	)
	if cfg.TUN.DialerProxy != "" {
		proxiesSeq.Content = append(proxiesSeq.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: cfg.TUN.DialerProxy, Style: yaml.DoubleQuotedStyle},
		)
	}
	proxiesSeq.Content = append(proxiesSeq.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "DIRECT"},
	)

	return &yaml.Node{
		Kind: yaml.MappingNode,
		Content: []*yaml.Node{
			{Kind: yaml.ScalarNode, Tag: "!!str", Value: "name"},
			{Kind: yaml.ScalarNode, Tag: "!!str", Value: "vibe-pairing"},
			{Kind: yaml.ScalarNode, Tag: "!!str", Value: "type"},
			{Kind: yaml.ScalarNode, Tag: "!!str", Value: "select"},
			{Kind: yaml.ScalarNode, Tag: "!!str", Value: "proxies"},
			proxiesSeq,
		},
	}
}

func mapEntryName(item interface{}) string {
	switch m := item.(type) {
	case map[string]interface{}:
		if name, ok := m["name"].(string); ok {
			return name
		}
	case map[interface{}]interface{}:
		if name, ok := m["name"].(string); ok {
			return name
		}
	}
	return ""
}

func mergeProxiesEnhancement(existing []byte, cfg *UserConfig) (string, error) {
	enh := parseEnhancementOrEmpty(existing)
	filtered := make([]interface{}, 0, len(enh.Prepend)+1)
	filtered = append(filtered, buildVPProxyNode(cfg))
	for _, item := range enh.Prepend {
		if mapEntryName(item) == "vibe-private-node" {
			continue
		}
		filtered = append(filtered, item)
	}
	enh.Prepend = filtered
	return marshalEnhancement("# Vibe-Pairing Hysteria2 private node", enh)
}

func mergeGroupsEnhancement(existing []byte, cfg *UserConfig) (string, error) {
	enh := parseEnhancementOrEmpty(existing)
	filtered := make([]interface{}, 0, len(enh.Prepend)+1)
	filtered = append(filtered, buildVPGroupNode(cfg))
	for _, item := range enh.Prepend {
		if mapEntryName(item) == "vibe-pairing" {
			continue
		}
		filtered = append(filtered, item)
	}
	enh.Prepend = filtered
	return marshalEnhancement("# Vibe-Pairing proxy group (fallback: Hy2 → existing proxy)", enh)
}

func mergeRulesEnhancement(existing []byte, cfg *UserConfig) (string, error) {
	enh := parseEnhancementOrEmpty(existing)
	var vpRules []interface{}
	for _, domain := range cfg.Routing.ActiveProxyDomains() {
		vpRules = append(vpRules, fmt.Sprintf("DOMAIN-SUFFIX,%s,vibe-pairing", domain))
	}
	for _, proc := range cfg.Routing.ActiveProxyProcesses() {
		vpRules = append(vpRules, fmt.Sprintf("PROCESS-NAME,%s,vibe-pairing", proc))
	}

	filtered := make([]interface{}, 0, len(vpRules)+len(enh.Prepend))
	filtered = append(filtered, vpRules...)
	for _, item := range enh.Prepend {
		if s, ok := item.(string); ok && strings.HasSuffix(s, ",vibe-pairing") {
			continue
		}
		filtered = append(filtered, item)
	}
	enh.Prepend = filtered
	return marshalEnhancement("# Vibe-Pairing routing rules (AI domains → vibe-pairing group)", enh)
}

// generateProxiesEnhancement creates the per-subscription proxies YAML.
func generateProxiesEnhancement(cfg *UserConfig) string {
	out, _ := mergeProxiesEnhancement(nil, cfg)
	return out
}

// generateGroupsEnhancement creates the per-subscription groups YAML.
func generateGroupsEnhancement(cfg *UserConfig) string {
	out, _ := mergeGroupsEnhancement(nil, cfg)
	return out
}

// generateRulesEnhancement creates the per-subscription rules YAML.
func generateRulesEnhancement(cfg *UserConfig) string {
	out, _ := mergeRulesEnhancement(nil, cfg)
	return out
}

// GenerateStandaloneClashConfig generates a complete, minimal Clash/Mihomo
// config file that can run as a standalone proxy. Designed for environments
// where the user doesn't have Clash Verge installed.
//
// The config creates a SOCKS5+HTTP proxy on localhost that routes only
// AI domains through the Hy2 tunnel; all other traffic goes DIRECT.
func GenerateStandaloneClashConfig(cfg *UserConfig) ([]byte, error) {
	if cfg == nil {
		return nil, fmt.Errorf("user config is nil")
	}
	if cfg.PrivateNode.Server == "" {
		return nil, fmt.Errorf("private node server address is required")
	}

	port := cfg.TUN.ListenPort
	if port == 0 {
		port = 7891
	}

	type standaloneDNS struct {
		Enable       bool     `yaml:"enable"`
		EnhancedMode string   `yaml:"enhanced-mode"`
		FakeIPRange  string   `yaml:"fake-ip-range"`
		Nameserver   []string `yaml:"nameserver"`
		Fallback     []string `yaml:"fallback"`
	}
	type standaloneGroup struct {
		Name    string   `yaml:"name"`
		Type    string   `yaml:"type"`
		Proxies []string `yaml:"proxies"`
	}
	type standaloneConfig struct {
		MixedPort   int               `yaml:"mixed-port"`
		Mode        string            `yaml:"mode"`
		LogLevel    string            `yaml:"log-level"`
		AllowLAN    bool              `yaml:"allow-lan"`
		IPv6        bool              `yaml:"ipv6"`
		DNS         standaloneDNS     `yaml:"dns"`
		Proxies     []*yaml.Node      `yaml:"proxies"`
		ProxyGroups []standaloneGroup `yaml:"proxy-groups"`
		Rules       []string          `yaml:"rules"`
	}

	// Build standalone proxy node without dialer-proxy
	standaloneCfgCopy := *cfg
	standaloneCfgCopy.TUN.DialerProxy = ""

	var rules []string
	for _, proc := range cfg.Routing.ActiveProxyProcesses() {
		rules = append(rules, fmt.Sprintf("PROCESS-NAME,%s,vibe-pairing", proc))
	}
	for _, domain := range cfg.Routing.ActiveProxyDomains() {
		rules = append(rules, fmt.Sprintf("DOMAIN-SUFFIX,%s,vibe-pairing", domain))
	}
	rules = append(rules, "MATCH,DIRECT")

	doc := standaloneConfig{
		MixedPort: port,
		Mode:      "rule",
		LogLevel:  "info",
		AllowLAN:  false,
		IPv6:      false,
		DNS: standaloneDNS{
			Enable:       true,
			EnhancedMode: "fake-ip",
			FakeIPRange:  "198.18.0.0/15",
			Nameserver: []string{
				"https://dns.alidns.com/dns-query",
				"https://doh.pub/dns-query",
			},
			Fallback: []string{
				"https://8.8.8.8/dns-query",
				"https://1.1.1.1/dns-query",
			},
		},
		Proxies: []*yaml.Node{buildVPProxyNode(&standaloneCfgCopy)},
		ProxyGroups: []standaloneGroup{
			{
				Name:    "vibe-pairing",
				Type:    "select",
				Proxies: []string{"vibe-private-node", "DIRECT"},
			},
		},
		Rules: rules,
	}

	body, err := yaml.Marshal(&doc)
	if err != nil {
		return nil, fmt.Errorf("marshal standalone clash config: %w", err)
	}

	header := "# ==============================================\n" +
		"# Vibe-Pairing Standalone Clash/Mihomo Config\n" +
		"# Run: mihomo -f vibe-clash.yaml\n" +
		"# ==============================================\n\n"

	return append([]byte(header), body...), nil
}

// clashVergeDataDir returns the Clash Verge Rev data directory.
func clashVergeDataDir() (string, error) {
	switch runtime.GOOS {
	case "windows":
		appData := os.Getenv("APPDATA")
		if appData == "" {
			return "", fmt.Errorf("APPDATA environment variable not set")
		}
		return filepath.Join(appData, "io.github.clash-verge-rev.clash-verge-rev"), nil
	case "darwin":
		home, _ := os.UserHomeDir()
		return filepath.Join(home, "Library", "Application Support", "io.github.clash-verge-rev.clash-verge-rev"), nil
	case "linux":
		home, _ := os.UserHomeDir()
		candidates := []string{
			filepath.Join(home, ".local", "share", "io.github.clash-verge-rev.clash-verge-rev"),
			filepath.Join(home, ".config", "io.github.clash-verge-rev.clash-verge-rev"),
			filepath.Join(home, ".config", "clash-verge"),
		}
		for _, dir := range candidates {
			if _, err := os.Stat(filepath.Join(dir, "profiles.yaml")); err == nil {
				return dir, nil
			}
		}
		return candidates[0], nil
	default:
		return "", fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}
}

// backupFileOnce creates a .bak copy of the given file only if no backup
// exists yet and the file has not already been modified by Vibe-Pairing.
// Returns true if a new backup file was created.
func backupFileOnce(path string) (bool, error) {
	bakPath := path + ".bak"
	if _, err := os.Stat(bakPath); err == nil {
		// Preserve existing backup across re-injections
		return false, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil // Nothing to backup
		}
		return false, err
	}

	if strings.Contains(string(data), vpMarker) {
		// Already managed by VP without a backup; don't overwrite with VP content
		return false, nil
	}

	if err := os.WriteFile(bakPath, data, 0600); err != nil {
		return false, err
	}
	return true, nil
}

// isVPInjected checks if any enhancement file contains the VP marker.
func isVPInjected(info *ClashVergeInfo) bool {
	for _, path := range []string{info.ProxiesFile, info.GroupsFile, info.RulesFile} {
		if path == "" {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		if strings.Contains(string(data), vpMarker) {
			return true
		}
	}
	return false
}
