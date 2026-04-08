package scan

import (
	"context"
	"io"
	"log"
	"net"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/hashicorp/mdns"
	"github.com/tal/mdns-survey/internal/model"
	"golang.org/x/sync/errgroup"
)

// Config 控制扫描行为。
type Config struct {
	CIDRNets   []*net.IPNet
	PortFilter *PortFilter
	Timeout    time.Duration
	Workers    int
	// ServiceTypes 为空时使用 DefaultServiceTypes。
	ServiceTypes []string
}

const liveTTL = 120

type tagged struct {
	svc string // 查询使用的服务名，如 _http._tcp
	ent *mdns.ServiceEntry
}

// Scan 对 ServiceTypes 中每一类发起 mDNS Query，合并为按主机分组的 Report。
func Scan(ctx context.Context, cfg Config) ([]*model.Report, error) {
	svcs := cfg.ServiceTypes
	if len(svcs) == 0 {
		svcs = DefaultServiceTypes
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = time.Second
	}
	if cfg.Workers < 1 {
		cfg.Workers = 8
	}
	if cfg.PortFilter == nil {
		cfg.PortFilter = &PortFilter{allowAll: true}
	}

	var mu sync.Mutex
	var all []tagged

	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(cfg.Workers)

	for _, svc := range svcs {
		svc := svc
		g.Go(func() error {
			ch := make(chan *mdns.ServiceEntry, 32)
			go func() {
				_ = mdns.QueryContext(gctx, &mdns.QueryParam{
					Service:             svc,
					Domain:              "local",
					Timeout:             cfg.Timeout,
					Entries:             ch,
					WantUnicastResponse: false,
					Logger:              log.New(io.Discard, "", 0),
				})
				close(ch)
			}()
			for e := range ch {
				if e == nil {
					continue
				}
				if !entryMatchesCIDR(e, cfg.CIDRNets) {
					continue
				}
				if !cfg.PortFilter.Allow(uint16(e.Port)) {
					continue
				}
				mu.Lock()
				all = append(all, tagged{svc: svc, ent: e})
				mu.Unlock()
			}
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}

	return mergeReports(all), nil
}

func entryMatchesCIDR(e *mdns.ServiceEntry, nets []*net.IPNet) bool {
	if len(nets) == 0 {
		return true
	}
	if e.AddrV4 != nil {
		if IPInNets(e.AddrV4, nets) {
			return true
		}
	}
	if e.AddrV6IPAddr != nil && e.AddrV6IPAddr.IP != nil {
		if IPInNets(e.AddrV6IPAddr.IP, nets) {
			return true
		}
	}
	if e.AddrV6 != nil {
		if IPInNets(e.AddrV6, nets) {
			return true
		}
	}
	return false
}

func mergeReports(all []tagged) []*model.Report {
	byKey := make(map[string]*model.Report)
	ptrSeen := make(map[string]map[string]struct{}) // key -> set of ptr lines

	for _, t := range all {
		e := t.ent
		key := hostKey(e)
		rep, ok := byKey[key]
		if !ok {
			rep = &model.Report{
				Hostname: hostName(e),
				IPv4:     ipString4(e),
				IPv6:     ipString6(e),
				TTL:      liveTTL,
			}
			byKey[key] = rep
			ptrSeen[key] = make(map[string]struct{})
		}
		se := serviceEntryFrom(t.svc, e)
		rep.Services = append(rep.Services, se)
		ptrSeen[key][ptrLine(t.svc)] = struct{}{}
	}

	for key, rep := range byKey {
		for p := range ptrSeen[key] {
			rep.PTRAnswers = append(rep.PTRAnswers, p)
		}
		sort.Strings(rep.PTRAnswers)
		sort.Slice(rep.Services, func(i, j int) bool {
			a, b := rep.Services[i], rep.Services[j]
			if a.Port != b.Port {
				return a.Port < b.Port
			}
			return a.ShortName < b.ShortName
		})
	}

	out := make([]*model.Report, 0, len(byKey))
	for _, rep := range byKey {
		out = append(out, rep)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].IPv4 != out[j].IPv4 {
			return out[i].IPv4 < out[j].IPv4
		}
		return out[i].Hostname < out[j].Hostname
	})
	return out
}

func hostKey(e *mdns.ServiceEntry) string {
	h := strings.TrimSuffix(strings.ToLower(e.Host), ".")
	var ip string
	switch {
	case e.AddrV4 != nil:
		ip = e.AddrV4.String()
	case e.AddrV6IPAddr != nil:
		ip = e.AddrV6IPAddr.String()
	case e.AddrV6 != nil:
		ip = e.AddrV6.String()
	default:
		ip = ""
	}
	return ip + "\x00" + h
}

func hostName(e *mdns.ServiceEntry) string {
	return strings.TrimSuffix(strings.TrimSpace(e.Host), ".")
}

func ipString4(e *mdns.ServiceEntry) string {
	if e.AddrV4 != nil {
		return e.AddrV4.String()
	}
	return ""
}

func ipString6(e *mdns.ServiceEntry) string {
	if e.AddrV6IPAddr != nil {
		return e.AddrV6IPAddr.String()
	}
	if e.AddrV6 != nil {
		return e.AddrV6.String()
	}
	return ""
}

func ptrLine(serviceBase string) string {
	return serviceBase + ".local"
}

func serviceEntryFrom(serviceTCP string, e *mdns.ServiceEntry) model.ServiceEntry {
	short := shortNameFromService(serviceTCP)
	txt := model.ParseTXTLines(e.InfoFields)
	tr := "tcp"
	if strings.Contains(serviceTCP, "._udp") {
		tr = "udp"
	}
	se := model.ServiceEntry{
		Port:         uint16(e.Port),
		Transport:    tr,
		ShortName:    short,
		ServiceType:  serviceTCP + ".local",
		InstanceName: instanceFromName(e.Name, serviceTCP),
		TXT:          txt,
	}
	return se
}

func shortNameFromService(base string) string {
	s := strings.TrimPrefix(base, "_")
	i := strings.Index(s, "._")
	if i < 0 {
		return base
	}
	return s[:i]
}

func instanceFromName(fullName, serviceTCP string) string {
	fullName = strings.TrimSuffix(strings.TrimSpace(fullName), ".")
	suffix := "." + serviceTCP + ".local"
	if strings.HasSuffix(fullName, suffix) {
		raw := strings.TrimSuffix(fullName, suffix)
		return strings.ReplaceAll(raw, "\032", " ")
	}
	return strings.ReplaceAll(fullName, "\032", " ")
}
