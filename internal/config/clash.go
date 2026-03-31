package config

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// ClashConfig represents the Clash/Mihomo YAML configuration sections
// that vibe-pairing injects into an existing Clash config.
type ClashConfig struct {
	// Proxy definitions to add
	Proxies []map[string]interface{} `yaml:"proxies"`
	// Proxy group definitions to add
	ProxyGroups []map[string]interface{} `yaml:"proxy-groups"`
	// Rule definitions to prepend
	Rules []string `yaml:"rules"`
	// DNS overrides (optional)
	DNS map[string]interface{} `yaml:"dns,omitempty"`
}

// GenerateClashConfig generates a Clash/Mihomo-compatible YAML config snippet
// that can be merged into an existing Clash configuration.
//
// Architecture:
//   App -> Clash(vibe-pairing group) -> L1(Gateway) -> Hysteria2(Remote L2 Node) -> Internet
//
// For home users with Clash, this adds:
//   - A Hysteria2 proxy entry pointing to the remote server
//   - A proxy-group "vibe-pairing" with the nested chain
//   - Process/domain rules for selective routing
func GenerateClashConfig(cfg *UserConfig) (*ClashConfig, error) {
	if cfg == nil {
		return nil, fmt.Errorf("user config is nil")
	}
	if cfg.PrivateNode.Server == "" {
		return nil, fmt.Errorf("private node server address is required")
	}

	clashCfg := &ClashConfig{
		Proxies:     buildClashProxies(cfg),
		ProxyGroups: buildClashProxyGroups(cfg),
		Rules:       buildClashRules(cfg),
	}

	return clashCfg, nil
}

// GenerateClashYAML generates the Clash config as formatted YAML bytes.
func GenerateClashYAML(cfg *UserConfig) ([]byte, error) {
	clashCfg, err := GenerateClashConfig(cfg)
	if err != nil {
		return nil, err
	}

	data, err := yaml.Marshal(clashCfg)
	if err != nil {
		return nil, fmt.Errorf("marshal clash config: %w", err)
	}

	header := []byte("# ============================================\n" +
		"# vibe-pairing: Clash/Mihomo Config Snippet\n" +
		"# Merge this into your existing Clash config\n" +
		"# ============================================\n\n")

	return append(header, data...), nil
}

// MergeIntoClashConfig reads an existing Clash YAML config, injects
// vibe-pairing proxy/rules, and returns the merged result.
func MergeIntoClashConfig(existingYAML []byte, cfg *UserConfig) ([]byte, error) {
	// Parse existing config
	var existing map[string]interface{}
	if err := yaml.Unmarshal(existingYAML, &existing); err != nil {
		return nil, fmt.Errorf("parse existing clash config: %w", err)
	}

	videCfg, err := GenerateClashConfig(cfg)
	if err != nil {
		return nil, err
	}

	// Merge proxies
	existingProxies, _ := existing["proxies"].([]interface{})
	for _, p := range videCfg.Proxies {
		existingProxies = append(existingProxies, p)
	}
	existing["proxies"] = existingProxies

	// Merge proxy-groups: add vibe-pairing group
	existingGroups, _ := existing["proxy-groups"].([]interface{})
	for _, g := range videCfg.ProxyGroups {
		existingGroups = append(existingGroups, g)
	}
	existing["proxy-groups"] = existingGroups

	// Prepend rules (vibe-pairing rules take priority)
	existingRules, _ := existing["rules"].([]interface{})
	var mergedRules []interface{}
	for _, r := range videCfg.Rules {
		mergedRules = append(mergedRules, r)
	}
	mergedRules = append(mergedRules, existingRules...)
	existing["rules"] = mergedRules

	result, err := yaml.Marshal(existing)
	if err != nil {
		return nil, fmt.Errorf("marshal merged config: %w", err)
	}

	header := []byte("# Merged by vibe-pairing\n\n")
	return append(header, result...), nil
}

// buildClashProxies creates the proxy entries for Clash.
func buildClashProxies(cfg *UserConfig) []map[string]interface{} {
	node := cfg.PrivateNode
	proxies := []map[string]interface{}{}

	// Hysteria2 proxy to remote L2 server
	hy2 := map[string]interface{}{
		"name":             "vibe-private-node",
		"type":             "hysteria2",
		"server":           node.Server,
		"port":             node.Port,
		"password":         node.Password,
		"sni":              node.SNI,
		"skip-cert-verify": node.Insecure,
	}

	if node.PortHopping != "" {
		hy2["ports"] = node.PortHopping
	}

	proxies = append(proxies, hy2)

	return proxies
}

// buildClashProxyGroups creates proxy-groups for selective routing.
func buildClashProxyGroups(cfg *UserConfig) []map[string]interface{} {
	groups := []map[string]interface{}{
		{
			"name":    "vibe-pairing",
			"type":    "select",
			"proxies": []string{"vibe-private-node", "DIRECT"},
		},
	}

	return groups
}

// buildClashRules generates rules for process and domain-based routing.
func buildClashRules(cfg *UserConfig) []string {
	var rules []string

	// Process-based rules (Mihomo/Clash.Meta feature)
	for _, proc := range cfg.Routing.ProxyProcesses {
		rules = append(rules, fmt.Sprintf("PROCESS-NAME,%s,vibe-pairing", proc))
	}

	// Direct process rules
	for _, proc := range cfg.Routing.DirectProcesses {
		rules = append(rules, fmt.Sprintf("PROCESS-NAME,%s,DIRECT", proc))
	}

	// Domain rules
	for _, domain := range cfg.Routing.ProxyDomains {
		rules = append(rules, fmt.Sprintf("DOMAIN-SUFFIX,%s,vibe-pairing", domain))
	}

	for _, domain := range cfg.Routing.DirectDomains {
		rules = append(rules, fmt.Sprintf("DOMAIN-SUFFIX,%s,DIRECT", domain))
	}

	// Block IPv6 if configured
	if cfg.Routing.BlockIPv6 {
		rules = append(rules, "IP-CIDR6,::/0,REJECT,no-resolve")
	}

	return rules
}
