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
	"net"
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
	Success    bool   `json:"success"`
	Server     string `json:"server"`
	Port       int    `json:"port"`
	Password   string `json:"password"`
	SNI        string `json:"sni"`
	Mode       string `json:"mode"`
	LocalIP    string `json:"local_ip,omitempty"`
	NATType    string `json:"nat_type,omitempty"`
	Firewall   string `json:"firewall,omitempty"`
	Error      string `json:"error,omitempty"`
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

	// Step 1: Network environment check
	publicIP := detectPublicIP()
	localIP := detectLocalIP()
	natType := "unknown"
	if publicIP != "" && localIP != "" {
		if publicIP == localIP {
			natType = "none (direct public IP)"
		} else if strings.HasPrefix(localIP, "100.") {
			natType = "carrier-grade NAT (CGNAT) - contact ISP for public IP"
		} else {
			natType = fmt.Sprintf("home-router (%s → %s) - port forwarding required", localIP, publicIP)
		}
	}

	// Step 2: Auto-open firewall
	fwResult := openFirewallPort(opts.Port)

	// Step 3: Generate Hysteria2 config
	if err := generateHysteriaConfig(installDir, opts); err != nil {
		return &DeployResult{Error: fmt.Sprintf("config generation failed: %v", err)}
	}

	// Step 4: Generate self-signed cert if no domain
	if opts.Domain == "" {
		if err := generateSelfSignedCert(installDir); err != nil {
			return &DeployResult{Error: fmt.Sprintf("cert generation failed: %v", err)}
		}
	}

	// Step 5: Deploy based on mode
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
		Server:   publicIP,
		Port:     opts.Port,
		Password: opts.Password,
		SNI:      "www.microsoft.com",
		Mode:     opts.Mode,
		LocalIP:  localIP,
		NATType:  natType,
		Firewall: fwResult,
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
	cmd := exec.Command("curl", "-s", "--max-time", "5", "https://api.ipify.org")
	output, err := cmd.Output()
	if err != nil {
		return "<your-server-ip>"
	}
	return strings.TrimSpace(string(output))
}

func detectLocalIP() string {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return ""
	}
	defer conn.Close()
	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP.String()
}

func openFirewallPort(port int) string {
	switch runtime.GOOS {
	case "windows":
		ruleName := fmt.Sprintf("Vibe-Pairing Hysteria2 %d", port)
		// UDP rule
		cmd := exec.Command("netsh", "advfirewall", "firewall", "add", "rule",
			"name="+ruleName+" UDP",
			"dir=in", "action=allow", "protocol=UDP",
			fmt.Sprintf("localport=%d", port))
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Sprintf("firewall UDP failed: %s", strings.TrimSpace(string(out)))
		}
		// TCP rule
		cmd2 := exec.Command("netsh", "advfirewall", "firewall", "add", "rule",
			"name="+ruleName+" TCP",
			"dir=in", "action=allow", "protocol=TCP",
			fmt.Sprintf("localport=%d", port))
		if out, err := cmd2.CombinedOutput(); err != nil {
			return fmt.Sprintf("firewall TCP failed: %s", strings.TrimSpace(string(out)))
		}
		return fmt.Sprintf("opened port %d (UDP+TCP) via netsh", port)

	case "linux":
		// Try firewalld first, then iptables
		cmd := exec.Command("firewall-cmd", "--add-port", fmt.Sprintf("%d/udp", port), "--permanent")
		if out, err := cmd.CombinedOutput(); err == nil {
			exec.Command("firewall-cmd", "--add-port", fmt.Sprintf("%d/tcp", port), "--permanent").Run()
			exec.Command("firewall-cmd", "--reload").Run()
			return fmt.Sprintf("opened port %d via firewalld: %s", port, strings.TrimSpace(string(out)))
		}
		// Fallback to iptables
		cmd2 := exec.Command("iptables", "-A", "INPUT", "-p", "udp", "--dport", fmt.Sprintf("%d", port), "-j", "ACCEPT")
		if out, err := cmd2.CombinedOutput(); err != nil {
			return fmt.Sprintf("iptables failed: %s", strings.TrimSpace(string(out)))
		}
		exec.Command("iptables", "-A", "INPUT", "-p", "tcp", "--dport", fmt.Sprintf("%d", port), "-j", "ACCEPT").Run()
		return fmt.Sprintf("opened port %d via iptables", port)

	default:
		return "firewall auto-config not supported on " + runtime.GOOS
	}
}

// ServerNetworkResult describes the server's network environment.
type ServerNetworkResult struct {
	PublicIP      string   `json:"public_ip"`
	LocalIP       string   `json:"local_ip"`
	BehindNAT     bool     `json:"behind_nat"`
	NATType       string   `json:"nat_type"`
	UDPBindable   bool     `json:"udp_bindable"`
	STUNMappedIP  string   `json:"stun_mapped_ip"`
	STUNMappedPort int     `json:"stun_mapped_port"`
	STUNResult    string   `json:"stun_result"`
	PortForwardOK bool     `json:"port_forward_ok"`
	UPnPResult    string   `json:"upnp_result"`
	Firewall      string   `json:"firewall"`
	Suggestions   []string `json:"suggestions"`
}

// CheckServerNetwork performs a comprehensive server network check.
func CheckServerNetwork(port int) *ServerNetworkResult {
	result := &ServerNetworkResult{NATType: "unknown"}

	// 1. Public IP
	result.PublicIP = detectPublicIP()

	// 2. Local IP
	result.LocalIP = detectLocalIP()

	// 3. NAT detection
	if result.PublicIP != "" && result.LocalIP != "" {
		if result.PublicIP == result.LocalIP {
			result.BehindNAT = false
			result.NATType = "none (direct public IP)"
			result.Suggestions = append(result.Suggestions, "Direct public IP - ideal for server deployment")
		} else if strings.HasPrefix(result.LocalIP, "100.") {
			result.BehindNAT = true
			result.NATType = "carrier-grade NAT (CGNAT)"
			result.Suggestions = append(result.Suggestions,
				"CGNAT detected - cannot host server without ISP providing public IP",
				"Contact ISP to request a static public IP",
				"Alternative: use a cloud VPS instead of home PC")
		} else {
			result.BehindNAT = true
			result.NATType = fmt.Sprintf("home-router (%s → %s)", result.LocalIP, result.PublicIP)
			result.Suggestions = append(result.Suggestions,
				fmt.Sprintf("Port forward UDP+TCP %d from router to %s", port, result.LocalIP),
				"Or enable UPnP on router for automatic mapping")
		}
	}

	// 4. UDP port bind test
	udpAddr, err := net.ResolveUDPAddr("udp", fmt.Sprintf(":%d", port))
	if err == nil {
		listener, err := net.ListenUDP("udp", udpAddr)
		if err == nil {
			listener.Close()
			result.UDPBindable = true
		} else {
			result.Suggestions = append(result.Suggestions,
				fmt.Sprintf("UDP port %d is in use or blocked: %v", port, err))
		}
	}

	// 5. STUN self-test: verify external reachability from this port
	mappedIP, mappedPort, stunErr := stunSelfTest(port)
	if stunErr != nil {
		result.STUNResult = fmt.Sprintf("STUN failed: %v", stunErr)
		result.Suggestions = append(result.Suggestions,
			"STUN test failed - UDP may be blocked outbound")
	} else {
		result.STUNMappedIP = mappedIP
		result.STUNMappedPort = mappedPort
		result.STUNResult = fmt.Sprintf("Mapped to %s:%d", mappedIP, mappedPort)

		// Verify port forwarding
		if mappedPort == port {
			result.PortForwardOK = true
			result.Suggestions = append(result.Suggestions,
				fmt.Sprintf("✅ Port mapping verified: external %s:%d maps correctly", mappedIP, mappedPort))
		} else {
			result.Suggestions = append(result.Suggestions,
				fmt.Sprintf("⚠️ Port mismatch: you listen on %d but external sees %d (symmetric NAT or wrong mapping)", port, mappedPort))
		}

		if result.PublicIP != "" && mappedIP != result.PublicIP {
			result.Suggestions = append(result.Suggestions,
				fmt.Sprintf("⚠️ IP mismatch: public IP is %s but STUN sees %s (multi-layer NAT?)", result.PublicIP, mappedIP))
		}
	}

	// 6. Try UPnP automatic port mapping
	if result.BehindNAT && !result.PortForwardOK {
		result.UPnPResult = tryUPnPMapping(port)
		if strings.Contains(result.UPnPResult, "success") {
			result.Suggestions = append(result.Suggestions,
				"UPnP port mapping succeeded - router automatically configured!")
		}
	}

	// 7. Auto-open firewall
	result.Firewall = openFirewallPort(port)

	return result
}

// tryUPnPMapping attempts to add a UPnP port mapping on the router.
func tryUPnPMapping(port int) string {
	localIP := detectLocalIP()
	if localIP == "" {
		return "skip: cannot detect local IP"
	}

	portStr := fmt.Sprintf("%d", port)

	// Try upnpc (miniupnpc) if available
	// UDP mapping
	cmd := exec.Command("upnpc", "-a", localIP, portStr, portStr, "UDP")
	out, err := cmd.CombinedOutput()
	if err != nil {
		// Try alternative command name
		cmd2 := exec.Command("miniupnpc", "-a", localIP, portStr, portStr, "UDP")
		out2, err2 := cmd2.CombinedOutput()
		if err2 != nil {
			return fmt.Sprintf("UPnP not available (install miniupnpc for auto-mapping): %s", strings.TrimSpace(string(out)))
		}
		out = out2
	}

	// TCP mapping
	exec.Command("upnpc", "-a", localIP, portStr, portStr, "TCP").Run()

	return fmt.Sprintf("success: UDP+TCP %d → %s:%d via UPnP: %s", port, localIP, port, strings.TrimSpace(string(out)))
}

// stunSelfTest sends a STUN Binding Request from the specified local port
// to a public STUN server and returns the mapped external IP:port.
// This verifies that UDP can leave and that port mapping is correct.
func stunSelfTest(port int) (string, int, error) {
	stunServers := []string{
		"stun.l.google.com:19302",
		"stun.cloudflare.com:3478",
		"stun.stunprotocol.org:3478",
	}

	// Bind to our server port
	localAddr, err := net.ResolveUDPAddr("udp4", fmt.Sprintf(":%d", port))
	if err != nil {
		return "", 0, fmt.Errorf("resolve local addr: %v", err)
	}

	conn, err := net.ListenUDP("udp4", localAddr)
	if err != nil {
		return "", 0, fmt.Errorf("bind port %d: %v", port, err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(5 * time.Second))

	for _, stunServer := range stunServers {
		stunAddr, err := net.ResolveUDPAddr("udp4", stunServer)
		if err != nil {
			continue
		}

		// Build STUN Binding Request (RFC 5389)
		// Header: Type(2) + Length(2) + Magic Cookie(4) + Transaction ID(12) = 20 bytes
		req := make([]byte, 20)
		req[0] = 0x00 // Binding Request
		req[1] = 0x01
		req[2] = 0x00 // Length = 0
		req[3] = 0x00
		// Magic cookie: 0x2112A442
		req[4] = 0x21
		req[5] = 0x12
		req[6] = 0xA4
		req[7] = 0x42
		// Transaction ID: random 12 bytes
		txID := make([]byte, 12)
		rand.Read(txID)
		copy(req[8:], txID)

		_, err = conn.WriteTo(req, stunAddr)
		if err != nil {
			continue
		}

		// Read response
		buf := make([]byte, 256)
		n, _, err := conn.ReadFromUDP(buf)
		if err != nil {
			continue
		}

		// Parse STUN response
		if n < 20 {
			continue
		}

		// Check it's a Binding Response (0x0101)
		if buf[0] != 0x01 || buf[1] != 0x01 {
			continue
		}

		// Parse attributes looking for XOR-MAPPED-ADDRESS (0x0020) or MAPPED-ADDRESS (0x0001)
		ip, mappedPort, parseErr := parseSTUNResponse(buf[:n])
		if parseErr != nil {
			continue
		}

		return ip, mappedPort, nil
	}

	return "", 0, fmt.Errorf("all STUN servers failed")
}

// parseSTUNResponse extracts the mapped address from a STUN Binding Response.
func parseSTUNResponse(data []byte) (string, int, error) {
	if len(data) < 20 {
		return "", 0, fmt.Errorf("response too short")
	}

	// Magic cookie for XOR
	magicCookie := []byte{0x21, 0x12, 0xA4, 0x42}

	// Walk attributes starting at byte 20
	pos := 20
	for pos+4 <= len(data) {
		attrType := int(data[pos])<<8 | int(data[pos+1])
		attrLen := int(data[pos+2])<<8 | int(data[pos+3])
		pos += 4

		if pos+attrLen > len(data) {
			break
		}

		if attrType == 0x0020 { // XOR-MAPPED-ADDRESS
			if attrLen >= 8 {
				family := data[pos+1]
				if family == 0x01 { // IPv4
					xPort := int(data[pos+2])<<8 | int(data[pos+3])
					mappedPort := xPort ^ 0x2112

					ip := make([]byte, 4)
					for i := 0; i < 4; i++ {
						ip[i] = data[pos+4+i] ^ magicCookie[i]
					}
					return fmt.Sprintf("%d.%d.%d.%d", ip[0], ip[1], ip[2], ip[3]), mappedPort, nil
				}
			}
		} else if attrType == 0x0001 { // MAPPED-ADDRESS (fallback)
			if attrLen >= 8 {
				family := data[pos+1]
				if family == 0x01 { // IPv4
					mappedPort := int(data[pos+2])<<8 | int(data[pos+3])
					ip := data[pos+4 : pos+8]
					return fmt.Sprintf("%d.%d.%d.%d", ip[0], ip[1], ip[2], ip[3]), mappedPort, nil
				}
			}
		}

		// Align to 4-byte boundary
		pos += attrLen
		if attrLen%4 != 0 {
			pos += 4 - (attrLen % 4)
		}
	}

	return "", 0, fmt.Errorf("no mapped address in STUN response")
}
