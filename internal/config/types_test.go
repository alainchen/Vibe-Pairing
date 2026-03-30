package config

import (
	"strings"
	"testing"
)

func TestEncodeDecodeVideLink(t *testing.T) {
	original := &VideLink{
		Server:      "203.0.113.50",
		Port:        443,
		Password:    "super-secret-password",
		Protocol:    "hysteria2",
		SNI:         "www.microsoft.com",
		Insecure:    true,
		PortHopping: "20000-40000",
	}

	// Encode
	code, err := EncodeVideLink(original)
	if err != nil {
		t.Fatalf("EncodeVideLink failed: %v", err)
	}

	t.Run("has_vide_prefix", func(t *testing.T) {
		if !strings.HasPrefix(code, "vide://") {
			t.Errorf("VideLink code should start with 'vide://', got: %s", code[:10])
		}
	})

	// Decode
	decoded, err := DecodeVideLink(code)
	if err != nil {
		t.Fatalf("DecodeVideLink failed: %v", err)
	}

	t.Run("server_matches", func(t *testing.T) {
		if decoded.Server != original.Server {
			t.Errorf("Server: got %s, want %s", decoded.Server, original.Server)
		}
	})

	t.Run("port_matches", func(t *testing.T) {
		if decoded.Port != original.Port {
			t.Errorf("Port: got %d, want %d", decoded.Port, original.Port)
		}
	})

	t.Run("password_matches", func(t *testing.T) {
		if decoded.Password != original.Password {
			t.Errorf("Password: got %s, want %s", decoded.Password, original.Password)
		}
	})

	t.Run("protocol_matches", func(t *testing.T) {
		if decoded.Protocol != original.Protocol {
			t.Errorf("Protocol: got %s, want %s", decoded.Protocol, original.Protocol)
		}
	})

	t.Run("sni_matches", func(t *testing.T) {
		if decoded.SNI != original.SNI {
			t.Errorf("SNI: got %s, want %s", decoded.SNI, original.SNI)
		}
	})

	t.Run("port_hopping_matches", func(t *testing.T) {
		if decoded.PortHopping != original.PortHopping {
			t.Errorf("PortHopping: got %s, want %s", decoded.PortHopping, original.PortHopping)
		}
	})
}

func TestDecodeVideLink_InvalidPrefix(t *testing.T) {
	_, err := DecodeVideLink("http://invalid")
	if err == nil {
		t.Error("should fail for invalid prefix")
	}
}

func TestDecodeVideLink_InvalidBase64(t *testing.T) {
	_, err := DecodeVideLink("vide://not-valid-base64!!!")
	if err == nil {
		t.Error("should fail for invalid base64")
	}
}

func TestDecodeVideLink_TamperedData(t *testing.T) {
	original := &VideLink{
		Server:   "1.2.3.4",
		Port:     443,
		Password: "test",
		Protocol: "hysteria2",
	}

	code, _ := EncodeVideLink(original)

	// Tamper with the data
	tampered := code[:len(code)-5] + "XXXXX"

	_, err := DecodeVideLink(tampered)
	if err == nil {
		t.Error("should fail for tampered data (AES-GCM integrity check)")
	}
}

func TestEncodeVideLink_Uniqueness(t *testing.T) {
	link := &VideLink{
		Server:   "1.2.3.4",
		Port:     443,
		Password: "test",
		Protocol: "hysteria2",
	}

	code1, _ := EncodeVideLink(link)
	code2, _ := EncodeVideLink(link)

	// Each encoding should produce different output (random nonce)
	if code1 == code2 {
		t.Error("two encodings of the same link should differ (random nonce)")
	}
}

func TestDefaultUserConfig(t *testing.T) {
	cfg := DefaultUserConfig()

	t.Run("protocol_is_hysteria2", func(t *testing.T) {
		if cfg.PrivateNode.Protocol != "hysteria2" {
			t.Errorf("default protocol should be hysteria2, got: %s", cfg.PrivateNode.Protocol)
		}
	})

	t.Run("fakeip_enabled", func(t *testing.T) {
		if !cfg.DNS.FakeIP {
			t.Error("Fake-IP should be enabled by default")
		}
	})

	t.Run("ipv6_blocked", func(t *testing.T) {
		if !cfg.Routing.BlockIPv6 {
			t.Error("IPv6 should be blocked by default")
		}
	})

	t.Run("auto_mtu", func(t *testing.T) {
		if !cfg.TUN.AutoMTU {
			t.Error("AutoMTU should be enabled by default")
		}
	})
}
