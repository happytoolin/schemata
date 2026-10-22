package velo

import (
	"net"
	"strings"
)

// The checks in this file match go-playground/validator v10.30.5. They call
// the same net functions. The host is always an IP address, so no DNS lookup
// occurs. A port can be a service name, such as http, which the system
// services database resolves.

// IPAddr accepts an IP address that net.ParseIP parses and
// net.ResolveIPAddr resolves.
func IPAddr(s string) bool { return net.ParseIP(s) != nil && resolveIP("ip", s) }

// IP4Addr accepts an IPv4 address, including IPv4-mapped IPv6, that
// net.ResolveIPAddr resolves. Unlike IPv4, it follows go-playground.
func IP4Addr(s string) bool {
	ip := net.ParseIP(s)
	return ip != nil && ip.To4() != nil && resolveIP("ip4", s)
}

// IP6Addr accepts an IPv6 address that is not IPv4-mapped and that
// net.ResolveIPAddr resolves.
func IP6Addr(s string) bool {
	ip := net.ParseIP(s)
	return ip != nil && ip.To4() == nil && resolveIP("ip6", s)
}

// TCPAddr accepts host:port with an IPv4 or IPv6 host that
// net.ResolveTCPAddr resolves. An IPv6 host is in brackets.
func TCPAddr(s string) bool { return (hostIPv4(s) || hostIPv6(s)) && resolveTCP("tcp", s) }

// TCP4Addr accepts host:port with an IPv4 host that net.ResolveTCPAddr
// resolves.
func TCP4Addr(s string) bool { return hostIPv4(s) && resolveTCP("tcp4", s) }

// TCP6Addr accepts [host]:port with an IPv6 host that net.ResolveTCPAddr
// resolves.
func TCP6Addr(s string) bool { return hostIPv6(s) && resolveTCP("tcp6", s) }

// UDPAddr accepts host:port with an IPv4 or IPv6 host that
// net.ResolveUDPAddr resolves. An IPv6 host is in brackets.
func UDPAddr(s string) bool { return (hostIPv4(s) || hostIPv6(s)) && resolveUDP("udp", s) }

// UDP4Addr accepts host:port with an IPv4 host that net.ResolveUDPAddr
// resolves.
func UDP4Addr(s string) bool { return hostIPv4(s) && resolveUDP("udp4", s) }

// UDP6Addr accepts [host]:port with an IPv6 host that net.ResolveUDPAddr
// resolves.
func UDP6Addr(s string) bool { return hostIPv6(s) && resolveUDP("udp6", s) }

// UnixAddr accepts what net.ResolveUnixAddr accepts. In Go 1.27 this is all
// text, including empty text.
func UnixAddr(s string) bool {
	_, err := net.ResolveUnixAddr("unix", s)
	return err == nil
}

// hostIPv4 reports whether the text before the last colon is an IPv4 address,
// as go-playground checks it.
func hostIPv4(s string) bool {
	if i := strings.LastIndexByte(s, ':'); i >= 0 {
		s = s[:i]
	}
	ip := net.ParseIP(s)
	return ip != nil && ip.To4() != nil
}

// hostIPv6 reports whether the text before the last colon, without brackets,
// is an IPv6 address, as go-playground checks it. go-playground panics for
// text that starts with "]:"; this check rejects it.
func hostIPv6(s string) bool {
	if i := strings.LastIndexByte(s, ':'); i > 1 && s[i-1] == ']' {
		s = s[1 : i-1]
	}
	ip := net.ParseIP(s)
	return ip != nil && ip.To4() == nil
}

func resolveIP(network, s string) bool {
	_, err := net.ResolveIPAddr(network, s)
	return err == nil
}

func resolveTCP(network, s string) bool {
	_, err := net.ResolveTCPAddr(network, s)
	return err == nil
}

func resolveUDP(network, s string) bool {
	_, err := net.ResolveUDPAddr(network, s)
	return err == nil
}
