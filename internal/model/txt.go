package model

import "strings"

// ParseTXTLines 将 mDNS TXT 记录中的 "k=v" 行解析为 map；无 '=' 的整行作为 key，value 为空。
func ParseTXTLines(lines []string) map[string]string {
	out := make(map[string]string)
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		i := strings.IndexByte(line, '=')
		if i < 0 {
			out[line] = ""
			continue
		}
		k := strings.TrimSpace(line[:i])
		v := strings.TrimSpace(line[i+1:])
		if k != "" {
			out[k] = v
		}
	}
	return out
}
