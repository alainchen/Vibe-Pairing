package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/AlainChen/vide-pairing/internal/config"
	"github.com/AlainChen/vide-pairing/internal/probe"

	"gopkg.in/yaml.v3"
)

const version = "0.1.0"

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
