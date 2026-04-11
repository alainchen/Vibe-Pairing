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
// per-subscription enhancement files. Creates backups before modifying.
func InjectVPConfig(info *ClashVergeInfo, cfg *UserConfig) error {
	if !info.Installed {
		return fmt.Errorf("Clash Verge is not installed")
	}

	if cfg.PrivateNode.Server == "" {
		return fmt.Errorf("private node server address is required")
	}

	// Generate enhancement content
	proxiesContent := generateProxiesEnhancement(cfg)
	groupsContent := generateGroupsEnhancement(cfg)
	rulesContent := generateRulesEnhancement(cfg)

	// Backup and write each file
	files := map[string]string{
		info.ProxiesFile: proxiesContent,
		info.GroupsFile:  groupsContent,
		info.RulesFile:   rulesContent,
	}

	for path, content := range files {
		if path == "" {
			continue
		}
		// Backup
		if err := backupFile(path); err != nil {
			return fmt.Errorf("backup %s: %w", filepath.Base(path), err)
		}
		// Write
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			return fmt.Errorf("write %s: %w", filepath.Base(path), err)
		}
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

// generateProxiesEnhancement creates the per-subscription proxies YAML.
func generateProxiesEnhancement(cfg *UserConfig) string {
	node := cfg.PrivateNode
	var sb strings.Builder
	sb.WriteString(vpMarker + "\n")
	sb.WriteString("# Vibe-Pairing Hysteria2 private node\n\n")
	sb.WriteString("prepend:\n")
	sb.WriteString("  - name: vibe-private-node\n")
	sb.WriteString("    type: hysteria2\n")
	sb.WriteString(fmt.Sprintf("    server: %s\n", node.Server))
	sb.WriteString(fmt.Sprintf("    port: %d\n", node.Port))
	sb.WriteString(fmt.Sprintf("    password: %s\n", node.Password))
	if node.SNI != "" {
		sb.WriteString(fmt.Sprintf("    sni: %s\n", node.SNI))
	}
	sb.WriteString(fmt.Sprintf("    skip-cert-verify: %t\n", node.Insecure))
	if node.PortHopping != "" {
		sb.WriteString(fmt.Sprintf("    ports: %s\n", node.PortHopping))
	}
	if cfg.TUN.DialerProxy != "" {
		sb.WriteString(fmt.Sprintf("    dialer-proxy: \"%s\"\n", cfg.TUN.DialerProxy))
	}
	sb.WriteString("\nappend: []\n\ndelete: []\n")
	return sb.String()
}

// generateGroupsEnhancement creates the per-subscription groups YAML.
func generateGroupsEnhancement(cfg *UserConfig) string {
	var sb strings.Builder
	sb.WriteString(vpMarker + "\n")
	sb.WriteString("# Vibe-Pairing proxy group (fallback: Hy2 → existing proxy)\n\n")
	sb.WriteString("prepend:\n")
	sb.WriteString("  - name: vibe-pairing\n")
	sb.WriteString("    type: select\n")
	sb.WriteString("    proxies:\n")
	sb.WriteString("      - vibe-private-node\n")
	if cfg.TUN.DialerProxy != "" {
		sb.WriteString(fmt.Sprintf("      - \"%s\"\n", cfg.TUN.DialerProxy))
	}
	sb.WriteString("      - DIRECT\n")
	sb.WriteString("\nappend: []\n\ndelete: []\n")
	return sb.String()
}

// generateRulesEnhancement creates the per-subscription rules YAML.
func generateRulesEnhancement(cfg *UserConfig) string {
	var sb strings.Builder
	sb.WriteString(vpMarker + "\n")
	sb.WriteString("# Vibe-Pairing routing rules (AI domains → vibe-pairing group)\n\n")
	sb.WriteString("prepend:\n")

	// Domain rules from active proxy groups
	for _, domain := range cfg.Routing.ActiveProxyDomains() {
		sb.WriteString(fmt.Sprintf("  - DOMAIN-SUFFIX,%s,vibe-pairing\n", domain))
	}

	// Process rules (only useful in TUN mode, but include for completeness)
	for _, proc := range cfg.Routing.ActiveProxyProcesses() {
		sb.WriteString(fmt.Sprintf("  - PROCESS-NAME,%s,vibe-pairing\n", proc))
	}

	sb.WriteString("\nappend: []\n\ndelete: []\n")
	return sb.String()
}

// GenerateStandaloneClashConfig generates a complete, minimal Clash/Mihomo
// config file that can run as a standalone proxy. Designed for company
// environments where the user doesn't have Clash Verge installed.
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

	var sb strings.Builder
	sb.WriteString("# ==============================================\n")
	sb.WriteString("# Vibe-Pairing Standalone Clash/Mihomo Config\n")
	sb.WriteString("# Run: mihomo -f vibe-clash.yaml\n")
	sb.WriteString("# ==============================================\n\n")
	sb.WriteString(fmt.Sprintf("mixed-port: %d\n", port))
	sb.WriteString("mode: rule\n")
	sb.WriteString("log-level: info\n")
	sb.WriteString("allow-lan: false\n")
	sb.WriteString("ipv6: false\n\n")

	// DNS
	sb.WriteString("dns:\n")
	sb.WriteString("  enable: true\n")
	sb.WriteString("  enhanced-mode: fake-ip\n")
	sb.WriteString("  fake-ip-range: 198.18.0.0/15\n")
	sb.WriteString("  nameserver:\n")
	sb.WriteString("    - https://dns.alidns.com/dns-query\n")
	sb.WriteString("    - https://doh.pub/dns-query\n")
	sb.WriteString("  fallback:\n")
	sb.WriteString("    - https://8.8.8.8/dns-query\n")
	sb.WriteString("    - https://1.1.1.1/dns-query\n\n")

	// Proxies
	node := cfg.PrivateNode
	sb.WriteString("proxies:\n")
	sb.WriteString("  - name: vibe-private-node\n")
	sb.WriteString("    type: hysteria2\n")
	sb.WriteString(fmt.Sprintf("    server: %s\n", node.Server))
	sb.WriteString(fmt.Sprintf("    port: %d\n", node.Port))
	sb.WriteString(fmt.Sprintf("    password: %s\n", node.Password))
	if node.SNI != "" {
		sb.WriteString(fmt.Sprintf("    sni: %s\n", node.SNI))
	}
	sb.WriteString(fmt.Sprintf("    skip-cert-verify: %t\n", node.Insecure))
	if node.PortHopping != "" {
		sb.WriteString(fmt.Sprintf("    ports: %s\n", node.PortHopping))
	}
	sb.WriteString("\n")

	// Proxy Groups
	sb.WriteString("proxy-groups:\n")
	sb.WriteString("  - name: vibe-pairing\n")
	sb.WriteString("    type: select\n")
	sb.WriteString("    proxies:\n")
	sb.WriteString("      - vibe-private-node\n")
	sb.WriteString("      - DIRECT\n\n")

	// Rules
	sb.WriteString("rules:\n")
	for _, proc := range cfg.Routing.ActiveProxyProcesses() {
		sb.WriteString(fmt.Sprintf("  - PROCESS-NAME,%s,vibe-pairing\n", proc))
	}
	for _, domain := range cfg.Routing.ActiveProxyDomains() {
		sb.WriteString(fmt.Sprintf("  - DOMAIN-SUFFIX,%s,vibe-pairing\n", domain))
	}
	sb.WriteString("  - MATCH,DIRECT\n")

	return []byte(sb.String()), nil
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
		return filepath.Join(home, ".config", "clash-verge"), nil
	default:
		return "", fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}
}

// backupFile creates a .bak copy of the given file.
func backupFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // Nothing to backup
		}
		return err
	}
	return os.WriteFile(path+".bak", data, 0644)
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
