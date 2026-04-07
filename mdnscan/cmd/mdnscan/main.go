package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	"github.com/grandcat/zeroconf"
	"github.com/spf13/cobra"
)

var (
	version   = "v0.1.0"
	buildTime = ""
)

type Config struct {
	CIDRs       []string
	Ports       []string
	Iface       string
	Timeout     time.Duration
	Concurrency int
	Services    []string
	JSONOut     string
	LogLevel    string
}

type MDNSRecord struct {
	IP          string            `json:"ip"`
	Port        int               `json:"port"`
	Hostname    string            `json:"hostname"`
	ServiceType string            `json:"service_type"`
	Instance    string            `json:"instance"`
	TTL         uint32            `json:"ttl"`
	Banner      map[string]string `json:"banner"`
	RawTXT      []string          `json:"raw_txt"`
}

func main() {
	var cfg Config

	rootCmd := &cobra.Command{
		Use:   "mdnscan",
		Short: "mDNS 资产测绘 CLI",
		Long:  "mdnscan 是一个使用 Go 编写的 mDNS 资产测绘命令行工具，可对指定网段和端口范围内的 mDNS 资产进行发现与 banner 识别。",
		RunE: func(cmd *cobra.Command, args []string) error {
			return run(&cfg)
		},
	}

	rootCmd.Flags().StringSliceVar(&cfg.CIDRs, "cidr", nil, "待扫描的 CIDR 列表，例如 192.168.0.0/24,192.168.1.0/24（必选）")
	rootCmd.Flags().StringSliceVar(&cfg.Ports, "ports", []string{}, "端口列表或范围，例如 9,445,5000-5010（用于过滤 mDNS 返回的服务端口）")
	rootCmd.Flags().StringVar(&cfg.Iface, "iface", "", "指定网络接口名称（缺省时自动选择非 loopback 接口）")
	rootCmd.Flags().DurationVar(&cfg.Timeout, "timeout", 10*time.Second, "单次 mDNS 查询/监听超时时间")
	rootCmd.Flags().IntVar(&cfg.Concurrency, "concurrency", 4, "并发扫描的接口/CIDR worker 数")
	rootCmd.Flags().StringSliceVar(&cfg.Services, "service", []string{
		"_workstation._tcp",
		"_http._tcp",
		"_smb._tcp",
		"_qdiscover._tcp",
		"_device-info._tcp",
		"_afpovertcp._tcp",
	}, "要查询的 mDNS service type 列表（不含 .local 后缀）")
	rootCmd.Flags().StringVar(&cfg.JSONOut, "json-out", "", "将结果输出到指定 JSON 文件（缺省输出到 stdout）")
	rootCmd.Flags().StringVar(&cfg.LogLevel, "log-level", "info", "日志级别：debug/info/warn/error")

	rootCmd.MarkFlagRequired("cidr")

	rootCmd.Version = version
	rootCmd.SetVersionTemplate("mdnscan {{.Version}} build " + buildTime + "\n")

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func run(cfg *Config) error {
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()

	iface, err := pickInterface(cfg.Iface)
	if err != nil {
		return err
	}

	records, err := discoverMDNS(ctx, iface, cfg.Services)
	if err != nil {
		return err
	}

	var filtered []MDNSRecord
	for _, r := range records {
		if !ipInCIDRs(net.ParseIP(r.IP), cfg.CIDRs) {
			continue
		}
		if len(cfg.Ports) > 0 && !portInRanges(r.Port, cfg.Ports) {
			continue
		}
		filtered = append(filtered, r)
	}

	out := os.Stdout
	if cfg.JSONOut != "" {
		f, err := os.Create(cfg.JSONOut)
		if err != nil {
			return err
		}
		defer f.Close()
		out = f
	}

	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(filtered)
}

func pickInterface(name string) (*net.Interface, error) {
	if name != "" {
		return net.InterfaceByName(name)
	}
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 {
			continue
		}
		if iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		return &iface, nil
	}
	return nil, fmt.Errorf("no suitable network interface found")
}

func discoverMDNS(ctx context.Context, iface *net.Interface, services []string) ([]MDNSRecord, error) {
	var all []MDNSRecord

	for _, svc := range services {
		resolver, err := zeroconf.NewResolver(nil)
		if err != nil {
			return nil, err
		}

		entries := make(chan *zeroconf.ServiceEntry)
		go func() {
			for e := range entries {
				all = append(all, convertEntry(e))
			}
		}()

		domain := "local."
		if !strings.HasSuffix(svc, ".") {
			svc = svc + "."
		}
		serviceType := svc

		browseCtx, cancel := context.WithCancel(ctx)
		defer cancel()

		err = resolver.Browse(browseCtx, serviceType, domain, entries)
		if err != nil {
			return nil, err
		}

		<-ctx.Done()
		close(entries)
	}

	return all, nil
}

func convertEntry(e *zeroconf.ServiceEntry) MDNSRecord {
	banner := make(map[string]string)
	for i, txt := range e.Text {
		if kv := strings.SplitN(txt, "=", 2); len(kv) == 2 {
			banner[kv[0]] = kv[1]
		} else {
			key := fmt.Sprintf("txt%d", i)
			banner[key] = txt
		}
	}

	ip := ""
	if len(e.AddrIPv4) > 0 {
		ip = e.AddrIPv4[0].String()
	} else if len(e.AddrIPv6) > 0 {
		ip = e.AddrIPv6[0].String()
	}

	return MDNSRecord{
		IP:          ip,
		Port:        e.Port,
		Hostname:    e.HostName,
		ServiceType: e.Service,
		Instance:    e.Instance,
		TTL:         e.TTL,
		Banner:      banner,
		RawTXT:      append([]string{}, e.Text...),
	}
}

func ipInCIDRs(ip net.IP, cidrs []string) bool {
	if ip == nil {
		return false
	}
	for _, c := range cidrs {
		_, network, err := net.ParseCIDR(c)
		if err != nil {
			continue
		}
		if network.Contains(ip) {
			return true
		}
	}
	return false
}

func portInRanges(port int, specs []string) bool {
	for _, s := range specs {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if strings.Contains(s, "-") {
			parts := strings.SplitN(s, "-", 2)
			if len(parts) != 2 {
				continue
			}
			var start, end int
			fmt.Sscanf(parts[0], "%d", &start)
			fmt.Sscanf(parts[1], "%d", &end)
			if port >= start && port <= end {
				return true
			}
		} else {
			var p int
			fmt.Sscanf(s, "%d", &p)
			if port == p {
				return true
			}
		}
	}
	return false
}
