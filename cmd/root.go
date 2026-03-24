package cmd

import (
	"bufio"
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/BarzinJarvis/dnstt-resolver-scan/resolvers"
	"github.com/BarzinJarvis/dnstt-resolver-scan/scanner"
	"github.com/spf13/cobra"
)

var (
	domain      string
	pubkey      string
	resolverIPs string
	listFile    string
	cidrFlag    string
	threads     int
	timeout     time.Duration
	out         string
	phase       int
	verbose     bool
	clientBin   string
)

var rootCmd = &cobra.Command{
	Use:   "dnstt-scan",
	Short: "Fast 3-phase DNS resolver scanner for dnstt tunnels",
	Long: `dnstt-resolver-scan tests public DNS resolvers in three phases:
  Phase 1: UDP Reachability — checks if the resolver forwards queries for your domain
  Phase 2: dnstt Probe     — checks if the resolver can carry base32-encoded TXT queries
  Phase 3: E2E Tunnel Test — attempts a real dnstt session (requires embedded binary)

Results are sorted by best latency. Use --out to save JSON output for SlipNet.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer stop()

		if phase < 1 || phase > 3 {
			return fmt.Errorf("--phase must be 1, 2, or 3")
		}

		var resolverList []string

		// --list takes highest priority: overrides --resolvers and seed list
		if listFile != "" {
			loaded, err := loadResolverFile(listFile)
			if err != nil {
				return fmt.Errorf("--list: %w", err)
			}
			resolverList = loaded
		} else if resolverIPs != "" {
			for _, ip := range strings.Split(resolverIPs, ",") {
				ip = strings.TrimSpace(ip)
				if ip != "" {
					resolverList = append(resolverList, ip)
				}
			}
		}

		if cidrFlag != "" {
			expanded, err := expandCIDR(cidrFlag)
			if err != nil {
				return fmt.Errorf("invalid --cidr %q: %w", cidrFlag, err)
			}
			resolverList = append(resolverList, expanded...)
		}

		// Fall back to built-in seed list
		if len(resolverList) == 0 {
			resolverList = resolvers.SeedList()
		}

		cfg := scanner.Config{
			Domain:    domain,
			PubkeyHex: pubkey,
			Resolvers: resolverList,
			CIDR:      cidrFlag,
			Threads:   threads,
			Timeout:   timeout,
			Out:       out,
			Phase:     phase,
			Verbose:   verbose,
			ClientBin: clientBin,
		}

		return scanner.Run(ctx, cfg)
	},
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().StringVar(&domain, "domain", "", "Domain name served by dnstt-server (required)")
	rootCmd.Flags().StringVar(&pubkey, "pubkey", "", "dnstt-server public key hex (required for Phase 2+)")
	rootCmd.Flags().StringVar(&resolverIPs, "resolvers", "", "Comma-separated resolver IPs to test (default: built-in seed list)")
	rootCmd.Flags().StringVarP(&listFile, "list", "l", "", "Path to a text file with one resolver IP per line (overrides --resolvers)")
	rootCmd.Flags().StringVar(&cidrFlag, "cidr", "", "CIDR range to scan for resolvers (e.g. 8.8.8.0/24)")
	rootCmd.Flags().IntVar(&threads, "threads", 100, "Concurrent probe goroutines")
	rootCmd.Flags().DurationVar(&timeout, "timeout", 3*time.Second, "Per-resolver query timeout")
	rootCmd.Flags().StringVar(&out, "out", "", "Save JSON results to this file")
	rootCmd.Flags().IntVar(&phase, "phase", 3, "Run up to this phase (1, 2, or 3)")
	rootCmd.Flags().BoolVar(&verbose, "verbose", false, "Print verbose output")
	rootCmd.Flags().StringVarP(&clientBin, "client", "c", "", "path to local dnstt-client binary (overrides embedded)")

	rootCmd.MarkFlagRequired("domain")
}

// loadResolverFile reads a plain-text file with one IP per line.
// Blank lines and lines starting with # are ignored.
func loadResolverFile(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("cannot open %q: %w", path, err)
	}
	defer f.Close()

	var ips []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		ips = append(ips, line)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("reading %q: %w", path, err)
	}
	if len(ips) == 0 {
		return nil, fmt.Errorf("no IPs found in %q", path)
	}
	return ips, nil
}

// expandCIDR returns all host IPs in a CIDR range.
func expandCIDR(cidrStr string) ([]string, error) {
	ip, ipNet, err := net.ParseCIDR(cidrStr)
	if err != nil {
		return nil, err
	}

	// Convert to 4-byte representation
	ip4 := ip.To4()
	if ip4 == nil {
		return nil, fmt.Errorf("only IPv4 CIDR supported")
	}

	mask := ipNet.Mask
	networkAddr := binary.BigEndian.Uint32([]byte(ip4.Mask(mask)))
	broadcastAddr := networkAddr | ^binary.BigEndian.Uint32([]byte(mask))

	var ips []string
	for i := networkAddr + 1; i < broadcastAddr; i++ {
		b := make([]byte, 4)
		binary.BigEndian.PutUint32(b, i)
		ips = append(ips, net.IP(b).String())
	}
	return ips, nil
}
