package main

import (
	"testing"
)

func TestApp_DefaultProxyDomainsIncludeModernAIAndOAuth(t *testing.T) {
	app := NewApp()
	domains := app.GetDefaultProxyDomains()
	if len(domains) < 15 {
		t.Fatalf("expected modern AI + OAuth domain list, got only %d entries", len(domains))
	}

	want := map[string]bool{
		"claude.ai":                 false,
		"cursor.com":                false,
		"grok.com":                  false,
		"antigravity.google":        false,
		"gemini.google.com":         false,
		"challenges.cloudflare.com": false,
		"accounts.google.com":       false,
	}
	for _, d := range domains {
		if _, ok := want[d]; ok {
			want[d] = true
		}
	}
	for d, found := range want {
		if !found {
			t.Errorf("default proxy domains missing %q", d)
		}
	}
}

func TestApp_GetAppInfoAndSettingsDefaults(t *testing.T) {
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("HOME", t.TempDir())

	app := NewApp()
	info := app.GetAppInfo()
	if info["name"] != "Vibe-Pairing" || info["go"] == "" {
		t.Errorf("unexpected GetAppInfo: %+v", info)
	}

	settings := app.GetSettings()
	if settings.Theme != "dark" || settings.Language == "" {
		t.Errorf("unexpected default settings: %+v", settings)
	}

	settings.Theme = "light"
	settings.Language = "en"
	settings.ControllerURL = "http://127.0.0.1:9090"
	if err := app.SaveSettings(settings); err != "" {
		t.Fatalf("SaveSettings failed: %s", err)
	}

	reloaded := app.GetSettings()
	if reloaded.Theme != "light" || reloaded.Language != "en" || reloaded.ControllerURL != "http://127.0.0.1:9090" {
		t.Errorf("reloaded settings mismatch: %+v", reloaded)
	}
}

func TestApp_SaveAndLoadConfigRoundTrip(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("USERPROFILE", tmp)
	t.Setenv("HOME", tmp)

	app := NewApp()
	in := NodeConfig{
		Server:        "your-node.example.com",
		Port:          8443,
		Password:      "secret-roundtrip",
		SNI:           "www.microsoft.com",
		Mode:          "proxy",
		ListenPort:    17891,
		DialerProxy:   "RelayGroup",
		BindInterface: "Ethernet",
		ProxyDomains:  []string{"claude.ai", "antigravity.google"},
	}

	if err := app.SaveConfig(in); err != "" {
		t.Fatalf("SaveConfig failed: %s", err)
	}

	got := app.LoadConfig()
	if got.Server != in.Server || got.Port != in.Port || got.ListenPort != in.ListenPort || got.DialerProxy != in.DialerProxy || got.BindInterface != in.BindInterface {
		t.Errorf("LoadConfig mismatch:\nwant: %+v\ngot:  %+v", in, got)
	}
	if len(got.ProxyDomains) != 2 || got.ProxyDomains[0] != "claude.ai" {
		t.Errorf("ProxyDomains mismatch: %v", got.ProxyDomains)
	}
}
