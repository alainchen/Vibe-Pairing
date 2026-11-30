package probe

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// ClashRuntimeInfo describes how to connect to the locally running Clash Verge Rev / Mihomo core.
type ClashRuntimeInfo struct {
	DataDir        string `json:"data_dir,omitempty"`
	MixedPort      int    `json:"mixed_port"`
	ControllerAddr string `json:"controller_addr,omitempty"` // e.g. "http://127.0.0.1:9090"
	ControllerIPC  string `json:"controller_ipc,omitempty"`  // Windows named pipe or Unix socket
	Secret         string `json:"-"`                         // never serialize secret
	TUNEnabled     bool   `json:"tun_enabled"`
}

// ProxyAddr returns the localhost mixed-port address (e.g. "127.0.0.1:7897").
func (r *ClashRuntimeInfo) ProxyAddr() string {
	port := r.MixedPort
	if port <= 0 {
		port = 7890
	}
	return fmt.Sprintf("127.0.0.1:%d", port)
}

// DiscoverClashRuntime locates Clash Verge Rev's runtime config (clash-verge.yaml / verge.yaml)
// and extracts its active mixed-port and Mihomo External Controller endpoint (TCP, Named Pipe, or Unix Socket).
func DiscoverClashRuntime() (*ClashRuntimeInfo, error) {
	dir, err := defaultClashVergeDataDir()
	if err != nil {
		return nil, err
	}
	return DiscoverClashRuntimeFromDir(dir)
}

// DiscoverClashRuntimeFromDir parses Clash Verge Rev config files from a given data directory.
func DiscoverClashRuntimeFromDir(dataDir string) (*ClashRuntimeInfo, error) {
	info := &ClashRuntimeInfo{
		DataDir:   dataDir,
		MixedPort: 7890,
	}

	// 1. Parse generated runtime clash-verge.yaml (authoritative when Clash Verge is running)
	runtimePath := filepath.Join(dataDir, "clash-verge.yaml")
	if data, err := os.ReadFile(runtimePath); err == nil {
		var rt struct {
			MixedPort              int    `yaml:"mixed-port"`
			ExternalController     string `yaml:"external-controller"`
			ExternalControllerPipe string `yaml:"external-controller-pipe"`
			ExternalControllerUnix string `yaml:"external-controller-unix"`
			Secret                 string `yaml:"secret"`
			TUN                    struct {
				Enable bool `yaml:"enable"`
			} `yaml:"tun"`
		}
		if err := yaml.Unmarshal(data, &rt); err == nil {
			if rt.MixedPort > 0 {
				info.MixedPort = rt.MixedPort
			}
			info.TUNEnabled = rt.TUN.Enable
			info.Secret = strings.TrimSpace(rt.Secret)
			if ec := strings.TrimSpace(rt.ExternalController); ec != "" {
				info.ControllerAddr = normalizeControllerURL(ec)
			}
			if runtime.GOOS == "windows" && strings.TrimSpace(rt.ExternalControllerPipe) != "" {
				info.ControllerIPC = strings.TrimSpace(rt.ExternalControllerPipe)
			} else if runtime.GOOS != "windows" && strings.TrimSpace(rt.ExternalControllerUnix) != "" {
				info.ControllerIPC = strings.TrimSpace(rt.ExternalControllerUnix)
			}
		}
	}

	// 2. Fallback to verge.yaml for mixed-port / TUN state if clash-verge.yaml wasn't present
	if info.ControllerAddr == "" && info.ControllerIPC == "" {
		vergePath := filepath.Join(dataDir, "verge.yaml")
		if data, err := os.ReadFile(vergePath); err == nil {
			var v struct {
				VergeMixedPort int  `yaml:"verge_mixed_port"`
				EnableTUNMode  bool `yaml:"enable_tun_mode"`
			}
			if err := yaml.Unmarshal(data, &v); err == nil {
				if v.VergeMixedPort > 0 {
					info.MixedPort = v.VergeMixedPort
				}
				info.TUNEnabled = v.EnableTUNMode
			}
		}
	}

	// 3. Last resort fallback: standard Mihomo TCP controller port
	if info.ControllerAddr == "" && info.ControllerIPC == "" {
		info.ControllerAddr = "http://127.0.0.1:9090"
	}

	return info, nil
}

func normalizeControllerURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if strings.HasPrefix(raw, ":") {
		raw = "127.0.0.1" + raw
	}
	if !strings.HasPrefix(raw, "http://") && !strings.HasPrefix(raw, "https://") {
		raw = "http://" + raw
	}
	return strings.TrimRight(raw, "/")
}

func defaultClashVergeDataDir() (string, error) {
	switch runtime.GOOS {
	case "windows":
		appData := os.Getenv("APPDATA")
		if appData == "" {
			return "", fmt.Errorf("APPDATA not set")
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
			if _, err := os.Stat(filepath.Join(dir, "clash-verge.yaml")); err == nil {
				return dir, nil
			}
		}
		return candidates[0], nil
	default:
		return "", fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}
}

// MihomoClient communicates with a running Mihomo / Clash Meta core over
// HTTP TCP, Windows Named Pipe, or Unix Domain Socket.
type MihomoClient struct {
	baseURL    string
	secret     string
	endpoint   string
	httpClient *http.Client
}

// NewMihomoClient builds a client from ClashRuntimeInfo.
// Prefers TCP ControllerAddr if configured, otherwise uses local IPC (Named Pipe / Unix Socket).
func NewMihomoClient(info *ClashRuntimeInfo) (*MihomoClient, error) {
	if info == nil {
		return nil, fmt.Errorf("clash runtime info is nil")
	}

	if info.ControllerAddr != "" {
		return NewMihomoTCPClient(info.ControllerAddr, info.Secret), nil
	}
	if info.ControllerIPC != "" {
		ipcPath := info.ControllerIPC
		transport := &http.Transport{
			DisableKeepAlives: true,
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				return dialLocalIPC(ctx, ipcPath)
			},
		}
		return &MihomoClient{
			baseURL:  "http://localhost",
			secret:   info.Secret,
			endpoint: ipcPath,
			httpClient: &http.Client{
				Transport: transport,
				Timeout:   10 * time.Second,
			},
		}, nil
	}
	return nil, fmt.Errorf("no Clash/Mihomo controller address or IPC pipe configured")
}

// NewMihomoTCPClient builds a client targeting an explicit HTTP controller URL.
func NewMihomoTCPClient(controllerURL, secret string) *MihomoClient {
	base := normalizeControllerURL(controllerURL)
	return &MihomoClient{
		baseURL:  base,
		secret:   secret,
		endpoint: base,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Endpoint returns a human-readable description of the controller endpoint.
func (c *MihomoClient) Endpoint() string {
	return c.endpoint
}

func (c *MihomoClient) doJSON(ctx context.Context, method, path string, reqBody interface{}, out interface{}) error {
	var bodyReader io.Reader
	if reqBody != nil {
		b, err := json.Marshal(reqBody)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return err
	}
	if c.secret != "" {
		req.Header.Set("Authorization", "Bearer "+c.secret)
	}
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var errBody struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(data, &errBody) == nil && errBody.Message != "" {
			return fmt.Errorf("HTTP %d: %s", resp.StatusCode, errBody.Message)
		}
		msg := strings.TrimSpace(string(data))
		if len(msg) > 120 {
			msg = msg[:120]
		}
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, msg)
	}
	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return fmt.Errorf("decode %s: %w", path, err)
		}
	}
	return nil
}

// VersionInfo is returned by GET /version.
type VersionInfo struct {
	Meta    bool   `json:"meta"`
	Version string `json:"version"`
}

// Version checks connectivity to Mihomo and returns its version string.
func (c *MihomoClient) Version(ctx context.Context) (*VersionInfo, error) {
	var v VersionInfo
	if err := c.doJSON(ctx, http.MethodGet, "/version", nil, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// DelayEntry represents a historical delay measurement stored by Mihomo.
type DelayEntry struct {
	Time  string `json:"time"`
	Delay int    `json:"delay"`
}

// ProxyInfo represents a proxy node or proxy group returned by GET /proxies.
type ProxyInfo struct {
	Name    string       `json:"name"`
	Type    string       `json:"type"` // Selector, URLTest, Fallback, LoadBalance, Vless, AnyTLS, Hysteria2, Direct, Reject, ...
	Alive   bool         `json:"alive"`
	Now     string       `json:"now,omitempty"`
	All     []string     `json:"all,omitempty"`
	History []DelayEntry `json:"history,omitempty"`
	UDP     bool         `json:"udp"`
}

// IsGroup returns true if this entry is a proxy group containing child proxies.
func (p ProxyInfo) IsGroup() bool {
	if len(p.All) > 0 {
		return true
	}
	switch strings.ToLower(p.Type) {
	case "selector", "urltest", "fallback", "loadbalance", "relay":
		return true
	}
	return false
}

// IsBuiltin returns true for built-in meta nodes (DIRECT, REJECT, GLOBAL, etc.).
func (p ProxyInfo) IsBuiltin() bool {
	switch strings.ToUpper(p.Name) {
	case "DIRECT", "REJECT", "REJECT-DROP", "PASS", "COMPATIBLE", "GLOBAL":
		return true
	}
	switch strings.ToLower(p.Type) {
	case "direct", "reject", "rejectdrop", "pass", "compatible":
		return true
	}
	return false
}

// GetProxies retrieves all proxies and proxy groups from Mihomo.
func (c *MihomoClient) GetProxies(ctx context.Context) (map[string]ProxyInfo, error) {
	var resp struct {
		Proxies map[string]ProxyInfo `json:"proxies"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/proxies", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Proxies, nil
}

// TestProxyDelay runs a live latency test on a specific proxy node through Mihomo.
func (c *MihomoClient) TestProxyDelay(ctx context.Context, proxyName, testURL string, timeoutMs int) (int, error) {
	if testURL == "" {
		testURL = "https://www.gstatic.com/generate_204"
	}
	if timeoutMs <= 0 {
		timeoutMs = 3000
	}

	escapedName := url.PathEscape(proxyName)
	q := url.Values{}
	q.Set("url", testURL)
	q.Set("timeout", fmt.Sprintf("%d", timeoutMs))

	var resp struct {
		Delay   int    `json:"delay"`
		Message string `json:"message,omitempty"`
	}
	path := fmt.Sprintf("/proxies/%s/delay?%s", escapedName, q.Encode())
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return 0, err
	}
	if resp.Delay <= 0 {
		return 0, fmt.Errorf("delay test returned %d (%s)", resp.Delay, resp.Message)
	}
	return resp.Delay, nil
}

// SwitchProxy changes the active selection of a Selector proxy group.
func (c *MihomoClient) SwitchProxy(ctx context.Context, groupName, proxyName string) error {
	escapedGroup := url.PathEscape(groupName)
	return c.doJSON(ctx, http.MethodPut, "/proxies/"+escapedGroup, map[string]string{
		"name": proxyName,
	}, nil)
}

// RuleInfo represents a single routing rule returned by GET /rules.
type RuleInfo struct {
	Type    string `json:"type"`
	Payload string `json:"payload"`
	Proxy   string `json:"proxy"`
}

// GetRules retrieves the active routing rule table from Mihomo.
func (c *MihomoClient) GetRules(ctx context.Context) ([]RuleInfo, error) {
	var resp struct {
		Rules []RuleInfo `json:"rules"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/rules", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Rules, nil
}

// ResolveGroupLeaf follows ProxyInfo.Now links from a group name down to the
// concrete leaf proxy (or DIRECT/REJECT), returning the traversal chain and leaf name.
func ResolveGroupLeaf(proxies map[string]ProxyInfo, start string) (chain []string, leaf string) {
	curr := start
	visited := make(map[string]bool)
	for curr != "" && !visited[curr] {
		visited[curr] = true
		chain = append(chain, curr)
		p, ok := proxies[curr]
		if !ok || p.Now == "" {
			break
		}
		curr = p.Now
	}
	if len(chain) > 0 {
		leaf = chain[len(chain)-1]
	}
	return chain, leaf
}

// MatchDomainRule finds the first Mihomo rule in the rule table matching the given domain.
// Handles both YAML-style types ("DOMAIN-SUFFIX") and live Mihomo /rules JSON CamelCase
// types ("DomainSuffix", "Domain", "DomainKeyword", "Match").
func MatchDomainRule(rules []RuleInfo, domain string) (matchedRule string, target string) {
	d := strings.ToLower(strings.TrimSpace(domain))
	var matchFallback string
	sawRuleSetOrGeoIP := false
	for _, r := range rules {
		rt := strings.ReplaceAll(strings.ToUpper(r.Type), "-", "")
		payload := strings.ToLower(strings.TrimSpace(r.Payload))
		switch rt {
		case "DOMAIN":
			if d == payload {
				return fmt.Sprintf("DOMAIN,%s", r.Payload), r.Proxy
			}
		case "DOMAINSUFFIX":
			if d == payload || strings.HasSuffix(d, "."+payload) {
				return fmt.Sprintf("DOMAIN-SUFFIX,%s", r.Payload), r.Proxy
			}
		case "DOMAINKEYWORD":
			if payload != "" && strings.Contains(d, payload) {
				return fmt.Sprintf("DOMAIN-KEYWORD,%s", r.Payload), r.Proxy
			}
		case "RULESET", "GEOIP":
			sawRuleSetOrGeoIP = true
		case "MATCH":
			if matchFallback == "" {
				matchFallback = r.Proxy
			}
		}
	}
	if matchFallback != "" {
		if sawRuleSetOrGeoIP {
			return "RULE-SET/MATCH", matchFallback
		}
		return "MATCH", matchFallback
	}
	return "", ""
}
