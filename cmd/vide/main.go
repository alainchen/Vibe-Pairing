package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/AlainChen/vide-pairing/internal/config"
	"github.com/AlainChen/vide-pairing/internal/probe"
	vidert "github.com/AlainChen/vide-pairing/internal/runtime"
	"github.com/AlainChen/vide-pairing/internal/security"

	"gopkg.in/yaml.v3"
)

const version = "0.3.0"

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
		vidert.RunAPIServer()
	case "version":
		fmt.Printf("vide-pairing v%s\n", version)
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`Vide-Pairing - Nested Proxy Tunneling Solution

Usage:
  vide <command> [arguments]

Commands:
  generate    Generate proxy configuration from a YAML config file
  probe       Detect network environment (MTU, outbound IP)
  link        Encode/decode VideLink share codes
  check       Pre-flight security audit (IP type, DNS, WebRTC, timezone)
  health      Check remote node online status
  browser     Launch anti-fingerprint Chrome session
  fix-tz      Align system timezone with IP geolocation
  run         Start sing-box tunnel (auto-downloads sing-box)
  launch      One-click: tunnel → audit → fix → launch app
  api         Start JSON-RPC server for GUI (stdin/stdout)
  version     Print version information
  help        Show this help message

Generate Flags:
  --config, -c   Path to user config YAML (default: configs/example.yaml)
  --output, -o   Output file path (default: stdout)
  --format, -f   Output format: "singbox" (default) or "clash"
  --merge, -m    Merge into existing Clash config file (clash mode only)

Examples:
  vide generate --config configs/example.yaml
  vide generate --config configs/example.yaml --format clash
  vide generate -c config.yaml -f clash --merge ~/.config/clash/config.yaml
  vide generate -c config.yaml -o singbox.json
  vide probe
  vide probe --target 8.8.8.8
  vide link encode --server 1.2.3.4 --port 443 --password secret
  vide link decode vide://...`)
}

func cmdGenerate() {
	configPath := "configs/example.yaml"
	outputPath := ""
	format := "singbox"
	mergePath := ""

	// Parse flags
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

	// Read user config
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

	var output []byte

	switch format {
	case "singbox":
		output, err = config.GenerateJSON(&userCfg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error generating sing-box config: %v\n", err)
			os.Exit(1)
		}
	case "clash":
		if mergePath != "" {
			// Merge mode: inject into existing Clash config
			existingData, readErr := os.ReadFile(mergePath)
			if readErr != nil {
				fmt.Fprintf(os.Stderr, "Error reading existing Clash config: %v\n", readErr)
				os.Exit(1)
			}
			output, err = config.MergeIntoClashConfig(existingData, &userCfg)
		} else {
			// Standalone snippet mode
			output, err = config.GenerateClashYAML(&userCfg)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error generating Clash config: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "Unknown format: %s (use 'singbox' or 'clash')\n", format)
		os.Exit(1)
	}

	// Output
	if outputPath != "" {
		if err := os.WriteFile(outputPath, output, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing output: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("✅ %s config written to: %s\n", format, outputPath)
	} else {
		fmt.Println(string(output))
	}
}

func cmdProbe() {
	target := ""

	args := os.Args[2:]
	for i := 0; i < len(args); i++ {
		if args[i] == "--target" || args[i] == "-t" {
			if i+1 < len(args) {
				target = args[i+1]
				i++
			}
		}
	}

	fmt.Println("🔍 Probing network environment...")
	fmt.Println()

	// Detect outbound IP
	fmt.Println("── Outbound IP ──")
	outbound, err := probe.DetectOutbound()
	if err != nil {
		fmt.Fprintf(os.Stderr, "  ⚠️  Failed: %v\n", err)
	} else {
		fmt.Printf("  Public IP:  %s\n", outbound.IP)
		fmt.Printf("  Local IP:   %s\n", outbound.LocalIP)
		if outbound.Country != "" {
			fmt.Printf("  Country:    %s\n", outbound.Country)
		}
		if outbound.Org != "" {
			fmt.Printf("  Org:        %s\n", outbound.Org)
		}
		if outbound.IsGateway {
			fmt.Println("  🏢 Detected: Corporate gateway/VPN")
		}
	}
	fmt.Println()

	// Detect MTU
	fmt.Println("── MTU Detection ──")
	mtuResult, err := probe.DetectMTU(target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "  ⚠️  Failed: %v\n", err)
	} else {
		fmt.Printf("  Outer MTU:     %d bytes\n", mtuResult.OuterMTU)
		fmt.Printf("  Inner MTU:     %d bytes (recommended for nested tunnel)\n", mtuResult.InnerMTU)
		fmt.Printf("  Overhead:      80 bytes (Hysteria2/QUIC headers)\n")
		fmt.Printf("  Probe target:  %s\n", mtuResult.Target)
	}
}

func cmdLink() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: vide link <encode|decode> [args]")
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
	link := config.VideLink{
		Protocol: "hysteria2",
		Port:     443,
		Insecure: true,
		SNI:      "www.microsoft.com",
	}

	args := os.Args[3:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--server":
			if i+1 < len(args) { link.Server = args[i+1]; i++ }
		case "--port":
			if i+1 < len(args) { fmt.Sscanf(args[i+1], "%d", &link.Port); i++ }
		case "--password":
			if i+1 < len(args) { link.Password = args[i+1]; i++ }
		case "--protocol":
			if i+1 < len(args) { link.Protocol = args[i+1]; i++ }
		case "--sni":
			if i+1 < len(args) { link.SNI = args[i+1]; i++ }
		}
	}

	if link.Server == "" {
		fmt.Fprintln(os.Stderr, "Error: --server is required")
		os.Exit(1)
	}

	code, err := config.EncodeVideLink(&link)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error encoding: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("🔗 VideLink code:")
	fmt.Println(code)
}

func cmdLinkDecode() {
	if len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, "Usage: vide link decode <vide://...>")
		os.Exit(1)
	}

	code := os.Args[3]
	link, err := config.DecodeVideLink(code)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error decoding: %v\n", err)
		os.Exit(1)
	}

	data, _ := json.MarshalIndent(link, "", "  ")
	fmt.Println("📋 Decoded VideLink:")
	fmt.Println(string(data))
}

// ── Phase 1.5 Commands ──

func cmdCheck() {
	fmt.Println("🛫 Vide-Pairing Pre-flight Check")
	fmt.Println("==================================")
	fmt.Println()

	result := security.RunFullAudit()

	// 1. IP Type
	icon := statusIcon(result.IPCheck.Pass)
	fmt.Printf("1. IP 类型      %s %s (%s, %s)\n", icon, result.IPCheck.Type, result.IPCheck.ISP, result.IPCheck.City)
	if !result.IPCheck.Pass {
		fmt.Printf("   %s\n", result.IPCheck.Reason)
	}

	// 2. DNS Leak
	icon = statusIcon(result.DNSCheck.Pass)
	if result.DNSCheck.Pass {
		fmt.Printf("2. DNS 泄露     %s Clean\n", icon)
	} else {
		fmt.Printf("2. DNS 泄露     %s Leaked: %v\n", icon, result.DNSCheck.LeakedDNS)
		fmt.Printf("   %s\n", result.DNSCheck.Reason)
	}

	// 3. WebRTC
	icon = "✅"
	if !result.WebRTCCheck.Pass {
		icon = "⚠️"
	}
	if len(result.WebRTCCheck.BrowsersDetected) > 0 {
		fmt.Printf("3. WebRTC       %s %s\n", icon, result.WebRTCCheck.Warning)
		fmt.Printf("   💡 %s\n", result.WebRTCCheck.Guidance)
	} else {
		fmt.Printf("3. WebRTC       %s No browsers detected\n", icon)
	}

	// 4. Timezone
	icon = statusIcon(result.TimezoneCheck.Pass)
	fmt.Printf("4. 时区匹配     %s System: %s ↔ IP: %s\n", icon,
		result.TimezoneCheck.SystemTimezone, result.TimezoneCheck.IPCountry)
	if !result.TimezoneCheck.Pass {
		fmt.Printf("   %s\n", result.TimezoneCheck.Warning)
	}

	// 5. IPv6
	icon = statusIcon(result.IPv6Check.Pass)
	if result.IPv6Check.Pass {
		fmt.Printf("5. IPv6 泄露    %s Blocked\n", icon)
	} else {
		fmt.Printf("5. IPv6 泄露    %s %s\n", icon, result.IPv6Check.Reason)
	}

	fmt.Println()
	if result.Ready {
		fmt.Println("结论: ✅ Ready for Claude Code")
	} else {
		fmt.Println("结论: ❌ NOT ready — fix failed checks above")
	}
}

func cmdHealth() {
	server := ""
	port := 443
	sni := "www.microsoft.com"

	// Try to load from config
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

	// If no explicit server, try loading from config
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

	fmt.Printf("🔍 Checking %s:%d ...\n", server, port)
	result := probe.CheckHealth(server, port, sni)

	switch result.Status {
	case probe.StatusOnline:
		fmt.Printf("✅ Online (RTT: %dms)\n", result.RTT.Milliseconds())
	case probe.StatusDegraded:
		fmt.Printf("⚠️ Degraded (RTT: %dms — high latency)\n", result.RTT.Milliseconds())
	case probe.StatusOffline:
		fmt.Printf("❌ Offline: %s\n", result.Error)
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
			// Generate a .bat script instead of launching
			if country == "" { country = "JP" }
			profile := security.CountryToProfile(country)
			profile.ProxyAddr = proxyAddr
			outFile := "vide-browser.bat"
			if runtime.GOOS != "windows" {
				outFile = "vide-browser.sh"
			}
			if err := security.GenerateBrowserScript(profile, outFile); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("✅ Browser script saved: %s\n", outFile)
			fmt.Println("   Double-click to launch a safe browser session.")
			return
		}
	}

	if country == "" {
		country = "JP" // Default for Japanese friend
	}

	profile := security.CountryToProfile(country)
	profile.ProxyAddr = proxyAddr

	fmt.Println("🌐 Launching anti-fingerprint Chrome...")
	fmt.Printf("   WebRTC: DISABLED | TZ: %s | Lang: %s\n", profile.Timezone, profile.Language)

	if err := security.LaunchSafeBrowser(profile); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		fmt.Println("💡 Tip: Install Google Chrome, or use 'vide browser --script' to generate a launch script")
		os.Exit(1)
	}

	fmt.Println("✅ Browser launched. Check browserleaks.com/webrtc for verification.")
}

func cmdFixTimezone() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: vide fix-tz <country-code>")
		fmt.Println("Example: vide fix-tz JP")
		fmt.Println("\nSupported: JP, US, KR, SG, HK, TW, GB, DE, AU")
		os.Exit(1)
	}

	country := os.Args[2]
	cmd, err := security.FixSystemTimezone(country)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("🕐 To align timezone with %s, run:\n\n", country)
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
			fmt.Println("✅ Timezone updated!")
		}
	}
}

func statusIcon(pass bool) string {
	if pass {
		return "✅"
	}
	return "❌"
}

// ── Phase 2 Commands ──

func cmdRun() {
	configPath := "configs/example.yaml"

	args := os.Args[2:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--config", "-c":
			if i+1 < len(args) { configPath = args[i+1]; i++ }
		}
	}

	// Load user config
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

	// Create and start tunnel
	tunnel := vidert.NewTunnel()
	tunnel.OnStateChange = func(old, new vidert.TunnelState) {
		fmt.Printf("🔄 Tunnel: %s → %s\n", old, new)
	}

	fmt.Println("🚀 Starting Vide-Pairing tunnel...")
	if err := tunnel.Start(&userCfg); err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed: %v\n", err)
		os.Exit(1)
	}

	status := tunnel.Status()
	fmt.Printf("✅ Tunnel started (PID: %d)\n", status.PID)
	fmt.Println("   Press Ctrl+C to stop")

	// Wait for interrupt
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	fmt.Println("\n🛑 Shutting down tunnel...")
	tunnel.Stop()
	fmt.Println("✅ Tunnel stopped.")
}

func cmdLaunch() {
	opts := vidert.LaunchOptions{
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

	fmt.Println("🚀 Vide-Pairing One-Click Launch")
	fmt.Println("==================================")
	fmt.Println()

	tunnel := vidert.NewTunnel()

	result := vidert.LaunchPipeline(&opts, tunnel, func(step vidert.LaunchStep) {
		icon := "⏳"
		switch step.Status {
		case "done":
			icon = "✅"
		case "failed":
			icon = "❌"
		case "skipped":
			icon = "⏭️"
		case "running":
			icon = "🔄"
		}
		msg := step.Name
		if step.Message != "" {
			msg += " — " + step.Message
		}
		fmt.Printf("  %s %s\n", icon, msg)
	})

	fmt.Println()
	if result.Success {
		fmt.Println("🎉 Launch complete!")
		fmt.Println("   Press Ctrl+C to disconnect")

		// Wait for interrupt
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh

		fmt.Println("\n🛑 Shutting down...")
		tunnel.Stop()
	} else {
		fmt.Fprintf(os.Stderr, "❌ Launch failed: %s\n", result.Error)
		tunnel.Stop()
		os.Exit(1)
	}
}
