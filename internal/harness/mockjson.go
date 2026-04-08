package harness

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/tal/mdns-survey/internal/model"
)

// MockFile 为 test_cases/*.json 的解码结构，供校验与测试使用。
type MockFile struct {
	Scenario         string              `json:"scenario"`
	Asset            mockAsset           `json:"asset"`
	PTRServiceTypes  []string            `json:"ptr_service_types"`
	Services         []mockService       `json:"services"`
	GoldenBannerKeys map[string][]string `json:"golden_banner_keys"`
}

type mockAsset struct {
	Hostname string `json:"hostname"`
	IPv4     string `json:"ipv4"`
	IPv6     string `json:"ipv6"`
	TTL      int    `json:"ttl"`
}

type mockService struct {
	Port         uint16   `json:"port"`
	Transport    string   `json:"transport"`
	ShortName    string   `json:"short_name"`
	ServiceType  string   `json:"service_type"`
	InstanceName string   `json:"instance_name"`
	TXT          []string `json:"txt"`
}

// LoadReportFromMockJSON 读取 test_cases 风格的逻辑 JSON，转为 model.Report。
func LoadReportFromMockJSON(path string) (*model.Report, *MockFile, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	var mf MockFile
	if err := json.Unmarshal(raw, &mf); err != nil {
		return nil, nil, err
	}
	rep := &model.Report{
		Hostname:   mf.Asset.Hostname,
		IPv4:       mf.Asset.IPv4,
		IPv6:       mf.Asset.IPv6,
		TTL:        mf.Asset.TTL,
		PTRAnswers: append([]string(nil), mf.PTRServiceTypes...),
	}
	for _, s := range mf.Services {
		tr := s.Transport
		if tr == "" {
			tr = "tcp"
		}
		rep.Services = append(rep.Services, model.ServiceEntry{
			Port:         s.Port,
			Transport:    tr,
			ShortName:    s.ShortName,
			ServiceType:  s.ServiceType,
			InstanceName: s.InstanceName,
			TXT:          model.ParseTXTLines(s.TXT),
		})
	}
	return rep, &mf, nil
}

// ValidateGoldenBannerKeys 检查 Report 中各服务 TXT 是否包含 golden_banner_keys 声明的键。
func ValidateGoldenBannerKeys(rep *model.Report, mf *MockFile) error {
	if rep == nil || mf == nil {
		return fmt.Errorf("nil report or mock file")
	}
	for _, svc := range rep.Services {
		st := strings.TrimSuffix(svc.ServiceType, ".local")
		want, ok := mf.GoldenBannerKeys[st]
		if !ok || len(want) == 0 {
			continue
		}
		for _, k := range want {
			if _, ok := svc.TXT[k]; !ok {
				return fmt.Errorf("service %s: missing TXT key %q", st, k)
			}
		}
	}
	return nil
}
