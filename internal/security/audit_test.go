package security

import (
	"testing"
)

func TestIsIPResidential(t *testing.T) {
	tests := []struct {
		org      string
		expected bool
	}{
		{"AS2516 KDDI Corporation", true},
		{"AS17676 Softbank BB Corp.", true},
		{"AS4713 NTT Communications", true},
		{"AS16509 Amazon.com, Inc.", false},
		{"AS15169 Google Cloud", false},
		{"AS8075 Microsoft Azure", false},
		{"AS13335 Cloudflare, Inc.", false},
		{"AS14061 DigitalOcean, LLC", false},
		{"AS24940 Hetzner Online GmbH", false},
		{"AS21859 Zenlayer Inc", false},
		{"AS4134 China Telecom", true},
		{"AS4837 China Unicom", true},
		{"Random ISP Provider", true},
		{"Some Hosting Company", false},
		{"MyVPS Cloud Services", false},
	}

	for _, tt := range tests {
		t.Run(tt.org, func(t *testing.T) {
			result := IsIPResidential(tt.org)
			if result != tt.expected {
				t.Errorf("IsIPResidential(%q) = %v, want %v", tt.org, result, tt.expected)
			}
		})
	}
}

func TestIsCorporateDNS(t *testing.T) {
	tests := []struct {
		dns      string
		expected bool
	}{
		{"10.10.1.1", true},
		{"10.0.0.1", true},
		{"192.168.1.1", true},
		{"172.16.0.1", true},
		{"172.31.255.1", true},
		{"8.8.8.8", false},
		{"1.1.1.1", false},
		{"223.5.5.5", false},
		{"114.114.114.114", false},
	}

	for _, tt := range tests {
		t.Run(tt.dns, func(t *testing.T) {
			result := IsCorporateDNS(tt.dns)
			if result != tt.expected {
				t.Errorf("IsCorporateDNS(%q) = %v, want %v", tt.dns, result, tt.expected)
			}
		})
	}
}

func TestIsTimezoneMatch(t *testing.T) {
	tests := []struct {
		tz      string
		country string
		match   bool
	}{
		{"Asia/Tokyo", "JP", true},
		{"JST", "JP", true},
		{"America/New_York", "JP", false},
		{"Asia/Seoul", "KR", true},
		{"America/Los_Angeles", "US", false}, // PST not in the prefix check
		{"Europe/London", "GB", true},
		{"Asia/Tokyo", "US", false},
		{"UTC", "XX", true}, // Unknown country, should pass
	}

	for _, tt := range tests {
		name := tt.tz + "_" + tt.country
		t.Run(name, func(t *testing.T) {
			result := IsTimezoneMatch(tt.tz, tt.country)
			if result != tt.match {
				t.Errorf("IsTimezoneMatch(%q, %q) = %v, want %v", tt.tz, tt.country, result, tt.match)
			}
		})
	}
}

func TestCountryToProfile(t *testing.T) {
	// Japan profile
	jp := CountryToProfile("JP")
	if jp.Timezone != "Asia/Tokyo" {
		t.Errorf("JP timezone: got %s, want Asia/Tokyo", jp.Timezone)
	}
	if jp.Language != "ja" {
		t.Errorf("JP language: got %s, want ja", jp.Language)
	}

	// Unknown country
	xx := CountryToProfile("XX")
	if xx.Timezone != "UTC" {
		t.Errorf("Unknown timezone: got %s, want UTC", xx.Timezone)
	}
}

func TestFixSystemTimezone(t *testing.T) {
	cmd, err := FixSystemTimezone("JP")
	if err != nil {
		t.Fatalf("FixSystemTimezone(JP) error: %v", err)
	}
	if cmd == "" {
		t.Error("command should not be empty")
	}

	_, err = FixSystemTimezone("XX")
	if err == nil {
		t.Error("should fail for unknown country")
	}
}

func TestChromeSafetyFlags(t *testing.T) {
	profile := &BrowserProfile{
		Country:   "JP",
		Timezone:  "Asia/Tokyo",
		Language:  "ja",
		ProxyAddr: "127.0.0.1:1080",
	}

	flags := ChromeSafetyFlags(profile)

	// Check critical flags are present
	hasWebRTC := false
	hasTimezone := false
	hasLang := false
	hasProxy := false

	for _, f := range flags {
		if f == "--webrtc-ip-handling-policy=disable_non_proxied_udp" {
			hasWebRTC = true
		}
		if f == "--timezone=Asia/Tokyo" {
			hasTimezone = true
		}
		if f == "--lang=ja" {
			hasLang = true
		}
		if f == "--proxy-server=socks5://127.0.0.1:1080" {
			hasProxy = true
		}
	}

	if !hasWebRTC {
		t.Error("missing WebRTC disable flag")
	}
	if !hasTimezone {
		t.Error("missing timezone flag")
	}
	if !hasLang {
		t.Error("missing language flag")
	}
	if !hasProxy {
		t.Error("missing proxy flag")
	}
}
