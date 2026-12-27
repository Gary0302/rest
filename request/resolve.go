package request

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Resolver is config's resolve: where to connect to instead of a host. Only the
// address dialed changes, so the url, Host header, and tls (sni and
// verification) still use the host's name.
type Resolver map[string]string

// ParseResolver checks config's resolve, keys are "host" (any port) or
// "host:port", and values are "address" (the same port) or "address:port"
func ParseResolver(resolve map[string]string) (Resolver, error) {
	r := make(Resolver, len(resolve))
	for from, to := range resolve {
		host, port, err := splitAddr(from)
		if err != nil {
			return nil, fmt.Errorf("resolve: %w", err)
		}
		toHost, toPort, err := splitAddr(to)
		if err != nil {
			return nil, fmt.Errorf("resolve %q: %w", from, err)
		}
		key := net.JoinHostPort(strings.ToLower(host), port)
		if _, ok := r[key]; ok {
			return nil, fmt.Errorf("resolve: %q is set more than once", from)
		}
		r[key] = net.JoinHostPort(toHost, toPort)
	}
	return r, nil
}

// splitAddr splits "host" or "host:port", port is empty without one. An ipv6
// address only needs brackets with a port.
func splitAddr(addr string) (host, port string, err error) {
	host = addr
	if ip, err := netip.ParseAddr(strings.TrimSuffix(strings.TrimPrefix(addr, "["), "]")); err == nil {
		return ip.String(), "", nil
	}
	if strings.Contains(addr, ":") {
		if host, port, err = net.SplitHostPort(addr); err != nil {
			return "", "", fmt.Errorf("invalid address %q, should be host or host:port", addr)
		}
		if n, err := strconv.ParseUint(port, 10, 16); err != nil || n == 0 {
			return "", "", fmt.Errorf("invalid port in %q, should be host or host:port", addr)
		}
	}
	if host == "" || strings.ContainsAny(host, "/ ") {
		return "", "", fmt.Errorf("invalid address %q, should be host or host:port", addr)
	}
	return host, port, nil
}

// Addr is the address to connect to for addr (host:port), ok is false when it
// isn't in resolve. "host:port" wins over "host".
func (r Resolver) Addr(addr string) (to string, ok bool) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return addr, false
	}
	host = strings.ToLower(host)
	if to, ok = r[net.JoinHostPort(host, port)]; !ok {
		if to, ok = r[net.JoinHostPort(host, "")]; !ok {
			return addr, false
		}
	}
	if toHost, toPort, _ := net.SplitHostPort(to); toPort == "" {
		to = net.JoinHostPort(toHost, port)
	}
	return to, true
}

// URLAddr is Addr for a url's host, with its scheme's port if it has none
func (r Resolver) URLAddr(u *url.URL) (to string, ok bool) {
	port := u.Port()
	if port == "" {
		port = "80"
		if u.Scheme == "https" || u.Scheme == "wss" {
			port = "443"
		}
	}
	return r.Addr(net.JoinHostPort(u.Hostname(), port))
}

// DialContext connects to addr, or where resolve says it is
func (r Resolver) DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	addr, _ = r.Addr(addr)
	// the same as http.DefaultTransport's
	d := net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}
	return d.DialContext(ctx, network, addr)
}

// Proxy is http.ProxyFromEnvironment, except for hosts in resolve: a proxy
// would look them up itself
func (r Resolver) Proxy(req *http.Request) (*url.URL, error) {
	if _, ok := r.URLAddr(req.URL); ok {
		return nil, nil
	}
	return http.ProxyFromEnvironment(req)
}
