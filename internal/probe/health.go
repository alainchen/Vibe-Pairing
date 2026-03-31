package probe

import (
	"context"
	"crypto/tls"
	"fmt"
	"sync"
	"time"

	"github.com/quic-go/quic-go"
)

// HealthStatus represents the current state of the friend's node.
type HealthStatus int

const (
	StatusOnline   HealthStatus = iota // Node is reachable and responsive
	StatusDegraded                     // Node is reachable but high latency (>500ms)
	StatusOffline                      // Node is unreachable
)

func (s HealthStatus) String() string {
	switch s {
	case StatusOnline:
		return "Online"
	case StatusDegraded:
		return "Degraded"
	case StatusOffline:
		return "Offline"
	default:
		return "Unknown"
	}
}

// HealthResult holds the result of a health check.
type HealthResult struct {
	Status  HealthStatus  `json:"status"`
	RTT     time.Duration `json:"rtt_ms"`
	Server  string        `json:"server"`
	Port    int           `json:"port"`
	Error   string        `json:"error,omitempty"`
	CheckAt time.Time     `json:"check_at"`
}

const (
	degradedThreshold = 500 * time.Millisecond
	healthTimeout     = 5 * time.Second
)

// CheckHealth performs a single health check against the friend's server.
// It uses quic-go to attempt a real QUIC handshake over UDP,
// matching Hysteria2's exact protocol requirements.
func CheckHealth(server string, port int, sni string) *HealthResult {
	result := &HealthResult{
		Server:  server,
		Port:    port,
		CheckAt: time.Now(),
	}

	addr := fmt.Sprintf("%s:%d", server, port)

	// Context for the QUIC dial timeout
	ctx, cancel := context.WithTimeout(context.Background(), healthTimeout)
	defer cancel()

	start := time.Now()

	// Perform a QUIC dial.
	// Even if ALPN or authentication fails later, a successful QUIC handshake 
	// proves the remote node is online and reachable via UDP + QUIC.
	conn, err := quic.DialAddr(ctx, addr, &tls.Config{
		InsecureSkipVerify: true,
		ServerName:         sni,
		NextProtos:         []string{"h3", "hysteria"},
	}, &quic.Config{
		HandshakeIdleTimeout: healthTimeout,
	})

	result.RTT = time.Since(start)

	if err != nil {
		// quic-go times out or fails
		result.Status = StatusOffline
		result.Error = err.Error()
		return result
	}
	defer conn.CloseWithError(0, "")

	if result.RTT > degradedThreshold {
		result.Status = StatusDegraded
	} else {
		result.Status = StatusOnline
	}

	return result
}

// HealthWatcher continuously monitors the friend's node health.
type HealthWatcher struct {
	server   string
	port     int
	sni      string
	interval time.Duration

	mu       sync.RWMutex
	latest   *HealthResult
	onChange func(old, new *HealthResult) // Callback when status changes

	stopCh chan struct{}
}

// NewHealthWatcher creates a new continuous health monitor.
func NewHealthWatcher(server string, port int, sni string, interval time.Duration) *HealthWatcher {
	if interval < 5*time.Second {
		interval = 5 * time.Second
	}
	return &HealthWatcher{
		server:   server,
		port:     port,
		sni:      sni,
		interval: interval,
		stopCh:   make(chan struct{}),
	}
}

// OnChange sets a callback that fires when the node status changes.
func (w *HealthWatcher) OnChange(fn func(old, new *HealthResult)) {
	w.onChange = fn
}

// Start begins continuous health monitoring in a goroutine.
func (w *HealthWatcher) Start() {
	go w.loop()
}

// Stop halts the health watcher.
func (w *HealthWatcher) Stop() {
	close(w.stopCh)
}

// Latest returns the most recent health check result.
func (w *HealthWatcher) Latest() *HealthResult {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.latest
}

func (w *HealthWatcher) loop() {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	// Immediate first check
	w.check()

	for {
		select {
		case <-ticker.C:
			w.check()
		case <-w.stopCh:
			return
		}
	}
}

func (w *HealthWatcher) check() {
	result := CheckHealth(w.server, w.port, w.sni)

	w.mu.Lock()
	old := w.latest
	w.latest = result
	w.mu.Unlock()

	if w.onChange != nil && old != nil && old.Status != result.Status {
		w.onChange(old, result)
	}
}
