package utils

import (
	"net"
	"strconv"
	"testing"
)

// holdUDPPort binds a UDP socket on an OS-assigned port and returns the port.
func holdUDPPort(t *testing.T) int {
	t.Helper()
	conn, err := net.ListenPacket("udp", ":0")
	if err != nil {
		t.Fatalf("cannot bind a UDP socket: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	port := conn.LocalAddr().(*net.UDPAddr).Port
	if port > 65000 {
		t.Skipf("port %d leaves no room for a scan range", port)
	}
	return port
}

// holdTCPPort binds a TCP listener on address (host only) and an OS-assigned
// port, and returns the port.
func holdTCPPort(t *testing.T, host string) int {
	t.Helper()
	listener, err := net.Listen("tcp", net.JoinHostPort(host, "0"))
	if err != nil {
		t.Skipf("cannot listen on %q: %v", host, err)
	}
	t.Cleanup(func() { listener.Close() })
	port := listener.Addr().(*net.TCPAddr).Port
	if port > 65000 {
		t.Skipf("port %d leaves no room for a scan range", port)
	}
	return port
}

func TestGetFirstAvailableUDPPortSkipsBoundPort(t *testing.T) {
	busy := holdUDPPort(t)

	got := GetFirstAvailableUDPPort(busy, busy+50)
	if got == "" {
		t.Fatalf("no port returned from %d-%d although most of the range is free", busy, busy+50)
	}
	if got == strconv.Itoa(busy) {
		t.Fatalf("returned UDP port %s, which is already bound", got)
	}

	conn, err := net.ListenPacket("udp", ":"+got)
	if err != nil {
		t.Fatalf("returned UDP port %s cannot be bound: %v", got, err)
	}
	conn.Close()
}

func TestGetFirstAvailableUDPPortReturnsEmptyWhenRangeIsTaken(t *testing.T) {
	busy := holdUDPPort(t)

	if got := GetFirstAvailableUDPPort(busy, busy); got != "" {
		t.Fatalf("expected no port when the only port in range is bound, got %s", got)
	}
}

func TestGetFirstAvailableTCPPortSkipsBoundPort(t *testing.T) {
	busy := holdTCPPort(t, "")

	got := GetFirstAvailableTCPPort(busy, busy+50)
	if got == "" {
		t.Fatalf("no port returned from %d-%d although most of the range is free", busy, busy+50)
	}
	if got == strconv.Itoa(busy) {
		t.Fatalf("returned TCP port %s, which is already bound", got)
	}

	listener, err := net.Listen("tcp", ":"+got)
	if err != nil {
		t.Fatalf("returned TCP port %s cannot be bound: %v", got, err)
	}
	listener.Close()
}

// A port held on another loopback address is invisible to a dial on 127.0.0.1
// but still blocks a bind on all interfaces, which is what the node does.
func TestGetFirstAvailableTCPPortSkipsPortHeldOnAnotherAddress(t *testing.T) {
	busy := holdTCPPort(t, "127.0.0.2")

	got := GetFirstAvailableTCPPort(busy, busy+50)
	if got == strconv.Itoa(busy) {
		t.Fatalf("returned TCP port %s, which is already bound on 127.0.0.2", got)
	}
}

func TestGetFirstAvailableTCPPortReturnsEmptyWhenRangeIsTaken(t *testing.T) {
	busy := holdTCPPort(t, "")

	if got := GetFirstAvailableTCPPort(busy, busy); got != "" {
		t.Fatalf("expected no port when the only port in range is bound, got %s", got)
	}
}
