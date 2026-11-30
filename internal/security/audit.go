package security

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/alainchen/vibe-pairing/internal/sysutil"
)

// AuditResult holds the complete security audit result.
type AuditResult struct {
	Ready   bool   `json:"ready"`
	Summary string `json:"summary"`

	IPCheck       IPCheckResult       `json:"ip_check"`
	DNSCheck      DNSCheckResult      `json:"dns_check"`
	WebRTCCheck   WebRTCCheckResult   `json:"webrtc_check"`
	TimezoneCheck TimezoneCheckResult `json:"timezone_check"`
	IPv6Check     IPv6CheckResult     `json:"ipv6_check"`
}

type IPCheckResult struct {
	Pass    bool   `json:"pass"`
	IP      string `json:"ip"`
	Type    string `json:"type"`
	ISP     string `json:"isp"`
	Country string `json:"country"`
	City    string `json:"city"`
	ASN     string `json:"asn"`
	Reason  string `json:"reason,omitempty"`
}

type DNSCheckResult struct {
	Pass       bool     `json:"pass"`
	DNSServers []string `json:"dns_servers"`
	LeakedDNS  []string `json:"leaked_dns,omitempty"`
	Reason     string   `json:"reason,omitempty"`
}

type WebRTCCheckResult struct {
	Pass             bool     `json:"pass"`
	BrowsersDetected []string `json:"browsers_detected,omitempty"`
	Warning          string   `json:"warning,omitempty"`
	Guidance         string   `json:"guidance,omitempty"`
}

type TimezoneCheckResult struct {
	Pass           bool   `json:"pass"`
	SystemTimezone string `json:"system_timezone"`
	ExpectedTZ     string `json:"expected_tz,omitempty"`
	SystemLanguage string `json:"system_language"`
	IPCountry      string `json:"ip_country"`
	Warning        string `json:"warning,omitempty"`
}

type IPv6CheckResult struct {
	Pass   bool   `json:"pass"`
	HasV6  bool   `json:"has_ipv6"`
	Reason string `json:"reason,omitempty"`
}

var corporateDNSPrefixes = []string{
	"10.", "172.16.", "172.17.", "172.18.", "172.19.",
	"172.20.", "172.21.", "172.22.", "172.23.", "172.24.",
	"172.25.", "172.26.", "172.27.", "172.28.", "172.29.",
	"172.30.", "172.31.", "192.168.",
}

var countryToTimezone = map[string][]string{
	"JP": {"Asia/Tokyo", "JST", "Japan"},
	"US": {"America/", "US/", "EST", "CST", "MST", "PST", "EDT", "CDT", "MDT", "PDT"},
	"KR": {"Asia/Seoul", "KST"},
	"SG": {"Asia/Singapore", "SGT"},
	"HK": {"Asia/Hong_Kong", "HKT"},
	"TW": {"Asia/Taipei"},
	"GB": {"Europe/London", "GMT", "BST"},
	"DE": {"Europe/Berlin", "CET", "CEST"},
	"AU": {"Australia/", "AEST", "AEDT"},
	"CA": {"America/Toronto", "America/Vancouver", "EST", "PST"},
}

func RunFullAudit() *AuditResult {
	result := &AuditResult{}
	result.IPCheck = checkIPType()
	result.DNSCheck = checkDNSLeak()
	result.WebRTCCheck = checkWebRTCRisk()
	result.TimezoneCheck = checkTimezoneConsistency(result.IPCheck.Country)
	result.IPv6Check = checkIPv6Leak()

	allPass := result.IPCheck.Pass && result.DNSCheck.Pass && result.IPv6Check.Pass
	result.Ready = allPass
	if allPass {
		result.Summary = "Ready"
	} else {
		result.Summary = "NOT ready - fix failed checks"
	}
	return result
}

func checkIPType() IPCheckResult {
	result := IPCheckResult{}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get("https://ipinfo.io/json")
	if err != nil {
		result.Reason = fmt.Sprintf("failed to query ipinfo: %v", err)
		return result
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		result.Reason = fmt.Sprintf("failed to read response: %v", err)
		return result
	}

	var data map[string]interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		result.Reason = fmt.Sprintf("failed to parse response: %v", err)
		return result
	}

	result.IP, _ = data["ip"].(string)
	result.ISP, _ = data["org"].(string)
	result.Country, _ = data["country"].(string)
	result.City, _ = data["city"].(string)

	orgLower := strings.ToLower(result.ISP)
	dcKeywords := []string{
		"amazon", "aws", "google cloud", "microsoft azure", "digitalocean",
		"linode", "vultr", "ovh", "hetzner", "cloudflare", "zenlayer",
		"alibaba", "tencent cloud", "huawei cloud", "oracle cloud",
		"hosting", "datacenter", "data center", "colocation", "colo",
		"servers", "vps", "cloud", "cdn",
	}

	isDatacenter := false
	for _, kw := range dcKeywords {
		if strings.Contains(orgLower, kw) {
			isDatacenter = true
			break
		}
	}

	if isDatacenter {
		result.Type = "hosting"
		result.Pass = false
		result.Reason = "Datacenter/Hosting IP detected - will be flagged"
	} else {
		result.Type = "isp"
		result.Pass = true
	}
	return result
}

func checkDNSLeak() DNSCheckResult {
	result := DNSCheckResult{Pass: true}
	dnsServers := getSystemDNSServers()
	result.DNSServers = dnsServers

	for _, dns := range dnsServers {
		if isCorporateDNS(dns) {
			result.LeakedDNS = append(result.LeakedDNS, dns)
		}
	}

	if len(result.LeakedDNS) > 0 {
		result.Pass = false
		result.Reason = fmt.Sprintf("Corporate DNS detected: %v - enable Fake-IP", result.LeakedDNS)
	}
	return result
}

func isCorporateDNS(dns string) bool {
	for _, prefix := range corporateDNSPrefixes {
		if strings.HasPrefix(dns, prefix) {
			return true
		}
	}
	return false
}

func IsCorporateDNS(dns string) bool {
	return isCorporateDNS(dns)
}

func getSystemDNSServers() []string {
	var servers []string
	switch runtime.GOOS {
	case "windows":
		cmd := exec.Command("powershell", "-Command",
			"Get-DnsClientServerAddress -AddressFamily IPv4 | Select-Object -ExpandProperty ServerAddresses")
		sysutil.HideCmdWindow(cmd)
		output, err := cmd.Output()
		if err == nil {
			for _, line := range strings.Split(string(output), "\n") {
				line = strings.TrimSpace(line)
				if line != "" && net.ParseIP(line) != nil {
					servers = append(servers, line)
				}
			}
		}
	default:
		data, err := os.ReadFile("/etc/resolv.conf")
		if err == nil {
			for _, line := range strings.Split(string(data), "\n") {
				line = strings.TrimSpace(line)
				if strings.HasPrefix(line, "nameserver") {
					parts := strings.Fields(line)
					if len(parts) >= 2 && net.ParseIP(parts[1]) != nil {
						servers = append(servers, parts[1])
					}
				}
			}
		}
	}
	return servers
}

func checkWebRTCRisk() WebRTCCheckResult {
	result := WebRTCCheckResult{Pass: true}
	browsers := detectBrowsers()
	result.BrowsersDetected = browsers

	if len(browsers) > 0 {
		result.Pass = false
		result.Warning = fmt.Sprintf("Browsers detected: %s - WebRTC may leak real IP", strings.Join(browsers, ", "))
		result.Guidance = "Use 'vibe browser' to launch a WebRTC-safe session"
	}
	return result
}

func detectBrowsers() []string {
	var found []string
	if runtime.GOOS != "windows" {
		return found
	}

	browserPaths := map[string][]string{
		"Chrome": {
			os.Getenv("LOCALAPPDATA") + "\\Google\\Chrome\\Application\\chrome.exe",
			os.Getenv("PROGRAMFILES") + "\\Google\\Chrome\\Application\\chrome.exe",
		},
		"Edge": {
			os.Getenv("PROGRAMFILES(X86)") + "\\Microsoft\\Edge\\Application\\msedge.exe",
			os.Getenv("PROGRAMFILES") + "\\Microsoft\\Edge\\Application\\msedge.exe",
		},
		"Firefox": {
			os.Getenv("PROGRAMFILES") + "\\Mozilla Firefox\\firefox.exe",
		},
	}

	for name, paths := range browserPaths {
		for _, p := range paths {
			if _, err := os.Stat(p); err == nil {
				found = append(found, name)
				break
			}
		}
	}
	return found
}

func checkTimezoneConsistency(ipCountry string) TimezoneCheckResult {
	result := TimezoneCheckResult{IPCountry: ipCountry}

	zone, _ := time.Now().Zone()
	loc := time.Now().Location().String()
	result.SystemTimezone = loc
	if loc == "Local" {
		result.SystemTimezone = zone
	}

	result.SystemLanguage = getSystemLanguage()

	if ipCountry == "" {
		result.Pass = true
		return result
	}

	expectedTZs, exists := countryToTimezone[ipCountry]
	if !exists {
		result.Pass = true
		return result
	}

	result.ExpectedTZ = expectedTZs[0]
	matched := false
	for _, etz := range expectedTZs {
		if strings.Contains(result.SystemTimezone, etz) || strings.Contains(zone, etz) {
			matched = true
			break
		}
	}

	if !matched {
		result.Pass = false
		result.Warning = fmt.Sprintf(
			"Timezone mismatch: system=%s, expected=%s for %s - use 'vibe fix-tz %s'",
			result.SystemTimezone, result.ExpectedTZ, ipCountry, ipCountry,
		)
	} else {
		result.Pass = true
	}
	return result
}

func getSystemLanguage() string {
	if runtime.GOOS == "windows" {
		cmd := exec.Command("powershell", "-Command", "(Get-Culture).Name")
		sysutil.HideCmdWindow(cmd)
		output, err := cmd.Output()
		if err == nil {
			return strings.TrimSpace(string(output))
		}
	}
	lang := os.Getenv("LANG")
	if lang != "" {
		return lang
	}
	return os.Getenv("LANGUAGE")
}

func checkIPv6Leak() IPv6CheckResult {
	result := IPv6CheckResult{}
	conn, err := net.DialTimeout("tcp6", "[2001:4860:4860::8888]:53", 3*time.Second)
	if err == nil {
		conn.Close()
		result.HasV6 = true
		result.Pass = false
		result.Reason = "IPv6 connectivity detected - traffic may bypass tunnel"
	} else {
		result.HasV6 = false
		result.Pass = true
	}
	return result
}

func IsIPResidential(org string) bool {
	orgLower := strings.ToLower(org)
	dcKeywords := []string{
		"amazon", "aws", "google cloud", "microsoft azure", "digitalocean",
		"linode", "vultr", "ovh", "hetzner", "cloudflare", "zenlayer",
		"alibaba", "tencent cloud", "huawei cloud", "oracle cloud",
		"hosting", "datacenter", "data center", "colocation",
		"servers", "vps", "cloud", "cdn",
	}
	for _, kw := range dcKeywords {
		if strings.Contains(orgLower, kw) {
			return false
		}
	}
	return true
}

func IsTimezoneMatch(tz string, country string) bool {
	expectedTZs, exists := countryToTimezone[country]
	if !exists {
		return true
	}
	for _, etz := range expectedTZs {
		if strings.Contains(tz, etz) {
			return true
		}
	}
	return false
}
