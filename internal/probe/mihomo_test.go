package probe

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestDiscoverClashRuntimeFromDir(t *testing.T) {
	dir := t.TempDir()
	yamlContent := `mode: rule
mixed-port: 7897
external-controller: ''
secret: my-secret
tun:
  enable: true
external-controller-pipe: \\.\pipe\verge-mihomo-test
external-controller-unix: /tmp/verge-mihomo.sock
`
	if err := os.WriteFile(filepath.Join(dir, "clash-verge.yaml"), []byte(yamlContent), 0600); err != nil {
		t.Fatal(err)
	}

	info, err := DiscoverClashRuntimeFromDir(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.MixedPort != 7897 {
		t.Errorf("MixedPort = %d, want 7897", info.MixedPort)
	}
	if info.ProxyAddr() != "127.0.0.1:7897" {
		t.Errorf("ProxyAddr() = %q, want 127.0.0.1:7897", info.ProxyAddr())
	}
	if !info.TUNEnabled {
		t.Error("expected TUNEnabled = true")
	}
	if info.Secret != "my-secret" {
		t.Errorf("Secret = %q, want my-secret", info.Secret)
	}
	if runtime.GOOS == "windows" {
		if info.ControllerIPC != `\\.\pipe\verge-mihomo-test` {
			t.Errorf("ControllerIPC = %q", info.ControllerIPC)
		}
	} else {
		if info.ControllerIPC != `/tmp/verge-mihomo.sock` {
			t.Errorf("ControllerIPC = %q", info.ControllerIPC)
		}
	}
}

func TestProbeMatrix_BackhaulOutageAndProtocolDiagnosis(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/version", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(VersionInfo{Meta: true, Version: "v1.19.0"})
	})
	mux.HandleFunc("/proxies", func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]interface{}{
			"proxies": map[string]ProxyInfo{
				"🤖 Claude & AI": {
					Name: "🤖 Claude & AI",
					Type: "URLTest",
					Now:  "🏠 大阪家宽(经V.PS)-Reality",
					All:  []string{"🏠 大阪家宽(经V.PS)-Reality", "🏠 大阪家宽(经阿里)-Hy2"},
				},
				"⚡ 高速直出": {
					Name: "⚡ 高速直出",
					Type: "URLTest",
					Now:  "⚡ V.PS直出-Reality",
					All:  []string{"⚡ V.PS直出-Reality", "⚡ 阿里直出-Hy2"},
				},
				"🏠 大阪家宽(经V.PS)-Reality": {Name: "🏠 大阪家宽(经V.PS)-Reality", Type: "Vless"},
				"🏠 大阪家宽(经阿里)-Hy2":      {Name: "🏠 大阪家宽(经阿里)-Hy2", Type: "Hysteria2"},
				"⚡ V.PS直出-Reality":       {Name: "⚡ V.PS直出-Reality", Type: "Vless"},
				"⚡ 阿里直出-Hy2":             {Name: "⚡ 阿里直出-Hy2", Type: "Hysteria2"},
			},
		}
		_ = json.NewEncoder(w).Encode(resp)
	})
	mux.HandleFunc("/proxies/", func(w http.ResponseWriter, r *http.Request) {
		// Simulate: all residential paths fail (backhaul down) + all Hy2 fail, while V.PS direct Reality succeeds
		if strings.Contains(r.URL.Path, "V.PS直出-Reality") {
			_ = json.NewEncoder(w).Encode(map[string]int{"delay": 62})
			return
		}
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"message":"An error occurred in the delay test"}`))
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	client := NewMihomoTCPClient(srv.URL, "test-secret")
	report, err := ProbeMatrix(context.Background(), client, MatrixOptions{TimeoutMs: 1000})
	if err != nil {
		t.Fatalf("ProbeMatrix error: %v", err)
	}

	if report.CoreVersion != "v1.19.0" {
		t.Errorf("CoreVersion = %q, want v1.19.0", report.CoreVersion)
	}
	if len(report.Groups) != 2 {
		t.Fatalf("expected 2 groups, got %d", len(report.Groups))
	}

	// Should diagnose both: (1) residential group all down while direct group alive, and (2) Hysteria2 dead while VLESS alive
	joined := strings.Join(report.Diagnoses, "\n")
	if !strings.Contains(joined, "backhaul tunnel") {
		t.Errorf("expected backhaul diagnosis, got: %v", report.Diagnoses)
	}
	if !strings.Contains(joined, "Hysteria2") {
		t.Errorf("expected Hysteria2 protocol diagnosis, got: %v", report.Diagnoses)
	}
}

func TestMatchDomainRuleAndResolveGroupLeaf(t *testing.T) {
	rules := []RuleInfo{
		{Type: "DomainSuffix", Payload: "claude.ai", Proxy: "🤖 Claude & AI"},
		{Type: "Domain", Payload: "accounts.google.com", Proxy: "🤖 Claude & AI"},
		{Type: "DOMAIN-SUFFIX", Payload: "github.com", Proxy: "🛠️ GitHub"},
		{Type: "Match", Payload: "", Proxy: "🚀 兜底代理"},
	}
	proxies := map[string]ProxyInfo{
		"🤖 Claude & AI": {Name: "🤖 Claude & AI", Type: "URLTest", Now: "🏠 大阪家宽-Reality"},
		"🛠️ GitHub":    {Name: "🛠️ GitHub", Type: "Selector", Now: "⚡ 自动容灾"},
		"⚡ 自动容灾":       {Name: "⚡ 自动容灾", Type: "URLTest", Now: "⚡ V.PS直出-Reality"},
	}

	rule, target := MatchDomainRule(rules, "api.claude.ai")
	if target != "🤖 Claude & AI" || rule != "DOMAIN-SUFFIX,claude.ai" {
		t.Errorf("MatchDomainRule(api.claude.ai) = (%q, %q)", rule, target)
	}
	_, leaf := ResolveGroupLeaf(proxies, target)
	if leaf != "🏠 大阪家宽-Reality" {
		t.Errorf("leaf = %q, want 🏠 大阪家宽-Reality", leaf)
	}

	_, devTarget := MatchDomainRule(rules, "api.github.com")
	chain, devLeaf := ResolveGroupLeaf(proxies, devTarget)
	if devLeaf != "⚡ V.PS直出-Reality" || len(chain) != 3 {
		t.Errorf("dev resolve = (%v, %q)", chain, devLeaf)
	}
}
