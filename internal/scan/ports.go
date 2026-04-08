package scan

import (
	"fmt"
	"strconv"
	"strings"
)

// PortFilter 端口范围/列表过滤；零值表示放行所有端口。
type PortFilter struct {
	allowAll bool
	min, max uint16
	set      map[uint16]struct{}
}

// ParsePortSpec 支持 "1-65535"、"80,443,5000" 或空串（表示不限制）。
func ParsePortSpec(s string) (*PortFilter, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return &PortFilter{allowAll: true}, nil
	}
	if strings.Contains(s, "-") {
		parts := strings.Split(s, "-")
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid port range %q", s)
		}
		a, err := strconv.ParseUint(strings.TrimSpace(parts[0]), 10, 16)
		if err != nil {
			return nil, err
		}
		b, err := strconv.ParseUint(strings.TrimSpace(parts[1]), 10, 16)
		if err != nil {
			return nil, err
		}
		if a > b {
			a, b = b, a
		}
		return &PortFilter{min: uint16(a), max: uint16(b)}, nil
	}
	set := make(map[uint16]struct{})
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		v, err := strconv.ParseUint(p, 10, 16)
		if err != nil {
			return nil, fmt.Errorf("invalid port %q", p)
		}
		set[uint16(v)] = struct{}{}
	}
	if len(set) == 0 {
		return &PortFilter{allowAll: true}, nil
	}
	return &PortFilter{set: set}, nil
}

// Allow 判断端口是否命中过滤条件。
func (f *PortFilter) Allow(port uint16) bool {
	if f == nil || f.allowAll {
		return true
	}
	if f.set != nil {
		_, ok := f.set[port]
		return ok
	}
	return port >= f.min && port <= f.max
}
