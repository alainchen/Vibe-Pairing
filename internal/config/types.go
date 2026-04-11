package config

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
)

// VideLink represents a shareable node configuration.
// It encapsulates all necessary information to connect to a private proxy server.
type VideLink struct {
	// Server IP or hostname
	Server string `json:"server" yaml:"server"`
	// Server port
	Port int `json:"port" yaml:"port"`
	// Authentication password
	Password string `json:"password" yaml:"password"`
	// Protocol type: "hysteria2" or "tuic"
	Protocol string `json:"protocol" yaml:"protocol"`
	// SNI for TLS (camouflage domain)
	SNI string `json:"sni,omitempty" yaml:"sni,omitempty"`
	// Whether to allow insecure TLS (self-signed certs)
	Insecure bool `json:"insecure,omitempty" yaml:"insecure,omitempty"`
	// Port hopping range, e.g. "20000-40000"
	PortHopping string `json:"port_hopping,omitempty" yaml:"port_hopping,omitempty"`
}

// UserConfig represents the user's local configuration for vibe-pairing.
type UserConfig struct {
	// The VideLink for the private proxy (L2 layer)
	PrivateNode VideLink `json:"private_node" yaml:"private_node"`
	// Routing rules
	Routing RoutingConfig `json:"routing" yaml:"routing"`
	// DNS configuration preferences
	DNS DNSConfig `json:"dns" yaml:"dns"`
	// TUN device settings
	TUN TUNConfig `json:"tun" yaml:"tun"`
}

// ProxyGroup defines a named set of domain/process routing rules.
// Groups form a containment hierarchy: Claude Only ⊂ AI Services ⊂ Global Services.
//
// ROUTING COVERAGE:
//   - DOMAIN-SUFFIX rules catch all subdomains (e.g. "anthropic.com" → api.anthropic.com, console.anthropic.com, etc.)
//   - PROCESS-NAME rules capture ALL traffic from a process regardless of destination domain.
//     However, process-name routing ONLY works in TUN mode (transparent capture at L3).
//     In proxy mode, only apps that honor HTTPS_PROXY are routed — process rules are ignored.
//   - For complete Claude traffic coverage: use TUN mode + process rules ("claude", "claude.exe").
//     This guarantees even CDN/edge endpoints not on anthropic.com are captured.
// Advanced users can edit groups directly in YAML config files.
type ProxyGroup struct {
	// Human-readable group name
	Name string `json:"name" yaml:"name"`
	// Emoji icon for UI display
	Icon string `json:"icon,omitempty" yaml:"icon,omitempty"`
	// Whether this group is active (disabled groups generate no routing rules)
	Enabled bool `json:"enabled" yaml:"enabled"`
	// Domains routed through the tunnel when this group is enabled
	Domains []string `json:"domains,omitempty" yaml:"domains,omitempty"`
	// Process names routed through the tunnel when this group is enabled (TUN mode only)
	ProcessNames []string `json:"process_names,omitempty" yaml:"process_names,omitempty"`
}

// RoutingConfig defines traffic routing rules.
type RoutingConfig struct {
	// Proxy groups for hierarchical routing (v0.8.0+)
	// When non-empty, these take priority over the legacy ProxyDomains/ProxyProcesses fields.
	ProxyGroups []ProxyGroup `json:"proxy_groups,omitempty" yaml:"proxy_groups,omitempty"`
	// Process names that should go through the private proxy (e.g., "Telegram.exe")
	// DEPRECATED: Use ProxyGroups instead. Kept for backward compatibility.
	ProxyProcesses []string `json:"proxy_processes,omitempty" yaml:"proxy_processes,omitempty"`
	// Process names that should go direct (bypass proxy)
	DirectProcesses []string `json:"direct_processes,omitempty" yaml:"direct_processes,omitempty"`
	// Domains to proxy (routed through the tunnel)
	// DEPRECATED: Use ProxyGroups instead. Kept for backward compatibility.
	// If empty and TUN mode with DefaultAction=="direct", DefaultAIProxyDomains are used automatically.
	ProxyDomains []string `json:"proxy_domains,omitempty" yaml:"proxy_domains,omitempty"`
	// Domains to go direct (bypass proxy)
	DirectDomains []string `json:"direct_domains,omitempty" yaml:"direct_domains,omitempty"`
	// Default action: "proxy" or "direct"
	// Recommend "direct" in TUN mode so only ProxyDomains are tunneled.
	DefaultAction string `json:"default_action" yaml:"default_action"`
	// Block IPv6 to prevent leakage (strongly recommended)
	BlockIPv6 bool `json:"block_ipv6" yaml:"block_ipv6"`
}

// DNSConfig defines DNS behavior.
type DNSConfig struct {
	// Enable Fake-IP mode (recommended: true)
	FakeIP bool `json:"fake_ip" yaml:"fake_ip"`
	// Fake-IP IPv4 range (default: 198.18.0.0/15)
	FakeIPv4Range string `json:"fake_ipv4_range,omitempty" yaml:"fake_ipv4_range,omitempty"`
	// Remote DNS server (resolved through the proxy)
	RemoteDNS string `json:"remote_dns,omitempty" yaml:"remote_dns,omitempty"`
}

// TUNConfig defines the TUN/proxy device settings.
type TUNConfig struct {
	// Mode: "tun" (default, captures all traffic) or "proxy" (SOCKS5+HTTP on localhost)
	Mode string `json:"mode,omitempty" yaml:"mode,omitempty"`
	// MTU for the TUN device (auto-calculated if 0, only used in TUN mode)
	MTU int `json:"mtu,omitempty" yaml:"mtu,omitempty"`
	// Auto-detect and align MTU
	AutoMTU bool `json:"auto_mtu" yaml:"auto_mtu"`
	// ListenPort for proxy mode (default: 7891)
	ListenPort int `json:"listen_port,omitempty" yaml:"listen_port,omitempty"`
	// BindInterface forces outbound traffic through a specific NIC (e.g. "WLAN", "Ethernet").
	// Use this when coexisting with another TUN (like Clash Verge) to prevent
	// VP's Hysteria2 UDP from being captured by the other TUN.
	BindInterface string `json:"bind_interface,omitempty" yaml:"bind_interface,omitempty"`
	// DialerProxy routes Hy2 outbound through an existing Clash proxy group (chain proxy).
	// Set this to an existing Clash group name (e.g. "国外流量") when ISP blocks
	// direct UDP to the Hy2 server. Only used in Clash config generation.
	DialerProxy string `json:"dialer_proxy,omitempty" yaml:"dialer_proxy,omitempty"`
}

// videLinkEncryptionKey is the default key for VideLink encoding.
// SECURITY NOTE (Phase 5 - Option A): We deliberately use a hardcoded key here to 
// prioritize UX and easy node sharing. This acts as base64+obfuscation to hide data 
// from rudimentary traffic scrapers, but is NOT true encryption. 
// Do NOT share vide:// links on public forums. Share only via E2E encrypted chats.
var videLinkEncryptionKey = []byte("vibe-pairing-key-32bytes-long!!!")

// EncodeVideLink encrypts and encodes a VideLink into a shareable string.
func EncodeVideLink(link *VideLink) (string, error) {
	data, err := json.Marshal(link)
	if err != nil {
		return "", fmt.Errorf("marshal VideLink: %w", err)
	}

	block, err := aes.NewCipher(videLinkEncryptionKey)
	if err != nil {
		return "", fmt.Errorf("create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("create GCM: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("generate nonce: %w", err)
	}

	encrypted := gcm.Seal(nonce, nonce, data, nil)
	encoded := base64.URLEncoding.EncodeToString(encrypted)

	return "vide://" + encoded, nil
}

// DecodeVideLink decodes and decrypts a VideLink from a shareable string.
func DecodeVideLink(code string) (*VideLink, error) {
	const prefix = "vide://"
	if len(code) < len(prefix) || code[:len(prefix)] != prefix {
		return nil, fmt.Errorf("invalid VideLink: must start with %q", prefix)
	}

	encrypted, err := base64.URLEncoding.DecodeString(code[len(prefix):])
	if err != nil {
		return nil, fmt.Errorf("base64 decode: %w", err)
	}

	block, err := aes.NewCipher(videLinkEncryptionKey)
	if err != nil {
		return nil, fmt.Errorf("create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create GCM: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(encrypted) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := encrypted[:nonceSize], encrypted[nonceSize:]
	data, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("decrypt: %w", err)
	}

	var link VideLink
	if err := json.Unmarshal(data, &link); err != nil {
		return nil, fmt.Errorf("unmarshal VideLink: %w", err)
	}

	return &link, nil
}

// DefaultAIProxyDomains contains the minimal set of AI service domains that
// cannot be accessed directly and must go through the tunnel.
//
// Rationale: Only Anthropic/Claude is commonly geo-blocked. Other services
// (OpenAI, Google AI, Hugging Face etc.) are typically accessible via
// local transparent proxies. Users can extend this list in the GUI editor.
var DefaultAIProxyDomains = []string{
	"anthropic.com",
	"claude.ai",
	// Uncomment to add more if blocked in your environment:
	// "openai.com",
	// "oai.azure.com",
	// "generativelanguage.googleapis.com",
	// "makersuite.google.com",
	// "huggingface.co",
	// "mistral.ai",
	// "groq.com",
	// "perplexity.ai",
}

// DefaultProxyGroups returns the 3 preset proxy groups with containment hierarchy:
//   Claude Only ⊂ AI Services ⊂ Global Services
// Each larger group is a superset — it includes all domains from smaller groups
// plus its own additions. This means enabling only "AI Services" covers Claude too.
//
// NOTE: Domain rules (DOMAIN-SUFFIX) cover all subdomains automatically.
// Process rules (PROCESS-NAME) guarantee complete capture in TUN mode —
// even if Claude connects to CDN endpoints outside anthropic.com.
func DefaultProxyGroups() []ProxyGroup {
	return []ProxyGroup{
		{
			Name:    "Claude Only",
			Icon:    "🤖",
			Enabled: true,
			Domains: []string{
				"anthropic.com",
				"claude.ai",
				"console.anthropic.com",
			},
			ProcessNames: []string{
				"claude",
				"claude.exe",
				"Claude.exe", // Claude Desktop (Electron)
			},
		},
		{
			Name:    "AI Services",
			Icon:    "🧠",
			Enabled: true,
			Domains: []string{
				// Superset: includes Claude domains + other AI services
				"anthropic.com",
				"claude.ai",
				"console.anthropic.com",
				"openai.com",
				"oai.azure.com",
				"generativelanguage.googleapis.com",
				"cursor.sh",
				"api.github.com",
				"copilot.github.com",
				"huggingface.co",
				"mistral.ai",
				"groq.com",
				"perplexity.ai",
			},
			ProcessNames: []string{
				"claude",
				"claude.exe",
				"Claude.exe",  // Claude Desktop
				"Code.exe",
				"code",
				"Cursor.exe",  // Cursor IDE
				"cursor",
			},
		},
		{
			Name:    "Global Services",
			Icon:    "🌏",
			Enabled: false, // Disabled by default — high traffic, use with caution on home broadband
			Domains: []string{
				// Superset: includes all AI Services domains + general overseas sites
				"anthropic.com",
				"claude.ai",
				"console.anthropic.com",
				"openai.com",
				"oai.azure.com",
				"generativelanguage.googleapis.com",
				"cursor.sh",
				"api.github.com",
				"copilot.github.com",
				"huggingface.co",
				"mistral.ai",
				"groq.com",
				"perplexity.ai",
				"google.com",
				"youtube.com",
				"github.com",
				"twitter.com",
				"x.com",
				"telegram.org",
				"reddit.com",
				"wikipedia.org",
				"medium.com",
			},
			ProcessNames: []string{
				"claude",
				"claude.exe",
				"Code.exe",
				"code",
				"chrome",
				"chrome.exe",
				"msedge.exe",
			},
		},
	}
}

// DefaultUserConfig returns a sane default UserConfig.
// Uses ProxyGroups (v0.8.0+) as the primary routing mechanism.
func DefaultUserConfig() *UserConfig {
	return &UserConfig{
		PrivateNode: VideLink{
			Protocol: "hysteria2",
			Port:     443,
			Insecure: true,
			SNI:      "www.microsoft.com",
		},
		Routing: RoutingConfig{
			// DefaultAction: "direct" = Clash "Rule mode" — only matched groups go through tunnel.
			// DefaultAction: "proxy"  = Clash "Global mode" — all traffic goes through tunnel.
			// ⚠️ NEVER revert to DefaultAction: "proxy" as the TUN default.
			DefaultAction: "direct",
			ProxyGroups:   DefaultProxyGroups(),
			ProxyDomains:  DefaultAIProxyDomains, // Legacy fallback
			BlockIPv6:     true,
		},
		DNS: DNSConfig{
			FakeIP:        true,
			FakeIPv4Range: "198.18.0.0/15",
			RemoteDNS:     "https://8.8.8.8/dns-query",
		},
		TUN: TUNConfig{
			AutoMTU: true,
		},
	}
}

// ActiveProxyDomains returns all unique domains from enabled proxy groups.
// If no proxy groups are defined, falls back to legacy ProxyDomains field.
func (r *RoutingConfig) ActiveProxyDomains() []string {
	if len(r.ProxyGroups) == 0 {
		return r.ProxyDomains
	}
	seen := make(map[string]bool)
	var domains []string
	for _, g := range r.ProxyGroups {
		if !g.Enabled {
			continue
		}
		for _, d := range g.Domains {
			if !seen[d] {
				seen[d] = true
				domains = append(domains, d)
			}
		}
	}
	return domains
}

// ActiveProxyProcesses returns all unique process names from enabled proxy groups.
// If no proxy groups are defined, falls back to legacy ProxyProcesses field.
func (r *RoutingConfig) ActiveProxyProcesses() []string {
	if len(r.ProxyGroups) == 0 {
		return r.ProxyProcesses
	}
	seen := make(map[string]bool)
	var procs []string
	for _, g := range r.ProxyGroups {
		if !g.Enabled {
			continue
		}
		for _, p := range g.ProcessNames {
			if !seen[p] {
				seen[p] = true
				procs = append(procs, p)
			}
		}
	}
	return procs
}
