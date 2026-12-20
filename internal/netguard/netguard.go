// Package netguard enforces the daemon's network rules: it only connects
// out to loopback, and only listens on loopback or private home-network
// addresses. It works on literal IP addresses only and never resolves a
// DNS name.
package netguard

import (
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"strconv"
)

// CheckListen accepts a host:port to listen on. The host must be a literal
// loopback or private (RFC 1918, IPv6 unique local, link-local) address,
// never a wildcard and never a public address.
func CheckListen(addr string) error {
	ip, err := hostIP(addr)
	if err != nil {
		return err
	}
	if ip.IsUnspecified() {
		return fmt.Errorf("netguard: refusing to listen on the wildcard address %s", ip)
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() {
		return nil
	}
	return fmt.Errorf("netguard: refusing to listen on the public address %s", ip)
}

// CheckDial accepts a host:port to connect out to. The host must be a
// literal loopback address.
func CheckDial(addr string) error {
	ip, err := hostIP(addr)
	if err != nil {
		return err
	}
	if !ip.IsLoopback() {
		return fmt.Errorf("netguard: refusing to connect to %s: only loopback is allowed", ip)
	}
	return nil
}

// CheckDialURL is CheckDial for a ws:// or http:// style URL.
func CheckDialURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("netguard: bad URL: %w", err)
	}
	host := u.Host
	if u.Port() == "" {
		host = net.JoinHostPort(u.Hostname(), "80")
	}
	return CheckDial(host)
}

func hostIP(addr string) (netip.Addr, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return netip.Addr{}, fmt.Errorf("netguard: %q is not host:port: %w", addr, err)
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return netip.Addr{}, fmt.Errorf("netguard: bad port in %q", addr)
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return netip.Addr{}, fmt.Errorf("netguard: %q is not a literal IP address (names are never resolved)", host)
	}
	return ip, nil
}
