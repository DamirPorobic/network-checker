// Package probe measures reachability and latency to a target via a TCP
// connect attempt, which needs no elevated privileges on any OS.
package probe

import (
	"net"
	"strconv"
	"time"
)

type Result struct {
	OK        bool
	LatencyMs float64
	Err       error
}

// TCP dials host:port and reports whether the connection succeeded within
// timeout, along with how long the connect took.
func TCP(host string, port int, timeout time.Duration) Result {
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	start := time.Now()
	conn, err := net.DialTimeout("tcp", addr, timeout)
	elapsed := time.Since(start)
	if err != nil {
		return Result{OK: false, LatencyMs: 0, Err: err}
	}
	conn.Close()
	return Result{OK: true, LatencyMs: float64(elapsed.Microseconds()) / 1000.0}
}
