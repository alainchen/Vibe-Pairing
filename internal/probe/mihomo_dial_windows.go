//go:build windows

package probe

import (
	"context"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"golang.org/x/sys/windows"
)

type namedPipeAddr string

func (a namedPipeAddr) Network() string { return "pipe" }
func (a namedPipeAddr) String() string  { return string(a) }

// namedPipeConn implements full-duplex overlapped I/O on a Windows named pipe
// so Go's http.Transport readLoop and writeLoop can run concurrently without
// deadlocking on synchronous pipe handle serialization.
type namedPipeConn struct {
	h      windows.Handle
	addr   namedPipeAddr
	mu     sync.Mutex
	closed bool
}

func (c *namedPipeConn) Read(b []byte) (int, error) {
	if len(b) == 0 {
		return 0, nil
	}
	ev, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return 0, err
	}
	defer windows.CloseHandle(ev)

	ov := windows.Overlapped{HEvent: ev}
	var n uint32
	err = windows.ReadFile(c.h, b, &n, &ov)
	if err == windows.ERROR_IO_PENDING {
		err = windows.GetOverlappedResult(c.h, &ov, &n, true)
	}
	if err != nil {
		if err == windows.ERROR_BROKEN_PIPE || err == windows.ERROR_PIPE_NOT_CONNECTED || err == windows.ERROR_HANDLE_EOF {
			return int(n), io.EOF
		}
		return int(n), err
	}
	if n == 0 {
		return 0, io.EOF
	}
	return int(n), nil
}

func (c *namedPipeConn) Write(b []byte) (int, error) {
	if len(b) == 0 {
		return 0, nil
	}
	ev, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return 0, err
	}
	defer windows.CloseHandle(ev)

	ov := windows.Overlapped{HEvent: ev}
	var n uint32
	err = windows.WriteFile(c.h, b, &n, &ov)
	if err == windows.ERROR_IO_PENDING {
		err = windows.GetOverlappedResult(c.h, &ov, &n, true)
	}
	if err != nil {
		return int(n), err
	}
	return int(n), nil
}

func (c *namedPipeConn) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	h := c.h
	c.mu.Unlock()

	_ = windows.CancelIoEx(h, nil)
	return windows.CloseHandle(h)
}

func (c *namedPipeConn) LocalAddr() net.Addr                { return c.addr }
func (c *namedPipeConn) RemoteAddr() net.Addr               { return c.addr }
func (c *namedPipeConn) SetDeadline(t time.Time) error      { return nil }
func (c *namedPipeConn) SetReadDeadline(t time.Time) error  { return nil }
func (c *namedPipeConn) SetWriteDeadline(t time.Time) error { return nil }

func dialLocalIPC(ctx context.Context, pipePath string) (net.Conn, error) {
	pathPtr, err := windows.UTF16PtrFromString(pipePath)
	if err != nil {
		return nil, fmt.Errorf("invalid pipe path %q: %w", pipePath, err)
	}

	deadline := time.Now().Add(3 * time.Second)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}

	for {
		handle, err := windows.CreateFile(
			pathPtr,
			windows.GENERIC_READ|windows.GENERIC_WRITE,
			0,
			nil,
			windows.OPEN_EXISTING,
			windows.FILE_FLAG_OVERLAPPED,
			0,
		)
		if err == nil {
			return &namedPipeConn{h: handle, addr: namedPipeAddr(pipePath)}, nil
		}

		if err == windows.ERROR_PIPE_BUSY && time.Now().Before(deadline) {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(50 * time.Millisecond):
				continue
			}
		}

		return nil, fmt.Errorf("open named pipe %s: %w", pipePath, err)
	}
}
