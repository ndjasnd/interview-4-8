package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/tal/mdns-survey/internal/format"
	"github.com/tal/mdns-survey/internal/harness"
	"github.com/tal/mdns-survey/internal/scan"
)

func main() {
	mockPath := flag.String("mock-json", "", "加载 test_cases 风格 JSON，离线验证输出（不访问网络）")
	cidr := flag.String("cidr", "", "逗号分隔 CIDR，如 192.168.0.0/16,fe80::/64；空表示不按网段过滤")
	ports := flag.String("ports", "", "端口：1-65535 或 80,443,5000；空表示不限制")
	timeout := flag.Duration("timeout", 1500*time.Millisecond, "每个服务类型的 mDNS 查询超时")
	workers := flag.Int("workers", 8, "并发查询上限（errgroup.SetLimit）")
	flag.Parse()

	if *mockPath != "" {
		rep, _, err := harness.LoadReportFromMockJSON(*mockPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "load mock: %v\n", err)
			os.Exit(1)
		}
		if _, err := fmt.Print(format.Survey(rep)); err != nil {
			fmt.Fprintf(os.Stderr, "write: %v\n", err)
			os.Exit(1)
		}
		return
	}

	nets, err := scan.ParseCIDRList(*cidr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cidr: %v\n", err)
		os.Exit(1)
	}
	pf, err := scan.ParsePortSpec(*ports)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ports: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()
	reports, err := scan.Scan(ctx, scan.Config{
		CIDRNets:   nets,
		PortFilter: pf,
		Timeout:    *timeout,
		Workers:    *workers,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "scan: %v\n", err)
		os.Exit(1)
	}
	if _, err := fmt.Print(format.SurveyAll(reports)); err != nil {
		fmt.Fprintf(os.Stderr, "write: %v\n", err)
		os.Exit(1)
	}
}
