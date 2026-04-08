package format

import (
	"fmt"
	"sort"
	"strings"

	"github.com/tal/mdns-survey/internal/model"
)

// SurveyAll 输出多台资产，块之间以空行分隔。
func SurveyAll(reports []*model.Report) string {
	if len(reports) == 0 {
		return ""
	}
	var b strings.Builder
	for i, r := range reports {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(Survey(r))
	}
	return b.String()
}

// Survey 将 Report 格式化为 technical_spec 约定的文本。
func Survey(r *model.Report) string {
	var b strings.Builder
	b.WriteString("services:\n")
	for _, svc := range r.Services {
		writeService(&b, r, svc)
	}
	b.WriteString("answers:\nPTR:\n")
	for _, p := range r.PTRAnswers {
		b.WriteString(p)
		b.WriteByte('\n')
	}
	return strings.TrimSuffix(b.String(), "\n") + "\n"
}

func writeService(b *strings.Builder, r *model.Report, svc model.ServiceEntry) {
	if svc.IsDeviceInfoBlock() {
		b.WriteString("device-info:\n")
		writeCommonLines(b, r, svc)
		writeTXTExtra(b, svc, true)
		return
	}
	tr := svc.Transport
	if tr == "" {
		tr = "tcp"
	}
	fmt.Fprintf(b, "%d/%s %s:\n", svc.Port, tr, svc.ShortName)
	writeCommonLines(b, r, svc)
	writeTXTExtra(b, svc, false)
}

func writeCommonLines(b *strings.Builder, r *model.Report, svc model.ServiceEntry) {
	fmt.Fprintf(b, "Name=%s\n", svc.InstanceName)
	fmt.Fprintf(b, "IPv4=%s\n", r.IPv4)
	fmt.Fprintf(b, "IPv6=%s\n", r.IPv6)
	fmt.Fprintf(b, "Hostname=%s\n", r.Hostname)
	fmt.Fprintf(b, "TTL=%d\n", r.TTL)
}

// qdiscover 的 TXT 行合并顺序（与 evaluation Golden 一致）。
var qdiscoverKeyOrder = []string{
	"accessType", "accessPort", "model", "displayModel", "fwVer", "fwBuildNum",
}

func writeTXTExtra(b *strings.Builder, svc model.ServiceEntry, deviceInfo bool) {
	if len(svc.TXT) == 0 {
		return
	}
	switch svc.ShortName {
	case "qdiscover":
		parts := make([]string, 0, len(qdiscoverKeyOrder))
		for _, k := range qdiscoverKeyOrder {
			if v, ok := svc.TXT[k]; ok {
				parts = append(parts, fmt.Sprintf("%s=%s", k, v))
			}
		}
		if len(parts) > 0 {
			b.WriteString(strings.Join(parts, ","))
			b.WriteByte('\n')
		}
		return
	case "http":
		if v, ok := svc.TXT["path"]; ok && len(svc.TXT) == 1 {
			fmt.Fprintf(b, "path=%s\n", v)
			return
		}
	case "device-info":
		if v, ok := svc.TXT["model"]; ok {
			fmt.Fprintf(b, "model=%s\n", v)
			return
		}
	}
	if deviceInfo {
		if v, ok := svc.TXT["model"]; ok {
			fmt.Fprintf(b, "model=%s\n", v)
		}
		return
	}
	// 其它服务：每键一行，按字典序稳定输出
	keys := make([]string, 0, len(svc.TXT))
	for k := range svc.TXT {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(b, "%s=%s\n", k, svc.TXT[k])
	}
}
