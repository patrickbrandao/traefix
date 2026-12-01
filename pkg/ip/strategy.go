package ip

import (
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"
)

const (
	xForwardedFor = "X-Forwarded-For"
)

// Strategy a strategy for IP selection.
type Strategy interface {
	GetIP(req *http.Request) string
}

// RemoteAddrStrategy a strategy that always return the remote address.
type RemoteAddrStrategy struct {
	// IPv4Subnet instructs the strategy to return the first IP of the subnet where an IPv4 belongs (Traefix).
	IPv4Subnet *int
	// IPv6Subnet instructs the strategy to return the first IP of the subnet where IP belongs.
	IPv6Subnet *int
}

// GetIP returns the selected IP.
func (s *RemoteAddrStrategy) GetIP(req *http.Request) string {
	ip, _, err := net.SplitHostPort(req.RemoteAddr)
	if err != nil {
		return req.RemoteAddr
	}

	return subnetIP(ip, s.IPv4Subnet, s.IPv6Subnet)
}

// DepthStrategy a strategy based on the depth inside the X-Forwarded-For from right to left.
type DepthStrategy struct {
	Depth int
	// IPv4Subnet instructs the strategy to return the first IP of the subnet where an IPv4 belongs (Traefix).
	IPv4Subnet *int
	// IPv6Subnet instructs the strategy to return the first IP of the subnet where IP belongs.
	IPv6Subnet *int
}

// GetIP returns the selected IP.
func (s *DepthStrategy) GetIP(req *http.Request) string {
	xff := req.Header.Get(xForwardedFor)
	xffs := strings.Split(xff, ",")

	if len(xffs) < s.Depth {
		return ""
	}

	ip := strings.TrimSpace(xffs[len(xffs)-s.Depth])

	return subnetIP(ip, s.IPv4Subnet, s.IPv6Subnet)
}

// PoolStrategy is a strategy based on an IP Checker.
// It allows to check whether addresses are in a given pool of IPs.
type PoolStrategy struct {
	Checker *Checker
}

// GetIP checks the list of Forwarded IPs (most recent first) against the
// Checker pool of IPs. It returns the first IP that is not in the pool.
// When every forwarded IP is in the pool, or there is none, it returns the
// remote address if it is not in the pool, or the empty string otherwise.
func (s *PoolStrategy) GetIP(req *http.Request) string {
	if s.Checker == nil {
		return ""
	}

	xff := req.Header.Get(xForwardedFor)
	xffs := strings.Split(xff, ",")

	for _, v := range slices.Backward(xffs) {
		xffTrimmed := strings.TrimSpace(v)
		if len(xffTrimmed) == 0 {
			continue
		}
		if contain, _ := s.Checker.Contains(xffTrimmed); !contain {
			return xffTrimmed
		}
	}

	// The remote address is the hop closest to Traefik: when it is not in the pool, it is the client,
	// e.g. a direct connection without X-Forwarded-For.
	// When it is in the pool (a trusted proxy), it must never be used as the client IP,
	// otherwise every request relayed by that proxy without a usable X-Forwarded-For would be attributed to it.
	remoteIP := (&RemoteAddrStrategy{}).GetIP(req)
	if contain, _ := s.Checker.Contains(remoteIP); !contain {
		return remoteIP
	}

	return ""
}

// MaskIP truncates ip to the prefix length configured for its address family.
// It returns ip unchanged on a parse failure or when the matching subnet is <= 0.
func MaskIP(ip string, ipv4Subnet, ipv6Subnet int) string {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return ip
	}

	// Normalize 4-in-6 addresses so the family detection below is accurate.
	addr = addr.Unmap()

	subnet := ipv4Subnet
	if addr.Is6() {
		subnet = ipv6Subnet
	}

	if subnet <= 0 {
		return ip
	}

	prefix, err := addr.Prefix(subnet)
	if err != nil {
		return ip
	}

	return prefix.Addr().String()
}

// getIPv6SubnetIP returns the IPv6 subnet IP.
// It returns the original IP when it is not an IPv6, or if parsing the IP has failed with an error.
func getIPv6SubnetIP(ip string, ipv6Subnet int) string {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return ip
	}

	if !addr.Is6() {
		return ip
	}

	prefix, err := addr.Prefix(ipv6Subnet)
	if err != nil {
		return ip
	}

	return prefix.Addr().String()
}
