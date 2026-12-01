package dynamic

import "fmt"

func (s *IPStrategy) validateIPv4Subnet() error {
	if s.IPv4Subnet != nil && (*s.IPv4Subnet <= 0 || *s.IPv4Subnet > 32) {
		return fmt.Errorf("invalid IPv4 subnet %d value, should be greater than 0 and lower or equal to 32", *s.IPv4Subnet)
	}
	return nil
}
