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

// RoutingConfig defines traffic routing rules.
type RoutingConfig struct {
	// Process names that should go through the private proxy (e.g., "Telegram.exe")
	ProxyProcesses []string `json:"proxy_processes,omitempty" yaml:"proxy_processes,omitempty"`
	// Process names that should go direct (bypass proxy)
	DirectProcesses []string `json:"direct_processes,omitempty" yaml:"direct_processes,omitempty"`
	// Domains to proxy (routed through the tunnel)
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

// DefaultUserConfig returns a sane default UserConfig.
func DefaultUserConfig() *UserConfig {
	return &UserConfig{
		PrivateNode: VideLink{
			Protocol: "hysteria2",
			Port:     443,
			Insecure: true,
			SNI:      "www.microsoft.com",
		},
		Routing: RoutingConfig{
		// DefaultAction: "direct" = Clash "Rule mode" — only ProxyDomains go through tunnel, everything else is direct.
		// DefaultAction: "proxy"  = Clash "Global mode" — all traffic goes through tunnel.
		// NOTE: "Direct mode" in Clash means NO proxy at all (tunnel disconnected). There is no such config here.
		// ⚠️ NEVER revert to DefaultAction: "proxy" as the TUN default — if sing-box crashes, the whole machine loses internet.
		DefaultAction: "direct",
		ProxyDomains:  DefaultAIProxyDomains,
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
