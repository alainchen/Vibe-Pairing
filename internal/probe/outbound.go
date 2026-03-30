package probe

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

// OutboundInfo holds information about the current network exit point.
type OutboundInfo struct {
	// Public IP address of the outbound connection
	IP string `json:"ip"`
	// Country code (if available)
	Country string `json:"country,omitempty"`
	// ISP or organization (if available)
	Org string `json:"org,omitempty"`
	// City (if available)
	City string `json:"city,omitempty"`
	// Whether the IP appears to be a corporate gateway/VPN
	IsGateway bool `json:"is_gateway"`
	// Local network interface info
	LocalIP string `json:"local_ip"`
}

var ipCheckURLs = []string{
	"https://api.ipify.org?format=json",
	"https://ifconfig.me/all.json",
	"https://ipinfo.io/json",
}

// DetectOutbound detects the current outbound IP and network information.
func DetectOutbound() (*OutboundInfo, error) {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	var info OutboundInfo

	// Try each URL until one works
	var lastErr error
	for _, url := range ipCheckURLs {
		resp, err := client.Get(url)
		if err != nil {
			lastErr = err
			continue
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			lastErr = err
			continue
		}

		var result map[string]interface{}
		if err := json.Unmarshal(body, &result); err != nil {
			// Some services return plain text IP
			ip := strings.TrimSpace(string(body))
			if net.ParseIP(ip) != nil {
				info.IP = ip
				break
			}
			lastErr = err
			continue
		}

		// Parse JSON response (different services use different field names)
		if ip, ok := result["ip"].(string); ok {
			info.IP = ip
		}
		if country, ok := result["country"].(string); ok {
			info.Country = country
		}
		if org, ok := result["org"].(string); ok {
			info.Org = org
		}
		if city, ok := result["city"].(string); ok {
			info.City = city
		}

		if info.IP != "" {
			break
		}
	}

	if info.IP == "" {
		return nil, fmt.Errorf("failed to detect outbound IP: %w", lastErr)
	}

	// Detect local IP
	info.LocalIP = detectLocalIP()

	// Heuristic: check if the IP looks like a corporate gateway
	info.IsGateway = detectGatewayHeuristic(info.IP, info.Org)

	return &info, nil
}

// detectLocalIP finds the primary local network interface IP.
func detectLocalIP() string {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return ""
	}
	defer conn.Close()

	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP.String()
}

// detectGatewayHeuristic uses simple heuristics to determine
// if the outbound IP is likely a corporate gateway/VPN.
func detectGatewayHeuristic(ip string, org string) bool {
	orgLower := strings.ToLower(org)

	// Common corporate VPN/gateway providers
	gatewayKeywords := []string{
		"zenlayer", "cloudflare", "akamai", "amazon", "aws",
		"google cloud", "microsoft azure", "alibaba",
		"enterprise", "corporate", "business",
	}

	for _, keyword := range gatewayKeywords {
		if strings.Contains(orgLower, keyword) {
			return true
		}
	}

	return false
}
