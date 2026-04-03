package runtime

import (
	"os"
	"path/filepath"
	"testing"
)

// mockEnsureSingBox returns a fake "installed" status so tests never hit the network.
func mockEnsureSingBox() *BinaryStatus {
	return &BinaryStatus{
		Installed: true,
		Path:      "/fake/sing-box",
		Version:   "1.13.4-mock",
	}
}

func TestMain(m *testing.M) {
	// Override the global function to prevent real downloads in ALL tests.
	ensureSingBoxFunc = mockEnsureSingBox
	os.Exit(m.Run())
}

// TestLaunchPipeline_ConfigNotFound tests that the pipeline fails gracefully
// when the config file does not exist.
func TestLaunchPipeline_ConfigNotFound(t *testing.T) {
	tunnel := NewTunnel()
	opts := &LaunchOptions{
		ConfigPath: "/nonexistent/path/config.yaml",
	}

	var steps []LaunchStep
	result := LaunchPipeline(opts, tunnel, func(step LaunchStep) {
		steps = append(steps, step)
	})

	if result.Success {
		t.Error("Expected pipeline to fail with nonexistent config")
	}
	if result.Error == "" {
		t.Error("Expected error message")
	}
	if len(steps) == 0 {
		t.Error("Expected at least one step emitted")
	}
	if steps[0].Status != "failed" {
		t.Errorf("First step should be 'failed', got %s", steps[0].Status)
	}
}

// TestLaunchPipeline_EmptyServer tests that a config with missing server
// proceeds past Load Config but eventually fails at tunnel start.
func TestLaunchPipeline_EmptyServer(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "empty.yaml")
	// Valid YAML but no server configured
	os.WriteFile(cfgPath, []byte("routing:\n  default_action: proxy\n"), 0644)

	tunnel := NewTunnel()
	opts := &LaunchOptions{
		ConfigPath:      cfgPath,
		SkipHealthCheck: true,
	}

	var steps []LaunchStep
	result := LaunchPipeline(opts, tunnel, func(step LaunchStep) {
		steps = append(steps, step)
	})

	// Load Config should succeed
	found := false
	for _, s := range steps {
		if s.Name == "Load Config" && s.Status == "done" {
			found = true
		}
	}
	if !found {
		t.Error("Expected 'Load Config' step to succeed")
	}

	// Check sing-box step should succeed (mocked)
	sbFound := false
	for _, s := range steps {
		if s.Name == "Check sing-box" && s.Status == "done" {
			sbFound = true
		}
	}
	if !sbFound {
		t.Error("Expected 'Check sing-box' step to succeed (mocked)")
	}

	// Pipeline should have at least 3 steps (Load Config, Check sing-box, Start Tunnel)
	if len(steps) < 3 {
		t.Errorf("Expected at least 3 steps, got %d", len(steps))
	}
	_ = result // Result depends on whether sing-box binary actually exists at mock path
}

// TestLaunchPipeline_StepCallback verifies that the callback is invoked
// for each pipeline step with correct step names.
func TestLaunchPipeline_StepCallback(t *testing.T) {
	// Create a valid config that will pass config loading but fail at tunnel start
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "test.yaml")
	validYAML := `
private_node:
  server: "1.2.3.4"
  port: 443
  password: "test"
  protocol: "hysteria2"
routing:
  default_action: "proxy"
  block_ipv6: true
dns:
  fake_ip: true
tun:
  auto_mtu: true
`
	os.WriteFile(cfgPath, []byte(validYAML), 0644)

	tunnel := NewTunnel()
	opts := &LaunchOptions{
		ConfigPath:      cfgPath,
		SkipHealthCheck: true,
	}

	stepNames := []string{}
	LaunchPipeline(opts, tunnel, func(step LaunchStep) {
		stepNames = append(stepNames, step.Name)
	})

	// At minimum we should see "Load Config" and "Check sing-box"
	if len(stepNames) < 2 {
		t.Errorf("Expected at least 2 steps, got %d: %v", len(stepNames), stepNames)
	}
	if stepNames[0] != "Load Config" {
		t.Errorf("First step should be 'Load Config', got %s", stepNames[0])
	}
	// Check sing-box should come second
	if len(stepNames) >= 2 && stepNames[1] != "Check sing-box" {
		t.Errorf("Second step should be 'Check sing-box', got %s", stepNames[1])
	}
}
