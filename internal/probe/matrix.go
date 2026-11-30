package probe

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// MatrixOptions configures a multi-relay × multi-protocol matrix probe.
type MatrixOptions struct {
	GroupFilter string // Optional case-insensitive substring filter on group names
	TestURL     string // URL for Mihomo delay test (default: gstatic generate_204)
	TimeoutMs   int    // Per-node timeout in ms (default: 3000)
	Concurrency int    // Max concurrent delay probes (default: 6)
}

// NodeProbeResult holds the live probe result for a single leaf proxy node.
type NodeProbeResult struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Active   bool   `json:"active"` // true if currently selected (`now`) in this group
	OK       bool   `json:"ok"`
	DelayMs  int    `json:"delay_ms"`
	Error    string `json:"error,omitempty"`
	Protocol string `json:"protocol,omitempty"`
}

// GroupMatrix summarizes all leaf paths inside a Clash/Mihomo proxy group.
type GroupMatrix struct {
	Name       string            `json:"name"`
	Type       string            `json:"type"` // URLTest, Selector, Fallback, ...
	ActiveNow  string            `json:"active_now"`
	ActiveLeaf string            `json:"active_leaf"`
	TotalNodes int               `json:"total_nodes"`
	AliveNodes int               `json:"alive_nodes"`
	Nodes      []NodeProbeResult `json:"nodes"`
}

// MatrixReport is the complete multi-group matrix health report.
type MatrixReport struct {
	Endpoint    string        `json:"endpoint"`
	CoreVersion string        `json:"core_version"`
	TestURL     string        `json:"test_url"`
	CheckedAt   time.Time     `json:"checked_at"`
	Groups      []GroupMatrix `json:"groups"`
	Diagnoses   []string      `json:"diagnoses,omitempty"`
}

// ProbeMatrix probes every leaf proxy node across active Clash/Mihomo proxy groups
// and produces diagnostic insights (e.g. residential exit / backhaul outage vs single-protocol blocking).
func ProbeMatrix(ctx context.Context, client *MihomoClient, opts MatrixOptions) (*MatrixReport, error) {
	if opts.TestURL == "" {
		opts.TestURL = "https://www.gstatic.com/generate_204"
	}
	if opts.TimeoutMs <= 0 {
		opts.TimeoutMs = 3000
	}
	if opts.Concurrency <= 0 {
		opts.Concurrency = 6
	}

	ver, err := client.Version(ctx)
	if err != nil {
		return nil, fmt.Errorf("connect to Mihomo controller (%s): %w", client.Endpoint(), err)
	}

	proxies, err := client.GetProxies(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch proxies: %w", err)
	}

	// Select user-defined proxy groups that directly hold at least one concrete leaf proxy node
	var groupNames []string
	for name, p := range proxies {
		if !p.IsGroup() || strings.EqualFold(name, "GLOBAL") {
			continue
		}
		if opts.GroupFilter != "" && !strings.Contains(strings.ToLower(name), strings.ToLower(opts.GroupFilter)) {
			continue
		}
		// Include groups that have direct leaf proxies (avoid repeating wrapper select groups unless filtered)
		if opts.GroupFilter != "" || hasDirectLeafNodes(p, proxies) {
			groupNames = append(groupNames, name)
		}
	}

	// Deterministic ordering: URLTest / Fallback groups first, then alphabetical
	sort.Slice(groupNames, func(i, j int) bool {
		pi, pj := proxies[groupNames[i]], proxies[groupNames[j]]
		ri, rj := groupTypeRank(pi.Type), groupTypeRank(pj.Type)
		if ri != rj {
			return ri < rj
		}
		return groupNames[i] < groupNames[j]
	})

	// Collect unique leaf nodes to probe once (avoid redundant probes when a node appears in multiple groups)
	uniqueLeaves := make(map[string]ProxyInfo)
	for _, gName := range groupNames {
		g := proxies[gName]
		for _, member := range g.All {
			mp, ok := proxies[member]
			if !ok || mp.IsGroup() || mp.IsBuiltin() {
				continue
			}
			uniqueLeaves[member] = mp
		}
	}

	// Probe all unique leaf nodes concurrently with bounded semaphore
	type probeOutcome struct {
		delay int
		err   error
	}
	outcomes := make(map[string]probeOutcome, len(uniqueLeaves))
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, opts.Concurrency)

	for name := range uniqueLeaves {
		wg.Add(1)
		go func(nodeName string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			nodeCtx, cancel := context.WithTimeout(ctx, time.Duration(opts.TimeoutMs+1500)*time.Millisecond)
			defer cancel()
			delay, err := client.TestProxyDelay(nodeCtx, nodeName, opts.TestURL, opts.TimeoutMs)

			mu.Lock()
			outcomes[nodeName] = probeOutcome{delay: delay, err: err}
			mu.Unlock()
		}(name)
	}
	wg.Wait()

	// Assemble group matrices
	report := &MatrixReport{
		Endpoint:    client.Endpoint(),
		CoreVersion: ver.Version,
		TestURL:     opts.TestURL,
		CheckedAt:   time.Now(),
	}

	for _, gName := range groupNames {
		g := proxies[gName]
		_, leaf := ResolveGroupLeaf(proxies, gName)
		gm := GroupMatrix{
			Name:       gName,
			Type:       g.Type,
			ActiveNow:  g.Now,
			ActiveLeaf: leaf,
		}

		for _, member := range g.All {
			mp, ok := proxies[member]
			if !ok || mp.IsGroup() || mp.IsBuiltin() {
				continue
			}
			out := outcomes[member]
			res := NodeProbeResult{
				Name:     member,
				Type:     mp.Type,
				Protocol: normalizeProtocolName(mp.Type),
				Active:   member == g.Now || member == leaf,
			}
			if out.err == nil && out.delay > 0 {
				res.OK = true
				res.DelayMs = out.delay
				gm.AliveNodes++
			} else if out.err != nil {
				res.Error = out.err.Error()
			}
			gm.TotalNodes++
			gm.Nodes = append(gm.Nodes, res)
		}

		if gm.TotalNodes > 0 {
			report.Groups = append(report.Groups, gm)
		}
	}

	report.Diagnoses = diagnoseMatrix(report.Groups)
	return report, nil
}

func hasDirectLeafNodes(g ProxyInfo, proxies map[string]ProxyInfo) bool {
	for _, member := range g.All {
		if mp, ok := proxies[member]; ok && !mp.IsGroup() && !mp.IsBuiltin() {
			return true
		}
	}
	return false
}

func groupTypeRank(t string) int {
	switch strings.ToLower(t) {
	case "urltest":
		return 0
	case "fallback":
		return 1
	case "loadbalance":
		return 2
	case "selector":
		return 3
	default:
		return 4
	}
}

func normalizeProtocolName(t string) string {
	switch strings.ToLower(t) {
	case "vless":
		return "VLESS"
	case "anytls":
		return "AnyTLS"
	case "hysteria2":
		return "Hysteria2"
	case "vmess":
		return "VMess"
	case "trojan":
		return "Trojan"
	case "shadowsocks", "ss":
		return "Shadowsocks"
	case "wireguard":
		return "WireGuard"
	default:
		return t
	}
}

// diagnoseMatrix analyzes cross-group and cross-protocol failure patterns.
func diagnoseMatrix(groups []GroupMatrix) []string {
	var diagnoses []string

	var deadGroups []string
	var healthyGroups []string
	protoTotal := make(map[string]int)
	protoAlive := make(map[string]int)
	seenNode := make(map[string]bool)

	for _, g := range groups {
		if g.TotalNodes == 0 {
			continue
		}
		if g.AliveNodes == 0 {
			deadGroups = append(deadGroups, g.Name)
		} else {
			healthyGroups = append(healthyGroups, g.Name)
		}

		for _, n := range g.Nodes {
			if seenNode[n.Name] {
				continue
			}
			seenNode[n.Name] = true
			if n.Protocol != "" {
				protoTotal[n.Protocol]++
				if n.OK {
					protoAlive[n.Protocol]++
				}
			}
		}
	}

	// Pattern 1: One group completely down while another group on the same relay fleet is healthy
	// -> classic sign of upstream residential exit / WireGuard backhaul failure!
	if len(deadGroups) > 0 && len(healthyGroups) > 0 {
		for _, dg := range deadGroups {
			diagnoses = append(diagnoses, fmt.Sprintf(
				"All paths in group %q failed while %q is healthy — check the dedicated upstream exit node or backhaul tunnel (e.g. residential host / WireGuard)",
				dg, healthyGroups[0],
			))
		}
	} else if len(deadGroups) > 0 && len(healthyGroups) == 0 {
		diagnoses = append(diagnoses, "All probed proxy groups failed — check local network connectivity or relay VPS reachability")
	}

	// Pattern 2: An entire protocol is dead across all nodes while another protocol is alive
	var deadProtos, aliveProtos []string
	for proto, total := range protoTotal {
		if total > 0 && protoAlive[proto] == 0 {
			deadProtos = append(deadProtos, proto)
		} else if protoAlive[proto] > 0 {
			aliveProtos = append(aliveProtos, proto)
		}
	}
	sort.Strings(deadProtos)
	sort.Strings(aliveProtos)
	if len(deadProtos) > 0 && len(aliveProtos) > 0 {
		diagnoses = append(diagnoses, fmt.Sprintf(
			"Protocol(s) %s failed on all nodes while %s succeeded — possible ISP QoS/DPI throttling on %s",
			strings.Join(deadProtos, ", "), strings.Join(aliveProtos, ", "), strings.Join(deadProtos, ", "),
		))
	}

	// Pattern 3: Active selected node is dead while backup nodes in the same group are healthy
	for _, g := range groups {
		if g.AliveNodes == 0 {
			continue
		}
		for _, n := range g.Nodes {
			if n.Active && !n.OK {
				diagnoses = append(diagnoses, fmt.Sprintf(
					"Active node %q in group %q is unreachable (%d/%d backups alive) — trigger url-test or switch node",
					n.Name, g.Name, g.AliveNodes, g.TotalNodes,
				))
			}
		}
	}

	return diagnoses
}
