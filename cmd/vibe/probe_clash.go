package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/alainchen/vibe-pairing/internal/probe"
)

// cmdProbeMatrix probes every relay × protocol path inside active Clash/Mihomo proxy groups.
//
// Usage:
//
//	vibe probe matrix                         # auto-detect Clash Verge Rev controller
//	vibe probe matrix --group "Claude"        # filter groups by substring
//	vibe probe matrix --controller 127.0.0.1:9090 --secret mysecret
//	vibe probe matrix --timeout 4000 --json
func cmdProbeMatrix() {
	var (
		groupFilter    string
		controllerAddr string
		secret         string
		testURL        string
		timeoutMs      = 3000
		jsonOut        bool
	)

	args := os.Args[3:] // skip "vibe probe matrix"
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--group", "-g":
			if i+1 < len(args) {
				groupFilter = args[i+1]
				i++
			}
		case "--controller", "-c":
			if i+1 < len(args) {
				controllerAddr = args[i+1]
				i++
			}
		case "--secret", "-s":
			if i+1 < len(args) {
				secret = args[i+1]
				i++
			}
		case "--url":
			if i+1 < len(args) {
				testURL = args[i+1]
				i++
			}
		case "--timeout":
			if i+1 < len(args) {
				if v, err := strconv.Atoi(args[i+1]); err == nil && v > 0 {
					timeoutMs = v
				}
				i++
			}
		case "--json":
			jsonOut = true
		}
	}

	client, err := buildMihomoClient(controllerAddr, secret)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[FAIL] %v\n", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	report, err := probe.ProbeMatrix(ctx, client, probe.MatrixOptions{
		GroupFilter: groupFilter,
		TestURL:     testURL,
		TimeoutMs:   timeoutMs,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "[FAIL] Matrix probe failed: %v\n", err)
		fmt.Fprintf(os.Stderr, "       Hint: ensure Clash Verge Rev / Mihomo is running, or pass --controller http://127.0.0.1:9090\n")
		os.Exit(1)
	}

	if jsonOut {
		data, _ := json.MarshalIndent(report, "", "  ")
		fmt.Println(string(data))
		return
	}

	fmt.Println("Vibe-Pairing — Clash/Mihomo Relay & Protocol Matrix")
	fmt.Printf("Core     : Mihomo %s\n", report.CoreVersion)
	fmt.Printf("Endpoint : %s\n", report.Endpoint)
	fmt.Printf("Test URL : %s\n", report.TestURL)
	fmt.Println("══════════════════════════════════════════════════════════════════════════")

	if len(report.Groups) == 0 {
		fmt.Println("  No matching proxy groups with leaf nodes found.")
		return
	}

	for _, g := range report.Groups {
		healthTag := "OK"
		if g.AliveNodes == 0 {
			healthTag = "DOWN"
		} else if g.AliveNodes < g.TotalNodes {
			healthTag = "DEGRADED"
		}
		fmt.Printf("\n[%s] %s (%s) — %d/%d alive | active: %s\n",
			healthTag, g.Name, g.Type, g.AliveNodes, g.TotalNodes, g.ActiveNow)
		fmt.Println("  ──────────────────────────────────────────────────────────────────────")

		for _, n := range g.Nodes {
			marker := "  "
			if n.Active {
				marker = "★ "
			}
			if n.OK {
				bar := matrixLatencyBar(n.DelayMs)
				fmt.Printf("  %s%-36s %-10s %s %4dms\n", marker, n.Name, n.Protocol, bar, n.DelayMs)
			} else {
				errShort := n.Error
				if len(errShort) > 42 {
					errShort = errShort[:42] + "..."
				}
				fmt.Printf("  %s%-36s %-10s [FAIL] %s\n", marker, n.Name, n.Protocol, errShort)
			}
		}
	}

	fmt.Println("\n══════════════════════════════════════════════════════════════════════════")
	if len(report.Diagnoses) == 0 {
		fmt.Println("[OK] All probed groups and protocol paths are healthy.")
	} else {
		fmt.Println("Diagnostics:")
		for _, d := range report.Diagnoses {
			fmt.Printf("  [!] %s\n", d)
		}
	}
}

// cmdProbeAudit performs a multi-exit consistency & anti-risk audit through Clash/Mihomo.
//
// Usage:
//
//	vibe probe audit                         # auto-detect Clash Verge mixed-port + controller
//	vibe probe audit --proxy 127.0.0.1:7897  # explicit proxy address
//	vibe probe audit --controller 127.0.0.1:9090 --secret mysecret
//	vibe probe audit --json
func cmdProbeAudit() {
	var (
		proxyAddr      string
		controllerAddr string
		secret         string
		jsonOut        bool
	)

	args := os.Args[3:] // skip "vibe probe audit"
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--proxy", "-p":
			if i+1 < len(args) {
				proxyAddr = args[i+1]
				i++
			}
		case "--controller", "-c":
			if i+1 < len(args) {
				controllerAddr = args[i+1]
				i++
			}
		case "--secret", "-s":
			if i+1 < len(args) {
				secret = args[i+1]
				i++
			}
		case "--json":
			jsonOut = true
		}
	}

	rtInfo, _ := probe.DiscoverClashRuntime()
	if proxyAddr == "" {
		if rtInfo != nil {
			proxyAddr = rtInfo.ProxyAddr()
		} else {
			proxyAddr = "127.0.0.1:7890"
		}
	}

	client, _ := buildMihomoClient(controllerAddr, secret)

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	report, err := probe.RunConsistencyAudit(ctx, probe.ConsistencyOptions{
		ProxyAddr: proxyAddr,
		Client:    client,
		Timeout:   8 * time.Second,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "[FAIL] Consistency audit failed: %v\n", err)
		os.Exit(1)
	}

	if jsonOut {
		data, _ := json.MarshalIndent(report, "", "  ")
		fmt.Println(string(data))
		return
	}

	fmt.Println("Vibe-Pairing — Multi-Exit Consistency & Anti-Risk Audit")
	fmt.Printf("Proxy    : %s\n", report.ProxyAddr)
	if client != nil {
		fmt.Printf("Mihomo   : %s\n", client.Endpoint())
	}
	fmt.Println("══════════════════════════════════════════════════════════════════════════")

	// Section 1: Live Trace Exit IP proof
	fmt.Println("\n1. Live Exit IP Proof (/cdn-cgi/trace — zero auth, real exit IP):")
	for _, tr := range report.TraceProbes {
		if tr.OK {
			fmt.Printf("  [OK]   %-28s  IP: %-16s  colo=%-4s loc=%-2s  %4dms\n",
				tr.Domain, tr.IP, tr.Colo, tr.Loc, tr.LatencyMs)
		} else {
			fmt.Printf("  [FAIL] %-28s  %s (%dms)\n", tr.Domain, tr.Error, tr.LatencyMs)
		}
	}

	// Section 1b: Non-Cloudflare AI Endpoint Reachability (Cursor, Antigravity, Gemini, xAI)
	if len(report.EndpointChecks) > 0 {
		fmt.Println("\n2. AI Endpoint Reachability (Cursor / Antigravity / Gemini / xAI):")
		for _, ep := range report.EndpointChecks {
			if ep.OK {
				fmt.Printf("  [OK]   %-34s  %-20s  HTTP %-3d  %4dms\n",
					ep.Domain, ep.Label, ep.StatusCode, ep.LatencyMs)
			} else {
				fmt.Printf("  [FAIL] %-34s  %-20s  %s (%dms)\n",
					ep.Domain, ep.Label, ep.Error, ep.LatencyMs)
			}
		}
	}

	// Section 3: Exit IP Classification & Dual-Exit Separation
	fmt.Println("\n3. Exit Profile & Dual-Exit Separation:")
	if report.AIExit != nil {
		resLabel := "Datacenter/Hosting (RISK)"
		if report.AIExit.IsResidential {
			resLabel = "Residential ISP (CLEAN)"
		} else if report.AIExit.Org == "" {
			resLabel = "ISP lookup unavailable"
		}
		fmt.Printf("  AI Exit       : %s | %s %s | %s, %s | %s\n",
			report.AIExit.IP, report.AIExit.ASN, report.AIExit.Org, report.AIExit.City, report.AIExit.Country, resLabel)
	} else {
		fmt.Println("  AI Exit       : unavailable")
	}
	if report.FallbackExit != nil {
		fmt.Printf("  Fallback Exit : %s | %s %s | %s, %s\n",
			report.FallbackExit.IP, report.FallbackExit.ASN, report.FallbackExit.Org, report.FallbackExit.City, report.FallbackExit.Country)
	}
	if report.DualExitActive {
		fmt.Println("  Architecture  : [OK] Dual-Exit Active (AI residential exit decoupled from general traffic)")
	} else if report.AIExit != nil && report.FallbackExit != nil {
		fmt.Println("  Architecture  : Single-Exit (AI and general traffic share the same IP)")
	}

	// Section 4: Mihomo Rule & OAuth Alignment
	if len(report.RouteChecks) > 0 {
		fmt.Println("\n4. Routing & OAuth Alignment (via Mihomo rules + active selections):")
		for _, rc := range report.RouteChecks {
			if rc.MatchedRule == "RULE-SET/MATCH" {
				fmt.Printf("  [%-6s] %-34s -> (via RULE-SET / GEOIP, fallback: %s)\n",
					strings.ToUpper(rc.Category), rc.Domain, rc.TargetGroup)
			} else {
				fmt.Printf("  [%-6s] %-34s -> %-20s -> %s\n",
					strings.ToUpper(rc.Category), rc.Domain, rc.TargetGroup, rc.ActiveLeaf)
			}
		}
	}

	// Section 5: Summary Scorecard
	fmt.Println("\n5. Security Scorecard:")
	fmt.Printf("  %s AI/Cloudflare Exit IP Consistent\n", statusIcon(report.AIExitConsistent))
	fmt.Printf("  %s AI Exit Residential ISP\n", statusIcon(report.AIExitResidential))
	fmt.Printf("  %s OAuth & AI Route Aligned\n", statusIcon(report.OAuthRouteAligned))
	fmt.Printf("  %s IPv6 Leak Blocked\n", statusIcon(report.IPv6Blocked))

	if len(report.Warnings) > 0 {
		fmt.Println("\nWarnings:")
		for _, w := range report.Warnings {
			fmt.Printf("  [!] %s\n", w)
		}
	}
	if len(report.Recommendations) > 0 {
		fmt.Println("\nRecommendations:")
		for _, r := range report.Recommendations {
			fmt.Printf("  -> %s\n", r)
		}
	}

	fmt.Println("══════════════════════════════════════════════════════════════════════════")
	if report.Ready {
		fmt.Println("[READY] Anti-risk exit consistency audit PASSED.")
	} else {
		fmt.Println("[NOT READY] Fix the warnings above before running sensitive AI sessions.")
	}
}

func matrixLatencyBar(ms int) string {
	blocks := (ms + 29) / 30 // 1 block per 30ms, min 1 when >0ms
	if blocks > 10 {
		blocks = 10
	}
	if blocks < 1 && ms > 0 {
		blocks = 1
	}
	return strings.Repeat("█", blocks) + strings.Repeat("░", 10-blocks)
}

func buildMihomoClient(controllerAddr, secret string) (*probe.MihomoClient, error) {
	if controllerAddr != "" {
		return probe.NewMihomoTCPClient(controllerAddr, secret), nil
	}
	rtInfo, err := probe.DiscoverClashRuntime()
	if err != nil {
		return nil, fmt.Errorf("auto-discover Clash Verge runtime: %w", err)
	}
	if secret != "" {
		rtInfo.Secret = secret
	}
	return probe.NewMihomoClient(rtInfo)
}
