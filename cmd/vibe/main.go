package main

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/alainchen/vibe-pairing/internal/config"
	"github.com/alainchen/vibe-pairing/internal/probe"
	vibrt "github.com/alainchen/vibe-pairing/internal/runtime"
	"github.com/alainchen/vibe-pairing/internal/security"
	vibeServer "github.com/alainchen/vibe-pairing/internal/server"

	"golang.org/x/net/proxy"
	"gopkg.in/yaml.v3"
)

var Version = "dev"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "generate":
		cmdGenerate()
	case "probe":
		if len(os.Args) > 2 {
			switch os.Args[2] {
			case "ai":
				cmdProbeAI()
			case "matrix":
				cmdProbeMatrix()
			case "audit":
				cmdProbeAudit()
			default:
				cmdProbe()
			}
		} else {
			cmdProbe()
		}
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
	case "groups":
		cmdGroups()
	case "clash":
		cmdClash()
	case "run":
		cmdRun()
	case "launch":
		cmdLaunch()
	case "api":
		vibrt.RunAPIServer()
	case "server":
		cmdServerDeploy()
	case "version":
		fmt.Printf("vibe-pairing v%s\n", Version)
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
  groups      List and manage proxy groups (Claude Only / AI Services / Global Services)
  probe       Detect network environment (MTU, outbound IP)
  link        Encode/decode VideLink share codes
  check       Pre-flight security audit (IP type, DNS, WebRTC, timezone)
  health      Check remote node online status
  browser     Launch anti-fingerprint Chrome session
  fix-tz      Align system timezone with IP geolocation
  clash       Clash Verge integration (inject/remove/status/generate)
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
  vibe groups                              # list proxy groups
  vibe groups --config my-config.yaml      # list from specific config
  vibe probe
  vibe probe --target 8.8.8.8
  vibe probe ai                            # test AI services directly
  vibe probe ai --via-tunnel               # test through SOCKS5 :7891
  vibe probe matrix                        # probe all Clash/Mihomo relay x protocol paths
  vibe probe audit                         # verify AI/OAuth exit IP consistency & dual-exit split
  vibe clash status                          # check Clash Verge integration
  vibe clash inject                          # inject VP into Clash Verge
  vibe clash remove                          # remove VP from Clash Verge
  vibe clash generate -o vibe-clash.yaml     # standalone Clash config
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

// cmdProbeAI tests AI service domains directly and/or via the SOCKS5 tunnel.
//
// Usage:
//
//	vibe probe ai                    # direct connectivity test only
//	vibe probe ai --via-tunnel       # via SOCKS5 127.0.0.1:7891 only
//	vibe probe ai --both             # side-by-side: direct vs tunnel (recommended)
//	vibe probe ai --proxy host:port  # custom SOCKS5 address (implies --via-tunnel)
//
// Safety: HTTPS GET only — no auth, no API keys. Cannot trigger rate limits or bans.
func cmdProbeAI() {
	viaTunnel := false
	bothModes := false
	proxyAddr := ""

	args := os.Args[3:] // skip "vibe probe ai"
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--via-tunnel", "-t":
			viaTunnel = true
		case "--both", "-b":
			bothModes = true
		case "--proxy":
			if i+1 < len(args) {
				proxyAddr = args[i+1]
				viaTunnel = true
				i++
			}
		}
	}

	if proxyAddr == "" {
		if rtInfo, err := probe.DiscoverClashRuntime(); err == nil && rtInfo.MixedPort > 0 {
			proxyAddr = rtInfo.ProxyAddr()
		} else {
			proxyAddr = "127.0.0.1:7891"
		}
	}

	type aiTarget struct{ Domain, Label string }
	targets := []aiTarget{
		{"anthropic.com", "Claude (Anthropic)"},
		{"claude.ai", "Claude.ai (Web / OAuth)"},
		{"openai.com", "OpenAI API"},
		{"chatgpt.com", "ChatGPT (OpenAI)"},
		{"grok.com", "Grok (xAI)"},
		{"x.ai", "xAI API"},
		{"cursor.com", "Cursor IDE"},
		{"antigravity.google", "Google Antigravity"},
		{"gemini.google.com", "Google Gemini"},
		{"aistudio.google.com", "Google AI Studio"},
		{"generativelanguage.googleapis.com", "Gemini API"},
		{"api.github.com", "GitHub Copilot"},
	}

	type result struct {
		ok      bool
		latency time.Duration
		errMsg  string
	}

	runTest := func(useTunnel bool) []result {
		var dialFn func(network, addr string) (net.Conn, error)
		if useTunnel {
			d, err := proxy.SOCKS5("tcp", proxyAddr, nil, proxy.Direct)
			if err != nil {
				fmt.Fprintf(os.Stderr, "[FAIL] Cannot create SOCKS5 dialer: %v\n", err)
				os.Exit(1)
			}
			dialFn = d.Dial
		}
		client := &http.Client{
			Transport: &http.Transport{
				Dial:            dialFn,
				TLSClientConfig: &tls.Config{InsecureSkipVerify: false},
			},
			Timeout: 8 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
		results := make([]result, len(targets))
		var wg sync.WaitGroup
		for i, t := range targets {
			wg.Add(1)
			go func(idx int, tgt aiTarget) {
				defer wg.Done()
				start := time.Now()
				resp, err := client.Get("https://" + tgt.Domain)
				lat := time.Since(start)
				if err != nil {
					results[idx] = result{ok: false, latency: lat, errMsg: err.Error()}
					return
				}
				resp.Body.Close()
				results[idx] = result{ok: true, latency: lat}
			}(i, t)
		}
		wg.Wait()
		return results
	}

	if bothModes {
		// Side-by-side: run both concurrently
		fmt.Printf("Vibe-Pairing — AI Services Reachability Test (Direct vs Tunnel)\n")
		fmt.Printf("Proxy: SOCKS5 %s\n", proxyAddr)
		fmt.Println("══════════════════════════════════════════════════════════════════")
		fmt.Printf("  %-38s  %-14s  %-14s  %s\n", "Service", "Direct", "Via Tunnel", "Status")
		fmt.Println("  ──────────────────────────────────────────────────────────────")

		var directResults, tunnelResults []result
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); directResults = runTest(false) }()
		go func() { defer wg.Done(); tunnelResults = runTest(true) }()
		wg.Wait()

		tunnelHelps := 0
		for i, tgt := range targets {
			d, t := directResults[i], tunnelResults[i]
			directStr := "timeout"
			if d.ok {
				directStr = fmt.Sprintf("%dms", d.latency.Milliseconds())
			}
			tunnelStr := "timeout"
			if t.ok {
				tunnelStr = fmt.Sprintf("%dms", t.latency.Milliseconds())
			}
			status := "✓ direct"
			if !d.ok && t.ok {
				status = "⚡ tunnel only"
				tunnelHelps++
			} else if !d.ok && !t.ok {
				status = "✗ blocked"
			} else if d.ok && t.ok {
				status = "✓ both"
			}
			fmt.Printf("  %-38s  %-14s  %-14s  %s\n", tgt.Label, directStr, tunnelStr, status)
		}
		fmt.Println("══════════════════════════════════════════════════════════════════")
		if tunnelHelps > 0 {
			fmt.Printf("[OK] Tunnel unblocks %d service(s) that are geo-restricted direct.\n", tunnelHelps)
		} else {
			fmt.Println("[OK] All services reachable directly. Tunnel adds privacy but isn't required here.")
		}
		return
	}

	// Single-mode test
	mode := "Direct (no proxy)"
	if viaTunnel {
		mode = fmt.Sprintf("Via SOCKS5 %s", proxyAddr)
	}
	fmt.Printf("Vibe-Pairing — AI Services Reachability Test\nMode : %s\n", mode)
	fmt.Println("══════════════════════════════════════════════════════")

	results := runTest(viaTunnel)
	allOK := true
	for i, r := range results {
		if r.ok {
			fmt.Printf("  [OK]  %-40s %s %dms\n", targets[i].Label, aiLatencyBar(r.latency), r.latency.Milliseconds())
		} else {
			allOK = false
			fmt.Printf("  [--]  %-40s timeout / unreachable\n", targets[i].Label)
			if viaTunnel && len(r.errMsg) > 0 {
				short := r.errMsg
				if len(short) > 60 {
					short = short[:60] + "..."
				}
				fmt.Printf("         hint: %s\n", short)
			}
		}
	}
	fmt.Println("══════════════════════════════════════════════════════")
	switch {
	case allOK && viaTunnel:
		fmt.Println("[OK] All AI services reachable through tunnel.")
	case allOK:
		fmt.Println("[OK] All directly reachable. Try --both after starting tunnel for comparison.")
	case viaTunnel:
		fmt.Println("[!!] Some failed. Is tunnel running?  →  vibe run --mode proxy")
	default:
		fmt.Println("[!!] Some blocked directly. Run 'vibe run --mode proxy' then retry with --via-tunnel")
	}
}

func aiLatencyBar(d time.Duration) string {
	blocks := int(d.Milliseconds()) / 100
	if blocks > 10 {
		blocks = 10
	}
	bar := ""
	for i := 0; i < blocks; i++ {
		bar += "█"
	}
	for i := blocks; i < 10; i++ {
		bar += "░"
	}
	return bar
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

// cmdGroups lists proxy groups from the config file.
func cmdGroups() {
	configPath := "configs/example.yaml"

	args := os.Args[2:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--config", "-c":
			if i+1 < len(args) {
				configPath = args[i+1]
				i++
			}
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

	groups := userCfg.Routing.ProxyGroups
	if len(groups) == 0 {
		// No groups defined, show defaults
		groups = config.DefaultProxyGroups()
		fmt.Println("No proxy groups in config, showing defaults:")
	}

	fmt.Println("Vibe-Pairing Proxy Groups")
	fmt.Println("═══════════════════════════════════════════════════")
	fmt.Printf("  %-4s  %-16s  %-8s  %-8s  %s\n", "Icon", "Name", "Status", "Domains", "Processes")
	fmt.Println("  ─────────────────────────────────────────────────")

	for _, g := range groups {
		status := "OFF"
		statusIcon := "⬚"
		if g.Enabled {
			status = "ON"
			statusIcon = "✅"
		}
		fmt.Printf("  %-4s  %-16s  %s %-5s  %-8d  %d\n",
			g.Icon, g.Name, statusIcon, status, len(g.Domains), len(g.ProcessNames))
	}

	fmt.Println("═══════════════════════════════════════════════════")

	// Show active summary
	activeDomains := userCfg.Routing.ActiveProxyDomains()
	activeProcs := userCfg.Routing.ActiveProxyProcesses()
	fmt.Printf("\nActive: %d unique domains, %d unique processes\n", len(activeDomains), len(activeProcs))
	fmt.Printf("Default action: %s\n", userCfg.Routing.DefaultAction)
}

// cmdClash provides Clash Verge integration and standalone Clash config generation.
//
// Usage:
//
//	vibe clash status                           # detect Clash Verge, show VP integration status
//	vibe clash inject                           # inject VP proxy/group/rules into Clash Verge
//	vibe clash inject --config ~/.vibe-pairing/config.yaml
//	vibe clash remove                           # restore Clash Verge to pre-VP state
//	vibe clash generate                         # generate standalone Clash config to stdout
//	vibe clash generate -o vibe-clash.yaml      # write to file
func cmdClash() {
	if len(os.Args) < 3 {
		fmt.Println(`Usage: vibe clash <subcommand>

Subcommands:
  status      Detect Clash Verge and show VP integration status
  inject      Inject VP proxy/group/rules into Clash Verge
  remove      Remove VP config from Clash Verge (restore backup)
  generate    Generate a standalone Clash/Mihomo config

Flags:
  --config, -c   Path to VP config YAML (default: ~/.vibe-pairing/config.yaml)
  --output, -o   Output file path for 'generate' (default: stdout)`)
		os.Exit(1)
	}

	subcmd := os.Args[2]
	configPath := defaultConfigPath()
	outputPath := ""

	args := os.Args[3:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--config", "-c":
			if i+1 < len(args) {
				configPath = args[i+1]
				i++
			}
		case "--output", "-o":
			if i+1 < len(args) {
				outputPath = args[i+1]
				i++
			}
		}
	}

	switch subcmd {
	case "status":
		cmdClashStatus()
	case "inject":
		cmdClashInject(configPath)
	case "remove":
		cmdClashRemove()
	case "generate":
		cmdClashGenerate(configPath, outputPath)
	default:
		fmt.Fprintf(os.Stderr, "Unknown clash subcommand: %s\n", subcmd)
		os.Exit(1)
	}
}

func cmdClashStatus() {
	info, err := config.DetectClashVerge()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[FAIL] %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Vibe-Pairing × Clash Verge Status")
	fmt.Println("══════════════════════════════════════")
	fmt.Printf("  Installed:     %s\n", boolIcon(info.Installed))
	fmt.Printf("  Data Dir:      %s\n", info.DataDir)
	fmt.Printf("  Subscription:  %s (%s)\n", info.ActiveName, info.ActiveUID)
	fmt.Printf("  Proxies File:  %s\n", shortPath(info.ProxiesFile))
	fmt.Printf("  Groups File:   %s\n", shortPath(info.GroupsFile))
	fmt.Printf("  Rules File:    %s\n", shortPath(info.RulesFile))
	fmt.Printf("  VP Injected:   %s\n", boolIcon(info.VPInjected))
	fmt.Println("══════════════════════════════════════")

	if info.VPInjected {
		fmt.Println("[OK] VP is active in Clash Verge. Reload Clash to apply changes.")
	} else {
		fmt.Println("[--] VP not injected. Run 'vibe clash inject' to set up.")
	}
}

func cmdClashInject(configPath string) {
	// Load VP config
	userCfg := loadUserConfig(configPath)

	// Detect Clash Verge
	info, err := config.DetectClashVerge()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[FAIL] %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Injecting VP into Clash Verge subscription: %s\n", info.ActiveName)

	if err := config.InjectVPConfig(info, userCfg); err != nil {
		fmt.Fprintf(os.Stderr, "[FAIL] %v\n", err)
		os.Exit(1)
	}

	fmt.Println("[OK] VP config injected successfully!")
	fmt.Println("     Reload Clash Verge subscription to activate.")
	fmt.Println()
	fmt.Println("Enhanced files:")
	fmt.Printf("  Proxies: %s\n", shortPath(info.ProxiesFile))
	fmt.Printf("  Groups:  %s\n", shortPath(info.GroupsFile))
	fmt.Printf("  Rules:   %s\n", shortPath(info.RulesFile))
	fmt.Println()
	fmt.Printf("Domains routed through vibe-pairing: %d\n", len(userCfg.Routing.ActiveProxyDomains()))
	fmt.Println("To undo: vibe clash remove")
}

func cmdClashRemove() {
	info, err := config.DetectClashVerge()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[FAIL] %v\n", err)
		os.Exit(1)
	}

	if !info.VPInjected {
		fmt.Println("[--] VP is not injected. Nothing to remove.")
		return
	}

	if err := config.RemoveVPConfig(info); err != nil {
		fmt.Fprintf(os.Stderr, "[FAIL] %v\n", err)
		os.Exit(1)
	}

	fmt.Println("[OK] VP config removed. Clash Verge restored to pre-VP state.")
	fmt.Println("     Reload Clash Verge subscription to apply.")
}

func cmdClashGenerate(configPath, outputPath string) {
	userCfg := loadUserConfig(configPath)

	data, err := config.GenerateStandaloneClashConfig(userCfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if outputPath == "" {
		fmt.Print(string(data))
	} else {
		if err := os.WriteFile(outputPath, data, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("[OK] Standalone Clash config written to %s\n", outputPath)
		fmt.Println("     Run: mihomo -f " + outputPath)
	}
}

// loadUserConfig loads a UserConfig from the given YAML path,
// falling back to the default config if the file doesn't exist.
func loadUserConfig(path string) *config.UserConfig {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[WARN] Config not found at %s, using defaults\n", path)
		return config.DefaultUserConfig()
	}

	var userCfg config.UserConfig
	if err := yaml.Unmarshal(data, &userCfg); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing config: %v\n", err)
		os.Exit(1)
	}
	return &userCfg
}

// defaultConfigPath returns the default VP config path.
func defaultConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "configs/example.yaml"
	}
	path := home + "/.vibe-pairing/config.yaml"
	if _, err := os.Stat(path); err == nil {
		return path
	}
	return "configs/example.yaml"
}

func boolIcon(b bool) string {
	if b {
		return "✅ Yes"
	}
	return "❌ No"
}

func shortPath(p string) string {
	if p == "" {
		return "(not configured)"
	}
	home, _ := os.UserHomeDir()
	if home != "" {
		p = strings.Replace(p, home, "~", 1)
	}
	return p
}
