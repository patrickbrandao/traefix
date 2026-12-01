package ip

import "net/netip"

// subnetIP returns the first IP of the subnet where ip belongs, with the prefix length of its address family.
// An IPv4-mapped IPv6 address counts as an IPv4 when ipv4Subnet is set, so that a dual-stack listener
// groups it with the plain IPv4 form of the same client.
// It returns ip unchanged when no prefix length applies to its family, or when ip cannot be parsed.
func subnetIP(ip string, ipv4Subnet, ipv6Subnet *int) string {
	if ipv4Subnet == nil && ipv6Subnet == nil {
		return ip
	}

	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return ip
	}

	if ipv4Subnet != nil && addr.Unmap().Is4() {
		prefix, err := addr.Unmap().Prefix(*ipv4Subnet)
		if err != nil {
			return ip
		}
		return prefix.Addr().String()
	}

	if ipv6Subnet != nil {
		return getIPv6SubnetIP(ip, *ipv6Subnet)
	}

	return ip
}
