package security

import (
	"strings"
	"testing"
)

// TestChromeSafetyFlags verifies that anti-fingerprint flags are generated.
// (Already exists in audit_test.go but let's add more comprehensive tests)

// TestChromeSafetyFlags_Complete tests all flag categories.
func TestChromeSafetyFlags_Complete(t *testing.T) {
	profile := &BrowserProfile{
		Country:   "JP",
		Timezone:  "Asia/Tokyo",
		Language:  "ja",
		ProxyAddr: "127.0.0.1:1080",
	}

	flags := ChromeSafetyFlags(profile)
	flagStr := strings.Join(flags, " ")

	checks := []struct {
		name     string
		contains string
	}{
		{"WebRTC disabled", "disable_non_proxied_udp"},
		{"WebRTC permission", "enforce-webrtc-ip-permission-check"},
		{"No background network", "disable-background-networking"},
		{"Separate profile", "user-data-dir="},
		{"No first run", "no-first-run"},
		{"Timezone override", "--timezone=Asia/Tokyo"},
		{"Language", "--lang=ja"},
		{"Accept lang", "--accept-lang=ja"},
		{"SOCKS5 proxy", "--proxy-server=socks5://127.0.0.1:1080"},
	}

	for _, check := range checks {
		t.Run(check.name, func(t *testing.T) {
			if !strings.Contains(flagStr, check.contains) {
				t.Errorf("Missing flag containing %q in: %s", check.contains, flagStr)
			}
		})
	}
}

// TestChromeSafetyFlags_NilProfile tests that nil profile doesn't panic.
func TestChromeSafetyFlags_NilProfile(t *testing.T) {
	flags := ChromeSafetyFlags(nil)
	if len(flags) == 0 {
		t.Error("Expected base flags even with nil profile")
	}
	// Should still have WebRTC disabled
	flagStr := strings.Join(flags, " ")
	if !strings.Contains(flagStr, "disable_non_proxied_udp") {
		t.Error("WebRTC should be disabled even with nil profile")
	}
}

// TestCountryToProfile tests country code mapping.
func TestCountryToProfile_Mapping(t *testing.T) {
	tests := []struct {
		country  string
		tz       string
		lang     string
	}{
		{"JP", "Asia/Tokyo", "ja"},
		{"US", "America/New_York", "en-US"},
		{"KR", "Asia/Seoul", "ko"},
		{"SG", "Asia/Singapore", "en-SG"},
		{"GB", "Europe/London", "en-GB"},
	}

	for _, tt := range tests {
		t.Run(tt.country, func(t *testing.T) {
			profile := CountryToProfile(tt.country)
			if profile.Timezone != tt.tz {
				t.Errorf("Expected TZ %s, got %s", tt.tz, profile.Timezone)
			}
			if profile.Language != tt.lang {
				t.Errorf("Expected lang %s, got %s", tt.lang, profile.Language)
			}
		})
	}
}

// TestCountryToProfile_Unknown tests fallback for unknown country codes.
func TestCountryToProfile_Unknown(t *testing.T) {
	profile := CountryToProfile("XX")
	if profile.Timezone != "UTC" {
		t.Errorf("Unknown country should fallback to UTC, got %s", profile.Timezone)
	}
	if profile.Language != "en" {
		t.Errorf("Unknown country should fallback to 'en', got %s", profile.Language)
	}
}

// TestFixSystemTimezone tests timezone command generation.
func TestFixSystemTimezone_Commands(t *testing.T) {
	tests := []struct {
		country string
		wantErr bool
	}{
		{"JP", false},
		{"US", false},
		{"XX", true}, // Unknown
	}

	for _, tt := range tests {
		t.Run(tt.country, func(t *testing.T) {
			cmd, err := FixSystemTimezone(tt.country)
			if tt.wantErr {
				if err == nil {
					t.Error("Expected error for unknown country")
				}
				return
			}
			if err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
			if cmd == "" {
				t.Error("Expected non-empty command")
			}
		})
	}
}
