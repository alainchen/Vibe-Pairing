package probe

import (
	"fmt"
	"net"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/AlainChen/vibe-pairing/internal/sysutil"
)

// MTUResult holds the results of an MTU probe.
type MTUResult struct {
	// Detected outer MTU of the current network path
	OuterMTU int `json:"outer_mtu"`
	// Recommended inner MTU for the nested tunnel
	// Calculated as: OuterMTU - overhead (80 bytes for Hysteria2/QUIC headers)
	InnerMTU int `json:"inner_mtu"`
	// Target host used for probing
	Target string `json:"target"`
}

const (
	// Overhead for Hysteria2 (QUIC + UDP + outer IP headers in nested scenario)
	// IPv4(20) + UDP(8) + QUIC(~40) + safety margin(12) = 80
	nestedOverhead = 80
	// Default MTU if detection fails
	defaultMTU = 1500
	// Minimum reasonable MTU
	minMTU = 576
	// Maximum MTU to test
	maxMTU = 1500
)

// DetectMTU probes the network path MTU using ICMP ping with Don't Fragment bit.
// It performs a binary search between minMTU and maxMTU to find the largest
// packet that can be sent without fragmentation.
//
// The target should be a reliable host (e.g., the company gateway or a public server).
// If target is empty, it defaults to "8.8.8.8".
func DetectMTU(target string) (*MTUResult, error) {
	if target == "" {
		target = "8.8.8.8"
	}

	// Verify target is reachable
	if err := quickPing(target); err != nil {
		return nil, fmt.Errorf("target %s unreachable: %w", target, err)
	}

	// Binary search for the maximum MTU
	low := minMTU
	high := maxMTU
	bestMTU := defaultMTU

	for low <= high {
		mid := (low + high) / 2
		// Ping payload = MTU - IP header (20) - ICMP header (8)
		payloadSize := mid - 28

		if payloadSize < 0 {
			low = mid + 1
			continue
		}

		if canSendWithoutFragment(target, payloadSize) {
			bestMTU = mid
			low = mid + 1
		} else {
			high = mid - 1
		}
	}

	innerMTU := bestMTU - nestedOverhead
	if innerMTU < minMTU {
		innerMTU = minMTU
	}

	return &MTUResult{
		OuterMTU: bestMTU,
		InnerMTU: innerMTU,
		Target:   target,
	}, nil
}

// canSendWithoutFragment sends a ping with the Don't Fragment bit set.
// Returns true if the packet was delivered without fragmentation.
func canSendWithoutFragment(target string, payloadSize int) bool {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		// Windows: ping -f -l <size> -n 1 -w 2000 <target>
		cmd = exec.Command("ping",
			"-f",                          // Don't Fragment
			"-l", strconv.Itoa(payloadSize), // Payload size
			"-n", "1",                     // Count
			"-w", "2000",                  // Timeout ms
			target,
		)
	case "linux":
		// Linux: ping -M do -s <size> -c 1 -W 2 <target>
		cmd = exec.Command("ping",
			"-M", "do",                    // Don't Fragment
			"-s", strconv.Itoa(payloadSize), // Payload size
			"-c", "1",                     // Count
			"-W", "2",                     // Timeout seconds
			target,
		)
	case "darwin":
		// macOS: ping -D -s <size> -c 1 -W 2000 <target>
		cmd = exec.Command("ping",
			"-D",                          // Don't Fragment
			"-s", strconv.Itoa(payloadSize), // Payload size
			"-c", "1",                     // Count
			"-W", "2000",                  // Timeout ms
			target,
		)
	default:
		return false
	}

	sysutil.HideCmdWindow(cmd)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return false
	}

	outputStr := strings.ToLower(string(output))
	// Check for fragmentation-needed errors
	if strings.Contains(outputStr, "fragmented") ||
		strings.Contains(outputStr, "frag needed") ||
		strings.Contains(outputStr, "too long") ||
		strings.Contains(outputStr, "message too long") {
		return false
	}

	// Check for successful reply
	return strings.Contains(outputStr, "reply from") || // Windows
		strings.Contains(outputStr, "bytes from") ||    // Linux/macOS
		strings.Contains(outputStr, "ttl=")
}

// quickPing does a simple connectivity check.
func quickPing(target string) error {
	// Try TCP connect first (more reliable than ICMP in corporate environments)
	conn, err := net.DialTimeout("tcp", target+":80", 3*time.Second)
	if err == nil {
		conn.Close()
		return nil
	}

	// Fall back to ICMP ping
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("ping", "-n", "1", "-w", "3000", target)
	default:
		cmd = exec.Command("ping", "-c", "1", "-W", "3", target)
	}

	sysutil.HideCmdWindow(cmd)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ping failed: %w", err)
	}
	return nil
}
