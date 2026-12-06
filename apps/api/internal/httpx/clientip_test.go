package httpx

import (
	"net/http"
	"testing"
)

func headerWith(values map[string]string) http.Header {
	header := http.Header{}
	for name, value := range values {
		header.Set(name, value)
	}
	return header
}

func TestClientIPIgnoresForwardedHeadersWithoutTrustedProxy(t *testing.T) {
	resolver, err := NewClientIPResolver(nil)
	if err != nil {
		t.Fatalf("new resolver: %v", err)
	}
	header := headerWith(map[string]string{
		"X-Forwarded-For": "203.0.113.9",
		"X-Real-IP":       "203.0.113.9",
	})
	if got := resolver.Resolve("198.51.100.4:1234", header); got != "198.51.100.4" {
		t.Fatalf("client ip = %q, want the direct peer 198.51.100.4", got)
	}
}

func TestClientIPIgnoresForwardedHeadersFromUntrustedPeer(t *testing.T) {
	resolver, err := NewClientIPResolver([]string{"10.0.0.0/8"})
	if err != nil {
		t.Fatalf("new resolver: %v", err)
	}
	// The peer is not a trusted proxy, so a client-supplied header must not be
	// believed even though a trust list exists.
	header := headerWith(map[string]string{"X-Forwarded-For": "203.0.113.9"})
	if got := resolver.Resolve("198.51.100.4:1234", header); got != "198.51.100.4" {
		t.Fatalf("client ip = %q, want the direct peer 198.51.100.4", got)
	}
}

func TestClientIPUsesForwardedChainFromTrustedPeer(t *testing.T) {
	tests := []struct {
		name    string
		trusted []string
		peer    string
		xff     string
		realIP  string
		want    string
	}{
		{
			name:    "single hop",
			trusted: []string{"172.16.0.0/12"},
			peer:    "172.18.0.5:51000",
			xff:     "203.0.113.9",
			want:    "203.0.113.9",
		},
		{
			name:    "spoofed prefix must be ignored",
			trusted: []string{"172.16.0.0/12"},
			peer:    "172.18.0.5:51000",
			xff:     "6.6.6.6, 203.0.113.9",
			want:    "203.0.113.9",
		},
		{
			name:    "chain of trusted proxies resolves the outermost client",
			trusted: []string{"172.16.0.0/12", "10.0.0.0/8"},
			peer:    "172.18.0.5:51000",
			xff:     "203.0.113.9, 10.0.0.2",
			want:    "203.0.113.9",
		},
		{
			name:    "malformed hop stops the walk instead of guessing",
			trusted: []string{"172.16.0.0/12"},
			peer:    "172.18.0.5:51000",
			xff:     "6.6.6.6, not-an-ip",
			want:    "172.18.0.5",
		},
		{
			name:    "real ip fallback when no chain is present",
			trusted: []string{"172.16.0.0/12"},
			peer:    "172.18.0.5:51000",
			realIP:  "203.0.113.9",
			want:    "203.0.113.9",
		},
		{
			name:    "real ip with a port is accepted",
			trusted: []string{"172.16.0.0/12"},
			peer:    "172.18.0.5:51000",
			realIP:  "203.0.113.9:4321",
			want:    "203.0.113.9",
		},
		{
			name:    "ipv6 peer is normalized",
			trusted: nil,
			peer:    "[2001:db8::1]:51000",
			want:    "2001:db8::1",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resolver, err := NewClientIPResolver(tc.trusted)
			if err != nil {
				t.Fatalf("new resolver: %v", err)
			}
			header := http.Header{}
			if tc.xff != "" {
				header.Set("X-Forwarded-For", tc.xff)
			}
			if tc.realIP != "" {
				header.Set("X-Real-IP", tc.realIP)
			}
			if got := resolver.Resolve(tc.peer, header); got != tc.want {
				t.Fatalf("client ip = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestClientIPReportsUnknownForMalformedPeer(t *testing.T) {
	resolver, err := NewClientIPResolver(nil)
	if err != nil {
		t.Fatalf("new resolver: %v", err)
	}
	// No valid address must not be invented: callers treat "" as unknown.
	if got := resolver.Resolve("", http.Header{}); got != "" {
		t.Fatalf("client ip = %q, want empty", got)
	}
}

func TestNewClientIPResolverRejectsInvalidSpecs(t *testing.T) {
	for _, spec := range []string{"proxy.internal", "10.0.0.0/99", "10.0.0.0/8/9"} {
		if _, err := NewClientIPResolver([]string{spec}); err == nil {
			t.Fatalf("spec %q was accepted, want an error", spec)
		}
	}
}

func TestNewClientIPResolverNormalizesBareAddresses(t *testing.T) {
	resolver, err := NewClientIPResolver([]string{"10.1.2.3", "2001:db8::1"})
	if err != nil {
		t.Fatalf("new resolver: %v", err)
	}
	if !resolver.TrustsProxy() {
		t.Fatal("TrustsProxy = false, want true")
	}
	if got := resolver.Resolve("10.1.2.3:9000", headerWith(map[string]string{"X-Forwarded-For": "203.0.113.9"})); got != "203.0.113.9" {
		t.Fatalf("client ip = %q, want 203.0.113.9", got)
	}
	if got := resolver.Resolve("[2001:db8::1]:9000", headerWith(map[string]string{"X-Forwarded-For": "203.0.113.9"})); got != "203.0.113.9" {
		t.Fatalf("client ip = %q, want 203.0.113.9", got)
	}
}
