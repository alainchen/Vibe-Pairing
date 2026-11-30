//go:build !windows

package probe

import (
	"context"
	"net"
	"time"
)

func dialLocalIPC(ctx context.Context, socketPath string) (net.Conn, error) {
	d := net.Dialer{Timeout: 3 * time.Second}
	return d.DialContext(ctx, "unix", socketPath)
}
