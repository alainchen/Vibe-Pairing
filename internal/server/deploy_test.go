package server

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGeneratePassword(t *testing.T) {
	p1 := generatePassword(20)
	p2 := generatePassword(20)

	if len(p1) != 20 {
		t.Errorf("expected length 20, got %d", len(p1))
	}
	if p1 == p2 {
		t.Error("two generated passwords should not be identical")
	}

	// Verify charset
	for _, c := range p1 {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) {
			t.Errorf("unexpected character in password: %c", c)
		}
	}
}

func TestDetectPlatform(t *testing.T) {
	platform := detectPlatform()
	if platform == "" {
		t.Skip("unsupported platform for this test")
	}

	// Should contain OS name
	validPrefixes := []string{"linux-", "darwin-", "windows-"}
	found := false
	for _, prefix := range validPrefixes {
		if len(platform) > len(prefix) && platform[:len(prefix)] == prefix {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("unexpected platform string: %s", platform)
	}
}

func TestGenerateSelfSignedCert(t *testing.T) {
	tmpDir := t.TempDir()

	err := generateSelfSignedCert(tmpDir)
	if err != nil {
		t.Fatalf("generateSelfSignedCert failed: %v", err)
	}

	// Verify files exist
	certPath := filepath.Join(tmpDir, "cert.pem")
	keyPath := filepath.Join(tmpDir, "key.pem")

	certInfo, err := os.Stat(certPath)
	if err != nil {
		t.Fatalf("cert.pem not found: %v", err)
	}
	if certInfo.Size() == 0 {
		t.Error("cert.pem is empty")
	}

	keyInfo, err := os.Stat(keyPath)
	if err != nil {
		t.Fatalf("key.pem not found: %v", err)
	}
	if keyInfo.Size() == 0 {
		t.Error("key.pem is empty")
	}

	// Running again should skip (cert already exists)
	err = generateSelfSignedCert(tmpDir)
	if err != nil {
		t.Fatalf("second call should succeed (skip): %v", err)
	}
}

func TestGenerateHysteriaConfig(t *testing.T) {
	tmpDir := t.TempDir()

	// Self-signed mode
	opts := &DeployOptions{
		Port:     8443,
		Password: "test-password-123",
	}
	err := generateHysteriaConfig(tmpDir, opts)
	if err != nil {
		t.Fatalf("generateHysteriaConfig failed: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(tmpDir, "config.yaml"))
	if err != nil {
		t.Fatalf("config.yaml not found: %v", err)
	}

	content := string(data)
	if !contains(content, "listen: :8443") {
		t.Error("config should contain port 8443")
	}
	if !contains(content, "password: test-password-123") {
		t.Error("config should contain password")
	}
	if !contains(content, "cert.pem") {
		t.Error("self-signed config should reference cert.pem")
	}

	// ACME mode
	opts2 := &DeployOptions{
		Port:     443,
		Password: "acme-pass",
		Domain:   "example.com",
	}
	err = generateHysteriaConfig(tmpDir, opts2)
	if err != nil {
		t.Fatalf("generateHysteriaConfig ACME failed: %v", err)
	}

	data2, err := os.ReadFile(filepath.Join(tmpDir, "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	content2 := string(data2)
	if !contains(content2, "example.com") {
		t.Error("ACME config should contain domain")
	}
	if !contains(content2, "acme:") {
		t.Error("ACME config should have acme section")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
