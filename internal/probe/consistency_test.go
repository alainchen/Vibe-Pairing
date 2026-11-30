package probe

import (
	"strings"
	"testing"
)

func TestParseCloudflareTrace(t *testing.T) {
	sample := "fl=540f123\nh=claude.ai\nip=203.0.113.50\nts=1700000000.000\ncolo=KIX\nloc=JP\ntls=TLSv1.3\n"
	kv := parseCloudflareTrace(sample)
	if kv["ip"] != "203.0.113.50" || kv["colo"] != "KIX" || kv["loc"] != "JP" || kv["tls"] != "TLSv1.3" {
		t.Fatalf("unexpected trace parse: %+v", kv)
	}
}

func TestEvaluateConsistencyReport_DualExitResidentialPass(t *testing.T) {
	report := &ConsistencyReport{
		IPv6Blocked: true,
		AIExit: &ExitProfile{
			IP:            "203.0.113.50",
			ASN:           "AS17511",
			Org:           "OPTAGE Inc.",
			Country:       "JP",
			City:          "Osaka",
			IsResidential: true,
		},
		FallbackExit: &ExitProfile{
			IP:            "198.51.100.10",
			ASN:           "AS3258",
			Org:           "xTom",
			Country:       "JP",
			City:          "Osaka",
			IsResidential: false,
		},
		TraceProbes: []TraceProbeResult{
			{Domain: "claude.ai", OK: true, IP: "203.0.113.50"},
			{Domain: "challenges.cloudflare.com", OK: true, IP: "203.0.113.50"},
		},
		RouteChecks: []RouteCheckResult{
			{Domain: "claude.ai", Category: "ai", ActiveLeaf: "🏠 大阪家宽-Reality"},
			{Domain: "accounts.google.com", Category: "oauth", ActiveLeaf: "🏠 大阪家宽-Reality"},
			{Domain: "api.github.com", Category: "dev", ActiveLeaf: "⚡ V.PS直出-Reality"},
		},
	}

	evaluateConsistencyReport(report)
	if !report.Ready {
		t.Fatalf("expected Ready=true, warnings=%v", report.Warnings)
	}
	if !report.AIExitConsistent || !report.AIExitResidential || !report.DualExitActive || !report.OAuthRouteAligned {
		t.Errorf("unexpected flags: %+v", report)
	}
}

func TestEvaluateConsistencyReport_DetectsDriftAndOAuthMismatch(t *testing.T) {
	report := &ConsistencyReport{
		IPv6Blocked: true,
		AIExit: &ExitProfile{
			IP:            "198.51.100.10",
			ASN:           "AS45102",
			Org:           "Alibaba Cloud",
			IsResidential: false,
		},
		TraceProbes: []TraceProbeResult{
			{Domain: "claude.ai", OK: true, IP: "203.0.113.50"},
			{Domain: "challenges.cloudflare.com", OK: true, IP: "198.51.100.10"},
		},
		RouteChecks: []RouteCheckResult{
			{Domain: "claude.ai", Category: "ai", ActiveLeaf: "🏠 大阪家宽-Reality"},
			{Domain: "accounts.google.com", Category: "oauth", ActiveLeaf: "⚡ V.PS直出-Reality"},
		},
	}

	evaluateConsistencyReport(report)
	if report.Ready {
		t.Fatal("expected Ready=false when IP drifts and OAuth mismatches")
	}
	joined := strings.Join(report.Warnings, "\n")
	if !strings.Contains(joined, "Exit IP drift") {
		t.Errorf("expected drift warning, got: %v", report.Warnings)
	}
	if !strings.Contains(joined, "datacenter/hosting") {
		t.Errorf("expected datacenter warning, got: %v", report.Warnings)
	}
	if !strings.Contains(joined, "accounts.google.com") {
		t.Errorf("expected OAuth mismatch warning, got: %v", report.Warnings)
	}
}
