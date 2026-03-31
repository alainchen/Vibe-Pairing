package server

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// DeployOptions configures server deployment.
type DeployOptions struct {
	Mode     string // "docker" or "native"
	Port     int
	Password string
	Domain   string // If set, use ACME TLS
}

// DeployResult is the result of a deployment.
type DeployResult struct {
	Success  bool   `json:"success"`
	Server   string `json:"server"`
	Port     int    `json:"port"`
	Password string `json:"password"`
	SNI      string `json:"sni"`
	Mode     string `json:"mode"`
	Error    string `json:"error,omitempty"`
}

// Deploy runs the full server deployment pipeline.
func Deploy(opts *DeployOptions) *DeployResult {
	if opts.Port <= 0 {
		opts.Port = 443
	}
	if opts.Password == "" {
		opts.Password = generatePassword(20)
	}
	if opts.Mode == "" {
		opts.Mode = "docker"
	}

	installDir := getInstallDir()
	os.MkdirAll(installDir, 0755)

	// Generate Hysteria2 config
	if err := generateHysteriaConfig(installDir, opts); err != nil {
		return &DeployResult{Error: fmt.Sprintf("config generation failed: %v", err)}
	}

	// Generate self-signed cert if no domain
	if opts.Domain == "" {
		if err := generateSelfSignedCert(installDir); err != nil {
			return &DeployResult{Error: fmt.Sprintf("cert generation failed: %v", err)}
		}
	}

	// Deploy based on mode
	var err error
	switch opts.Mode {
	case "docker":
		err = deployDocker(installDir, opts)
	case "native":
		err = deployNative(installDir, opts)
	default:
		return &DeployResult{Error: fmt.Sprintf("unknown mode: %s", opts.Mode)}
	}

	if err != nil {
		return &DeployResult{Error: err.Error()}
	}

	return &DeployResult{
		Success:  true,
		Server:   detectPublicIP(),
		Port:     opts.Port,
		Password: opts.Password,
		SNI:      "www.microsoft.com",
		Mode:     opts.Mode,
	}
}

func getInstallDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".vibe-pairing", "server")
}

func generatePassword(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		b[i] = charset[n.Int64()]
	}
	return string(b)
}

func generateHysteriaConfig(dir string, opts *DeployOptions) error {
	var config string
	if opts.Domain != "" {
		config = fmt.Sprintf(`listen: :%d

acme:
  domains:
    - %s
  email: admin@%s

auth:
  type: password
  password: %s

masquerade:
  type: proxy
  proxy:
    url: https://www.microsoft.com
    rewriteHost: true

bandwidth:
  up: 100 mbps
  down: 100 mbps
`, opts.Port, opts.Domain, opts.Domain, opts.Password)
	} else {
		config = fmt.Sprintf(`listen: :%d

tls:
  cert: %s
  key: %s

auth:
  type: password
  password: %s

masquerade:
  type: proxy
  proxy:
    url: https://www.microsoft.com
    rewriteHost: true

bandwidth:
  up: 100 mbps
  down: 100 mbps
`, opts.Port,
			filepath.Join(dir, "cert.pem"),
			filepath.Join(dir, "key.pem"),
			opts.Password)
	}
	return os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(config), 0644)
}

func generateSelfSignedCert(dir string) error {
	certPath := filepath.Join(dir, "cert.pem")
	keyPath := filepath.Join(dir, "key.pem")

	// Skip if already exists
	if _, err := os.Stat(certPath); err == nil {
		return nil
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return fmt.Errorf("generate key: %w", err)
	}

	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "www.microsoft.com"},
		NotBefore:    time.Now(),
		NotAfter:     time.Now().Add(10 * 365 * 24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}

	certDER, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		return fmt.Errorf("create cert: %w", err)
	}

	certFile, err := os.Create(certPath)
	if err != nil {
		return err
	}
	defer certFile.Close()
	pem.Encode(certFile, &pem.Block{Type: "CERTIFICATE", Bytes: certDER})

	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return err
	}
	keyFile, err := os.Create(keyPath)
	if err != nil {
		return err
	}
	defer keyFile.Close()
	pem.Encode(keyFile, &pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})

	return nil
}

func deployDocker(dir string, opts *DeployOptions) error {
	if _, err := exec.LookPath("docker"); err != nil {
		return fmt.Errorf("Docker not found. Install: https://docs.docker.com/get-docker/")
	}

	compose := `version: '3'
services:
  hysteria:
    image: tobyxdd/hysteria:v2
    container_name: vibe-pairing-server
    restart: always
    network_mode: host
    volumes:
      - ./config.yaml:/etc/hysteria/config.yaml
      - ./cert.pem:/etc/hysteria/cert.pem
      - ./key.pem:/etc/hysteria/key.pem
    command: ["server", "-c", "/etc/hysteria/config.yaml"]
`
	if err := os.WriteFile(filepath.Join(dir, "docker-compose.yml"), []byte(compose), 0644); err != nil {
		return err
	}

	// Stop existing
	exec.Command("docker", "compose", "-f", filepath.Join(dir, "docker-compose.yml"), "down").Run()

	// Start
	cmd := exec.Command("docker", "compose", "-f", filepath.Join(dir, "docker-compose.yml"), "up", "-d")
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("docker compose up failed: %s", string(output))
	}
	return nil
}

func deployNative(dir string, opts *DeployOptions) error {
	hyVersion := "2.6.1"
	platform := detectPlatform()
	if platform == "" {
		return fmt.Errorf("unsupported OS/arch: %s/%s", runtime.GOOS, runtime.GOARCH)
	}

	binPath := filepath.Join(dir, "hysteria")
	if runtime.GOOS == "windows" {
		binPath += ".exe"
	}

	// Download if not present
	if _, err := os.Stat(binPath); os.IsNotExist(err) {
		url := fmt.Sprintf("https://github.com/apernet/hysteria/releases/download/app/v%s/hysteria-%s", hyVersion, platform)
		fmt.Printf("Downloading Hysteria2 v%s for %s...\n", hyVersion, platform)
		cmd := exec.Command("curl", "-L", "-o", binPath, url)
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("download failed: %s", string(output))
		}
		os.Chmod(binPath, 0755)
	}

	// Start
	cfgPath := filepath.Join(dir, "config.yaml")
	cmd := exec.Command(binPath, "server", "-c", cfgPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Start()
}

func detectPlatform() string {
	switch runtime.GOOS {
	case "linux":
		switch runtime.GOARCH {
		case "amd64":
			return "linux-amd64"
		case "arm64":
			return "linux-arm64"
		}
	case "darwin":
		switch runtime.GOARCH {
		case "amd64":
			return "darwin-amd64"
		case "arm64":
			return "darwin-arm64"
		}
	case "windows":
		switch runtime.GOARCH {
		case "amd64":
			return "windows-amd64"
		case "arm64":
			return "windows-arm64"
		}
	}
	return ""
}

func detectPublicIP() string {
	cmd := exec.Command("curl", "-s", "https://api.ipify.org")
	output, err := cmd.Output()
	if err != nil {
		return "<your-server-ip>"
	}
	return strings.TrimSpace(string(output))
}
