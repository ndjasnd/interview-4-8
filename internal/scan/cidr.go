package scan

import (
	"fmt"
	"net"
	"strings"
)

// ParseCIDRList 解析逗号分隔的 CIDR（如 192.168.0.0/16,fe80::/10）；空串表示不限制。
func ParseCIDRList(s string) ([]*net.IPNet, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	var out []*net.IPNet
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		_, ipnet, err := net.ParseCIDR(part)
		if err != nil {
			return nil, fmt.Errorf("parse CIDR %q: %w", part, err)
		}
		out = append(out, ipnet)
	}
	return out, nil
}

// IPInNets 判断 ip 是否属于任一网段；nets 为空则放行。
func IPInNets(ip net.IP, nets []*net.IPNet) bool {
	if len(nets) == 0 {
		return true
	}
	for _, n := range nets {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}
