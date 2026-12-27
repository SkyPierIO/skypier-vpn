package utils

import (
	"io"
	"net"
	"net/http"
	"strconv"
)

func GetPublicIPv4Address() string {
	req, err := http.Get("https://whatismyip.akamai.com/")
	if err != nil {
		return err.Error()
	}
	defer req.Body.Close()
	body, err := io.ReadAll(req.Body)
	if err != nil {
		return err.Error()
	}
	return string(body)
}

// GetFirstAvailableTCPPort returns the first port in [first, last] that a TCP
// listener can bind on all interfaces, or "" when every port in the range is
// taken. Availability is tested by binding, because a failed dial only says that
// nothing answers on 127.0.0.1, not that the port is free.
func GetFirstAvailableTCPPort(first int, last int) string {
	for port := first; port <= last; port++ {
		p := strconv.Itoa(port)
		listener, err := net.Listen("tcp", net.JoinHostPort("", p))
		if err != nil {
			continue
		}
		listener.Close()
		return p
	}
	return ""
}

// GetFirstAvailableUDPPort returns the first port in [first, last] that a UDP
// socket can bind on all interfaces, or "" when every port in the range is
// taken. UDP is connectionless, so dialing never reveals whether a port is in
// use; the only reliable check is to bind.
func GetFirstAvailableUDPPort(first int, last int) string {
	for port := first; port <= last; port++ {
		p := strconv.Itoa(port)
		conn, err := net.ListenPacket("udp", net.JoinHostPort("", p))
		if err != nil {
			continue
		}
		conn.Close()
		return p
	}
	return ""
}
