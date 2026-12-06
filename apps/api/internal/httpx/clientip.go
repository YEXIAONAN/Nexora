// Package httpx contains transport-level helpers shared by HTTP handlers:
// the error envelope, JSON responses, request-scoped error mapping and client
// address resolution.
package httpx

import (
	"fmt"
	"net"
	"net/http"
	"strings"
)

// ClientIPResolver turns the direct peer address of a request into the
// originating client address.
//
// The API is normally published behind a reverse proxy, so r.RemoteAddr is the
// proxy and every request would otherwise share one address. That breaks two
// things at once: per-client rate limiting degenerates into "one bucket for the
// whole internet", and audit records lose their origin.
//
// Forwarded headers are only consulted when the direct peer is an explicitly
// trusted proxy. Trusting them unconditionally would let any client forge its
// own address and evade rate limits, so an empty trust list means "ignore
// forwarded headers entirely".
type ClientIPResolver struct {
	trusted []*net.IPNet
}

// NewClientIPResolver builds a resolver from CIDR blocks. Bare addresses are
// accepted and treated as single-host blocks. An empty list builds a resolver
// that always reports the direct peer.
func NewClientIPResolver(specs []string) (*ClientIPResolver, error) {
	resolver := &ClientIPResolver{}
	for _, spec := range specs {
		spec = strings.TrimSpace(spec)
		if spec == "" {
			continue
		}
		if !strings.Contains(spec, "/") {
			ip := net.ParseIP(spec)
			if ip == nil {
				return nil, fmt.Errorf("trusted proxy %q is not an IP address or CIDR block", spec)
			}
			if ip.To4() != nil {
				spec += "/32"
			} else {
				spec += "/128"
			}
		}
		_, block, err := net.ParseCIDR(spec)
		if err != nil {
			return nil, fmt.Errorf("trusted proxy %q is not a valid CIDR block", spec)
		}
		resolver.trusted = append(resolver.trusted, block)
	}
	return resolver, nil
}

// TrustsProxy reports whether the resolver has any trusted proxy configured.
func (r *ClientIPResolver) TrustsProxy() bool {
	return r != nil && len(r.trusted) > 0
}

// Resolve returns the client address for a request that arrived from peer.
// A malformed or missing peer address yields an empty string, which callers
// treat as "unknown" rather than inventing an identity.
func (r *ClientIPResolver) Resolve(peer string, header http.Header) string {
	host := peerHost(peer)
	ip := net.ParseIP(host)
	if ip == nil {
		return ""
	}
	if !r.trusts(ip) {
		return ip.String()
	}
	if client := forwardedClient(header, r); client != nil {
		return client.String()
	}
	return ip.String()
}

func (r *ClientIPResolver) trusts(ip net.IP) bool {
	if r == nil {
		return false
	}
	for _, block := range r.trusted {
		if block.Contains(ip) {
			return true
		}
	}
	return false
}

// forwardedClient walks X-Forwarded-For from right to left and returns the
// first address that is not itself a trusted proxy.
//
// Right-to-left is what makes the header safe to use. A client may send its own
// X-Forwarded-For, and a well-behaved proxy appends to it rather than replacing
// it, so the attacker-controlled entries are on the left and the proxies that
// actually handled the request are on the right. Reading left-to-right would
// hand the attacker their own forged value.
func forwardedClient(header http.Header, r *ClientIPResolver) net.IP {
	raw := header.Get("X-Forwarded-For")
	entries := make([]string, 0, 4)
	if raw != "" {
		entries = strings.Split(raw, ",")
	}
	for i := len(entries) - 1; i >= 0; i-- {
		entry := strings.TrimSpace(entries[i])
		if entry == "" {
			continue
		}
		ip := parseForwardedIP(entry)
		if ip == nil {
			// A malformed hop invalidates the chain; do not guess past it.
			break
		}
		if !r.trusts(ip) {
			return ip
		}
	}
	if ip := parseForwardedIP(strings.TrimSpace(header.Get("X-Real-IP"))); ip != nil && !r.trusts(ip) {
		return ip
	}
	return nil
}

// parseForwardedIP accepts a bare address or an address with an optional port.
func parseForwardedIP(value string) net.IP {
	if host, _, err := net.SplitHostPort(value); err == nil {
		value = host
	}
	value = strings.Trim(value, "[]")
	return net.ParseIP(value)
}

func peerHost(addr string) string {
	if host, _, err := net.SplitHostPort(addr); err == nil {
		return strings.Trim(host, "[]")
	}
	return strings.Trim(addr, "[]")
}
