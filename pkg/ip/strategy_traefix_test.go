package ip

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRemoteAddrStrategy_IPv4Subnet(t *testing.T) {
	testCases := []struct {
		desc       string
		remoteAddr string
		ipv4Subnet *int
		ipv6Subnet *int
		expected   string
	}{
		{
			desc:       "IPv4 truncated to /24",
			remoteAddr: "203.0.113.42:4242",
			ipv4Subnet: new(24),
			expected:   "203.0.113.0",
		},
		{
			desc:       "IPv4 truncated to /28",
			remoteAddr: "203.0.113.42:4242",
			ipv4Subnet: new(28),
			expected:   "203.0.113.32",
		},
		{
			desc:       "IPv4 kept with /32",
			remoteAddr: "203.0.113.42:4242",
			ipv4Subnet: new(32),
			expected:   "203.0.113.42",
		},
		{
			desc:       "IPv4-mapped IPv6 grouped as IPv4",
			remoteAddr: "[::ffff:203.0.113.42]:4242",
			ipv4Subnet: new(24),
			ipv6Subnet: new(64),
			expected:   "203.0.113.0",
		},
		{
			desc:       "IPv6 untouched by the IPv4 subnet",
			remoteAddr: "[2001:db8:1:2::1]:4242",
			ipv4Subnet: new(24),
			expected:   "2001:db8:1:2::1",
		},
		{
			desc:       "IPv6 truncated with both subnets",
			remoteAddr: "[2001:db8:1:2::1]:4242",
			ipv4Subnet: new(24),
			ipv6Subnet: new(48),
			expected:   "2001:db8:1::",
		},
		{
			desc:       "IPv4 untouched by the IPv6 subnet",
			remoteAddr: "203.0.113.42:4242",
			ipv6Subnet: new(48),
			expected:   "203.0.113.42",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			strategy := RemoteAddrStrategy{IPv4Subnet: test.ipv4Subnet, IPv6Subnet: test.ipv6Subnet}
			req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1", nil)
			req.RemoteAddr = test.remoteAddr

			assert.Equal(t, test.expected, strategy.GetIP(req))
		})
	}
}

func TestDepthStrategy_IPv4Subnet(t *testing.T) {
	testCases := []struct {
		desc       string
		xff        string
		ipv4Subnet *int
		expected   string
	}{
		{
			desc:       "IPv4 truncated to /24",
			xff:        "198.51.100.7, 203.0.113.42, 10.0.0.1",
			ipv4Subnet: new(24),
			expected:   "203.0.113.0",
		},
		{
			desc:       "invalid IP returned unchanged",
			xff:        "198.51.100.7, not-an-ip, 10.0.0.1",
			ipv4Subnet: new(24),
			expected:   "not-an-ip",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			strategy := DepthStrategy{Depth: 2, IPv4Subnet: test.ipv4Subnet}
			req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1", nil)
			req.Header.Set(xForwardedFor, test.xff)

			assert.Equal(t, test.expected, strategy.GetIP(req))
		})
	}
}
