package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/AlainChen/vibe-pairing/internal/config"
	"github.com/AlainChen/vibe-pairing/internal/probe"
	vibrt "github.com/AlainChen/vibe-pairing/internal/runtime"
	"github.com/AlainChen/vibe-pairing/internal/security"
	vibeServer "github.com/AlainChen/vibe-pairing/internal/server"

	"gopkg.in/yaml.v3"
)

const version = "0.5.0-dev"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "generate":
		cmdGenerate()
	case "probe":
		cmdProbe()
	case "link":
		cmdLink()
	case "check":
		cmdCheck()
	case "health":
		cmdHealth()
	case "browser":
		cmdBrowser()
	case "fix-tz":
		cmdFixTimezone()
	case "run":
		cmdRun()
	case "launch":
		cmdLaunch()
	case "api":
		vibrt.RunAPIServer()
	case "server":
		cmdServerDeploy()
	case "version":
		fmt.Printf("vibe-pairing v%s\n", version)
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`Vibe-Pairing - Nested Proxy Tunneling Solution

Usage:
  vibe <command> [arguments]

Commands:
  generate    Generate proxy configuration from a YAML config file
  probe       Detect network environment (MTU, outbound IP)
  link        Encode/decode VideLink share codes
  check       Pre-flight security audit (IP type, DNS, WebRTC, timezone)
  health      Check remote node online status
  browser     Launch anti-fingerprint Chrome session
  fix-tz      Align system timezone with IP geolocation
  run         Start sing-box tunnel (auto-downloads sing-box)
  launch      One-click: tunnel -> audit -> fix -> launch app
  api         Start JSON-RPC server for GUI (stdin/stdout)
  server      Deploy Hysteria2 server (docker or native)
  version     Print version information
  help        Show this help message

Generate Flags:
  --config, -c   Path to user config YAML (default: configs/example.yaml)
  --output, -o   Output file path (default: stdout)
  --format, -f   Output format: "singbox" (default) or "clash"
  --merge, -m    Merge into existing Clash config file (clash mode only)

Examples:
  vibe generate --config configs/example.yaml
  vibe generate --config configs/example.yaml --format clash
  vibe generate -c config.yaml -f clash --merge ~/.config/clash/config.yaml
  vibe generate -c config.yaml -o singbox.json
  vibe probe
  vibe probe --target 8.8.8.8
  vibe link encode --server 1.2.3.4 --port 443 --password secret
  vibe link decode vibe://...`)
}

func cmdGenerate() {
	configPath := "configs/example.yaml"
	outputPath := ""
	format := "singbox"
	mergePath := ""

	args := os.Args[2:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--config", "-c":
			if i+1 < len(args) { configPath = args[i+1]; i++ }
		case "--output", "-o":
			if i+1 < len(args) { outputPath = args[i+1]; i++ }
		case "--format", "-f":
			if i+1 < len(args) { format = args[i+1]; i++ }
		case "--merge", "-m":
			if i+1 < len(args) { mergePath = args[i+1]; i++ }
		}
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading config: %v\n", err)
		os.Exit(1)
	}

	var userCfg config.UserConfig
	if err := yaml.Unmarshal(data, &userCfg); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing config: %v\n", err)
		os.Exit(1)
	}

	switch format {
	case "clash":
		if mergePath != "" {
			existingData, err := os.ReadFile(mergePath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error reading merge file: %v\n", err)
				os.Exit(1)
			}
			merged, err := config.MergeIntoClashConfig(existingData, &userCfg)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error merging: %v\n", err)
				os.Exit(1)
			}
			writeOutput(merged, outputPath)
		} else {
			clashYAML, err := config.GenerateClashYAML(&userCfg)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error generating Clash: %v\n", err)
				os.Exit(1)
			}
			writeOutput(clashYAML, outputPath)
		}
	default:
		jsonBytes, err := config.GenerateJSON(&userCfg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error generating config: %v\n", err)
			os.Exit(1)
		}
		writeOutput(jsonBytes, outputPath)
	}
}


func writeOutput(data []byte, outputPath string) {
	if outputPath == "" {
		fmt.Println(string(data))
		return
	}
	if err := os.WriteFile(outputPath, data, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing output: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Written to %s\n", outputPath)
}

func cmdProbe() {
	target := ""
	args := os.Args[2:]
	for i := 0; i < len(args); i++ {
		if args[i] == "--target" && i+1 < len(args) {
			target = args[i+1]
			i++
		}
	}

	if target == "" {
		target = "8.8.8.8"
	}

	fmt.Printf("Probing MTU to %s...\n", target)
	mtuResult, err := probe.DetectMTU(target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "MTU probe error: %v\n", err)
	} else {
		fmt.Printf("Outer MTU: %d\nInner MTU: %d\n", mtuResult.OuterMTU, mtuResult.InnerMTU)
	}

	fmt.Println("\nDetecting outbound IP...")
	info, err := probe.DetectOutbound()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	} else {
		fmt.Printf("IP: %s\nOrg: %s\nCountry: %s\nCity: %s\n",
			info.IP, info.Org, info.Country, info.City)
	}
}


func cmdLink() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: vibe link <encode|decode> ...")
		os.Exit(1)
	}
	switch os.Args[2] {
	case "encode":
		cmdLinkEncode()
	case "decode":
		cmdLinkDecode()
	default:
		fmt.Fprintf(os.Stderr, "Unknown link subcommand: %s\n", os.Args[2])
		os.Exit(1)
	}
}

func cmdLinkEncode() {
	link := config.VideLink{}
	args := os.Args[3:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--server":
			if i+1 < len(args) { link.Server = args[i+1]; i++ }
		case "--port":
			if i+1 < len(args) { fmt.Sscanf(args[i+1], "%d", &link.Port); i++ }
		case "--password":
			if i+1 < len(args) { link.Password = args[i+1]; i++ }
		case "--sni":
			if i+1 < len(args) { link.SNI = args[i+1]; i++ }
		}
	}

	if link.Server == "" || link.Port == 0 || link.Password == "" {
		fmt.Fprintln(os.Stderr, "Error: --server, --port, --password required")
		os.Exit(1)
	}

	if link.SNI == "" {
		link.SNI = "www.microsoft.com"
	}

	code, err := config.EncodeVideLink(&link)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("VideLink: %s\n", code)
}

func cmdLinkDecode() {
	if len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, "Usage: vibe link decode <code>")
		os.Exit(1)
	}

	code := os.Args[3]
	link, err := config.DecodeVideLink(code)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error decoding: %v\n", err)
		os.Exit(1)
	}

	data, _ := json.MarshalIndent(link, "", "  ")
	fmt.Println("Decoded VideLink:")
	fmt.Println(string(data))
}

// -- Phase 1.5 Commands --

func cmdCheck() {
	fmt.Println("Vibe-Pairing Pre-flight Check")
	fmt.Println("==================================")
	fmt.Println()

	result := security.RunFullAudit()

	icon := statusIcon(result.IPCheck.Pass)
	fmt.Printf("1. IP Type      %s %s (%s, %s)\n", icon, result.IPCheck.Type, result.IPCheck.ISP, result.IPCheck.City)
	if !result.IPCheck.Pass {
		fmt.Printf("   %s\n", result.IPCheck.Reason)
	}

	icon = statusIcon(result.DNSCheck.Pass)
	if result.DNSCheck.Pass {
		fmt.Printf("2. DNS Leak     %s Clean\n", icon)
	} else {
		fmt.Printf("2. DNS Leak     %s Leaked: %v\n", icon, result.DNSCheck.LeakedDNS)
		fmt.Printf("   %s\n", result.DNSCheck.Reason)
	}

	icon = "[OK]"
	if !result.WebRTCCheck.Pass {
		icon = "[WARN]"
	}
	if len(result.WebRTCCheck.BrowsersDetected) > 0 {
		fmt.Printf("3. WebRTC       %s %s\n", icon, result.WebRTCCheck.Warning)
		fmt.Printf("   Tip: %s\n", result.WebRTCCheck.Guidance)
	} else {
		fmt.Printf("3. WebRTC       %s No browsers detected\n", icon)
	}

	icon = statusIcon(result.TimezoneCheck.Pass)
	fmt.Printf("4. Timezone     %s System: %s | IP: %s\n", icon,
		result.TimezoneCheck.SystemTimezone, result.TimezoneCheck.IPCountry)
	if !result.TimezoneCheck.Pass {
		fmt.Printf("   %s\n", result.TimezoneCheck.Warning)
	}

	icon = statusIcon(result.IPv6Check.Pass)
	if result.IPv6Check.Pass {
		fmt.Printf("5. IPv6 Leak    %s Blocked\n", icon)
	} else {
		fmt.Printf("5. IPv6 Leak    %s %s\n", icon, result.IPv6Check.Reason)
	}

	fmt.Println()
	if result.Ready {
		fmt.Println("Result: [PASS] Ready")
	} else {
		fmt.Println("Result: [FAIL] NOT ready - fix failed checks above")
	}
}

func cmdHealth() {
	server := ""
	port := 443
	sni := "www.microsoft.com"
	configPath := "configs/example.yaml"

	args := os.Args[2:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--server", "-s":
			if i+1 < len(args) { server = args[i+1]; i++ }
		case "--port", "-p":
			if i+1 < len(args) { fmt.Sscanf(args[i+1], "%d", &port); i++ }
		case "--config", "-c":
			if i+1 < len(args) { configPath = args[i+1]; i++ }
		}
	}

	if server == "" {
		data, err := os.ReadFile(configPath)
		if err == nil {
			var cfg config.UserConfig
			if yaml.Unmarshal(data, &cfg) == nil && cfg.PrivateNode.Server != "" {
				server = cfg.PrivateNode.Server
				port = cfg.PrivateNode.Port
				if cfg.PrivateNode.SNI != "" {
					sni = cfg.PrivateNode.SNI
				}
			}
		}
	}

	if server == "" {
		fmt.Fprintln(os.Stderr, "Error: --server is required (or provide --config)")
		os.Exit(1)
	}

	fmt.Printf("Checking %s:%d ...\n", server, port)
	result := probe.CheckHealth(server, port, sni)

	switch result.Status {
	case probe.StatusOnline:
		fmt.Printf("[OK] Online (RTT: %dms)\n", result.RTT.Milliseconds())
	case probe.StatusDegraded:
		fmt.Printf("[WARN] Degraded (RTT: %dms)\n", result.RTT.Milliseconds())
	case probe.StatusOffline:
		fmt.Printf("[FAIL] Offline: %s\n", result.Error)
	}
}

func cmdBrowser() {
	country := ""
	proxyAddr := ""

	args := os.Args[2:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--country":
			if i+1 < len(args) { country = args[i+1]; i++ }
		case "--proxy":
			if i+1 < len(args) { proxyAddr = args[i+1]; i++ }
		case "--script":
			if country == "" { country = "JP" }
			profile := security.CountryToProfile(country)
			profile.ProxyAddr = proxyAddr
			outFile := "vibe-browser.bat"
			if runtime.GOOS != "windows" {
				outFile = "vibe-browser.sh"
			}
			if err := security.GenerateBrowserScript(profile, outFile); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("[OK] Browser script saved: %s\n", outFile)
			return
		}
	}

	if country == "" {
		country = "JP"
	}

	profile := security.CountryToProfile(country)
	profile.ProxyAddr = proxyAddr

	fmt.Println("Launching anti-fingerprint Chrome...")
	fmt.Printf("   WebRTC: DISABLED | TZ: %s | Lang: %s\n", profile.Timezone, profile.Language)

	if err := security.LaunchSafeBrowser(profile); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		fmt.Println("Tip: Install Chrome, or use 'vibe browser --script'")
		os.Exit(1)
	}
	fmt.Println("[OK] Browser launched.")
}

func cmdFixTimezone() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: vibe fix-tz <country-code>")
		fmt.Println("Example: vibe fix-tz JP")
		fmt.Println("\nSupported: JP, US, KR, SG, HK, TW, GB, DE, AU")
		os.Exit(1)
	}

	country := os.Args[2]
	cmd, err := security.FixSystemTimezone(country)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("To align timezone with %s, run:\n\n", country)
	fmt.Printf("   %s\n\n", cmd)

	if runtime.GOOS == "windows" {
		fmt.Print("Run now? (requires admin) [y/N]: ")
		var answer string
		fmt.Scanln(&answer)
		if answer == "y" || answer == "Y" {
			execCmd := exec.Command("powershell", "-Command", "Start-Process", "cmd", "-ArgumentList", fmt.Sprintf("'/c %s'", cmd), "-Verb", "RunAs")
			if err := execCmd.Run(); err != nil {
				fmt.Fprintf(os.Stderr, "Failed: %v\n", err)
				os.Exit(1)
			}
			fmt.Println("[OK] Timezone updated!")
		}
	}
}

func statusIcon(pass bool) string {
	if pass {
		return "[OK]"
	}
	return "[FAIL]"
}

// -- Phase 2 Commands --

func cmdRun() {
	configPath := "configs/example.yaml"
	modeOverride := ""

	args := os.Args[2:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--config", "-c":
			if i+1 < len(args) { configPath = args[i+1]; i++ }
		case "--mode", "-m":
			if i+1 < len(args) { modeOverride = args[i+1]; i++ }
		}
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading config: %v\n", err)
		os.Exit(1)
	}

	var userCfg config.UserConfig
	if err := yaml.Unmarshal(data, &userCfg); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing config: %v\n", err)
		os.Exit(1)
	}

	// CLI --mode flag overrides YAML config
	if modeOverride != "" {
		userCfg.TUN.Mode = modeOverride
	}

	tunnel := vibrt.NewTunnel()
	tunnel.OnStateChange = func(old, new vibrt.TunnelState) {
		fmt.Printf("Tunnel: %s -> %s\n", old, new)
	}

	mode := userCfg.TUN.Mode
	if mode == "" { mode = "tun" }

	fmt.Println("Starting Vibe-Pairing tunnel...")
	if mode == "proxy" {
		port := userCfg.TUN.ListenPort
		if port <= 0 { port = 7891 }
		fmt.Printf("Mode: proxy (SOCKS5+HTTP on 127.0.0.1:%d)\n", port)
		fmt.Println("Set HTTPS_PROXY=socks5://127.0.0.1:" + fmt.Sprint(port) + " in your AI IDE")
	} else {
		fmt.Println("Mode: TUN (system-wide, requires admin)")
	}

	if err := tunnel.Start(&userCfg); err != nil {
		fmt.Fprintf(os.Stderr, "Failed: %v\n", err)
		os.Exit(1)
	}

	status := tunnel.Status()
	fmt.Printf("[OK] Tunnel started (PID: %d)\n", status.PID)
	fmt.Println("   Press Ctrl+C to stop")

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	fmt.Println("\nShutting down tunnel...")
	tunnel.Stop()
	fmt.Println("[OK] Tunnel stopped.")
}

func cmdLaunch() {
	opts := vibrt.LaunchOptions{
		ConfigPath:      "configs/example.yaml",
		Country:         "",
		App:             "",
		AutoFixTimezone: false,
	}

	args := os.Args[2:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--config", "-c":
			if i+1 < len(args) { opts.ConfigPath = args[i+1]; i++ }
		case "--country":
			if i+1 < len(args) { opts.Country = args[i+1]; i++ }
		case "--app":
			if i+1 < len(args) { opts.App = args[i+1]; i++ }
		case "--fix-tz":
			opts.AutoFixTimezone = true
		case "--skip-health":
			opts.SkipHealthCheck = true
		}
	}

	fmt.Println("Vibe-Pairing One-Click Launch")
	fmt.Println("==================================")
	fmt.Println()

	tunnel := vibrt.NewTunnel()

	result := vibrt.LaunchPipeline(&opts, tunnel, func(step vibrt.LaunchStep) {
		icon := "..."
		switch step.Status {
		case "done":
			icon = "[OK]"
		case "failed":
			icon = "[FAIL]"
		case "skipped":
			icon = "[SKIP]"
		case "running":
			icon = "[..]"
		}
		msg := step.Name
		if step.Message != "" {
			msg += " - " + step.Message
		}
		fmt.Printf("  %s %s\n", icon, msg)
	})

	fmt.Println()
	if result.Success {
		fmt.Println("Launch complete!")
		fmt.Println("   Press Ctrl+C to disconnect")

		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh

		fmt.Println("\nShutting down...")
		tunnel.Stop()
	} else {
		fmt.Fprintf(os.Stderr, "Launch failed: %s\n", result.Error)
		tunnel.Stop()
		os.Exit(1)
	}
}

func cmdServerDeploy() {
	if len(os.Args) > 2 && os.Args[2] == "check" {
		cmdServerCheck()
		return
	}

	mode := "docker"
	port := 443
	password := ""
	domain := ""

	args := os.Args[2:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--mode":
			if i+1 < len(args) {
				mode = args[i+1]
				i++
			}
		case "--port":
			if i+1 < len(args) {
				fmt.Sscanf(args[i+1], "%d", &port)
				i++
			}
		case "--password":
			if i+1 < len(args) {
				password = args[i+1]
				i++
			}
		case "--domain":
			if i+1 < len(args) {
				domain = args[i+1]
				i++
			}
		}
	}

	opts := &vibeServer.DeployOptions{
		Mode:     mode,
		Port:     port,
		Password: password,
		Domain:   domain,
	}

	fmt.Println("Vibe-Pairing Server Deployment")
	fmt.Printf("Mode: %s | Port: %d\n\n", opts.Mode, opts.Port)

	result := vibeServer.Deploy(opts)
	if !result.Success {
		fmt.Fprintf(os.Stderr, "Deployment failed: %s\n", result.Error)
		os.Exit(1)
	}

	fmt.Println("\n========================================")
	fmt.Println("  Vibe-Pairing Server Ready!")
	fmt.Println("========================================")
	fmt.Printf("\nNetwork:\n")
	fmt.Printf("  Public IP:  %s\n", result.Server)
	fmt.Printf("  Local IP:   %s\n", result.LocalIP)
	fmt.Printf("  NAT Type:   %s\n", result.NATType)
	fmt.Printf("  Firewall:   %s\n", result.Firewall)
	fmt.Printf("\nServer:\n")
	fmt.Printf("  Port:     %d\n", result.Port)
	fmt.Printf("  Password: %s\n", result.Password)
	fmt.Printf("  SNI:      %s\n", result.SNI)
	fmt.Printf("\nClient config:\n")
	fmt.Printf("  private_node:\n")
	fmt.Printf("    server: \"%s\"\n", result.Server)
	fmt.Printf("    port: %d\n", result.Port)
	fmt.Printf("    password: \"%s\"\n", result.Password)
	fmt.Printf("    sni: \"%s\"\n", result.SNI)
}

func cmdServerCheck() {
	port := 443
	args := os.Args[3:]
	for i := 0; i < len(args); i++ {
		if args[i] == "--port" && i+1 < len(args) {
			fmt.Sscanf(args[i+1], "%d", &port)
			i++
		}
	}

	fmt.Println("Vibe-Pairing Server Network Check")
	fmt.Println("==================================")

	// Network environment
	result := vibeServer.CheckServerNetwork(port)
	data, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(data))
}


