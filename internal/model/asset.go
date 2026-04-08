package model

// Report 聚合单台（或单逻辑）资产的测绘结果，对应 CLI 输出契约。
type Report struct {
	Hostname string
	IPv4     string
	IPv6     string
	TTL      int
	Services []ServiceEntry
	// PTRAnswers 为枚举到的服务类型域名（如 _http._tcp.local）。
	PTRAnswers []string
}

// ServiceEntry 表示一条 mDNS 服务实例（含 SRV 端口与 TXT 键值）。
type ServiceEntry struct {
	Port         uint16
	Transport    string // "tcp" 或 "udp"，空则按 tcp 输出
	ShortName    string // 展示用短名：http、smb、qdiscover、device-info 等
	ServiceType  string // 完整类型名，如 _http._tcp.local
	InstanceName string
	TXT          map[string]string
}

// IsDeviceInfoBlock 为 true 时输出为 device-info: 段落（无 port/tcp 行）。
func (s ServiceEntry) IsDeviceInfoBlock() bool {
	return s.ShortName == "device-info" || s.Port == 0
}
