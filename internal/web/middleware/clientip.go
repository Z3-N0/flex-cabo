package middleware

import (
	"net"
	"net/http"
	"net/netip"
)

// ClientIP returns the client's IP.
func ClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	if addr, err := netip.ParseAddr(host); err == nil && addr.IsLoopback() {
		if cf, err := netip.ParseAddr(r.Header.Get("CF-Connecting-IP")); err == nil {
			return cf.String()
		}
	}
	return host
}
