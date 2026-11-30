// Package runtime manages the sing-box process lifecycle and provides
// GUI-friendly APIs for tunnel management.
//
// All public functions return JSON-serializable structs, designed to be
// called from Tauri (Phase 3) via stdin/stdout IPC or FFI.
package runtime

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/alainchen/vibe-pairing/internal/sysutil"
)

const (
	// SingBoxVersion is the target sing-box version to download.
	SingBoxVersion = "1.13.4"

	// BinDir stores sing-box binary under user home.
	BinDir = ".vibe-pairing/bin"
)

// BinaryStatus reports the state of the sing-box binary.
type BinaryStatus struct {
	Installed bool   `json:"installed"`
	Path      string `json:"path"`
	Version   string `json:"version,omitempty"`
	Error     string `json:"error,omitempty"`
}

// EnsureSingBox checks if sing-box is installed, downloads if missing.
// GUI: Use this to show a "Downloading sing-box..." progress indicator.
func EnsureSingBox() *BinaryStatus {
	status := &BinaryStatus{}

	binPath := getSingBoxPath()
	status.Path = binPath

	// Check if already exists
	if _, err := os.Stat(binPath); err == nil {
		status.Installed = true
		status.Version = getSingBoxVersion(binPath)
		return status
	}

	// Download
	if err := downloadSingBox(binPath); err != nil {
		status.Error = fmt.Sprintf("download failed: %v", err)
		return status
	}

	status.Installed = true
	status.Version = getSingBoxVersion(binPath)
	return status
}

// getSingBoxPath returns the expected sing-box binary location.
func getSingBoxPath() string {
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, BinDir)
	os.MkdirAll(dir, 0755)

	if runtime.GOOS == "windows" {
		return filepath.Join(dir, "sing-box.exe")
	}
	return filepath.Join(dir, "sing-box")
}

// getSingBoxVersion runs sing-box version to get the installed version.
func getSingBoxVersion(binPath string) string {
	cmd := exec.Command(binPath, "version")
	sysutil.HideCmdWindow(cmd)
	output, err := cmd.Output()
	if err != nil {
		return "unknown"
	}
	lines := strings.Split(string(output), "\n")
	if len(lines) > 0 {
		return strings.TrimSpace(lines[0])
	}
	return "unknown"
}

// downloadSingBox fetches the sing-box binary from GitHub Releases.
func downloadSingBox(targetPath string) error {
	// Determine platform
	goos := runtime.GOOS
	goarch := runtime.GOARCH

	// Map platform names to release naming
	platformMap := map[string]string{
		"windows": "windows",
		"linux":   "linux",
		"darwin":  "darwin",
	}

	archMap := map[string]string{
		"amd64": "amd64",
		"arm64": "arm64",
	}

	platform, ok := platformMap[goos]
	if !ok {
		return fmt.Errorf("unsupported OS: %s", goos)
	}

	arch, ok := archMap[goarch]
	if !ok {
		return fmt.Errorf("unsupported architecture: %s", goarch)
	}

	// GitHub release URL pattern
	url := fmt.Sprintf(
		"https://github.com/SagerNet/sing-box/releases/download/v%s/sing-box-%s-%s-%s.tar.gz",
		SingBoxVersion, SingBoxVersion, platform, arch,
	)

	if goos == "windows" {
		url = fmt.Sprintf(
			"https://github.com/SagerNet/sing-box/releases/download/v%s/sing-box-%s-%s-%s.zip",
			SingBoxVersion, SingBoxVersion, platform, arch,
		)
	}

	fmt.Printf("📥 Downloading sing-box v%s for %s/%s...\n", SingBoxVersion, platform, arch)
	fmt.Printf("   URL: %s\n", url)

	// Download to temp file
	tmpFile, err := os.CreateTemp("", "singbox-download-*")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("download: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("download failed: HTTP %d", resp.StatusCode)
	}

	written, err := io.Copy(tmpFile, resp.Body)
	if err != nil {
		return fmt.Errorf("save download: %w", err)
	}
	tmpFile.Close()

	fmt.Printf("   Downloaded %.1f MB\n", float64(written)/1024/1024)

	// Extract binary
	if goos == "windows" {
		return extractZip(tmpFile.Name(), targetPath)
	}
	return extractTarGz(tmpFile.Name(), targetPath)
}

// extractZip extracts the sing-box binary from a zip archive.
func extractZip(zipPath, targetPath string) error {
	// Use PowerShell to extract on Windows
	extractDir, err := os.MkdirTemp("", "singbox-extract-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(extractDir)

	cmd := exec.Command("powershell", "-Command",
		fmt.Sprintf("Expand-Archive -Path '%s' -DestinationPath '%s' -Force", zipPath, extractDir))
	sysutil.HideCmdWindow(cmd)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("extract zip: %w", err)
	}

	// Find sing-box.exe in extracted directory
	var found string
	filepath.Walk(extractDir, func(path string, info os.FileInfo, err error) error {
		if err == nil && info.Name() == "sing-box.exe" {
			found = path
		}
		return nil
	})

	if found == "" {
		return fmt.Errorf("sing-box.exe not found in archive")
	}

	// Copy to target
	src, err := os.ReadFile(found)
	if err != nil {
		return err
	}
	return os.WriteFile(targetPath, src, 0755)
}

// extractTarGz extracts the sing-box binary from a tar.gz archive.
func extractTarGz(archivePath, targetPath string) error {
	extractDir, err := os.MkdirTemp("", "singbox-extract-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(extractDir)

	cmd := exec.Command("tar", "-xzf", archivePath, "-C", extractDir)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("extract tar.gz: %w", err)
	}

	// Find sing-box binary
	var found string
	filepath.Walk(extractDir, func(path string, info os.FileInfo, err error) error {
		if err == nil && info.Name() == "sing-box" && !info.IsDir() {
			found = path
		}
		return nil
	})

	if found == "" {
		return fmt.Errorf("sing-box not found in archive")
	}

	src, err := os.ReadFile(found)
	if err != nil {
		return err
	}
	return os.WriteFile(targetPath, src, 0755)
}

// ToJSON is a helper to serialize any struct to pretty JSON.
func ToJSON(v interface{}) string {
	data, _ := json.MarshalIndent(v, "", "  ")
	return string(data)
}
