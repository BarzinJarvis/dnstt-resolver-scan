package scanner

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

// Config holds all CLI parameters passed to the scanner.
type Config struct {
	Domain    string
	PubkeyHex string
	Resolvers []string
	CIDR      string
	Threads   int
	Timeout   time.Duration
	Out       string
	Phase     int
	Verbose   bool
	ClientBin string
}

// Run orchestrates Phase1 → Phase2 → Phase3 based on cfg.Phase.
func Run(ctx context.Context, cfg Config) error {
	resolvers := cfg.Resolvers
	if len(resolvers) == 0 {
		return fmt.Errorf("no resolvers specified; use --resolvers or --cidr")
	}

	fmt.Printf("\n🔍 dnstt Resolver Scanner\n")
	fmt.Printf("   Domain:  %s\n", cfg.Domain)
	fmt.Printf("   Pubkey:  %s\n", cfg.PubkeyHex)
	fmt.Printf("   Testing: %d resolvers | Threads: %d\n\n", len(resolvers), cfg.Threads)

	var results []ResolverResult

	// ─── Phase 1 ────────────────────────────────────────────────────────────────
	fmt.Println("━━━ Phase 1: UDP Reachability ━━━━━━━━━━━━━━━━")
	p1start := time.Now()
	results = RunPhase1(ctx, resolvers, cfg.Domain, cfg.Threads, cfg.Timeout)
	p1elapsed := time.Since(p1start)

	bar1 := progressBar(len(resolvers), len(resolvers), 20)
	fmt.Printf("  [%s] %d/%d  %.0fs\n", bar1, len(resolvers), len(resolvers), p1elapsed.Seconds())
	fmt.Printf("  ✅ %d resolvers reached your domain\n\n", len(results))

	if cfg.Phase == 1 {
		printResults(results, false)
		return saveResults(cfg.Out, results)
	}

	if len(results) == 0 {
		fmt.Println("No resolvers passed Phase 1. Exiting.")
		return nil
	}

	// ─── Phase 2 ────────────────────────────────────────────────────────────────
	fmt.Println("━━━ Phase 2: dnstt Probe ━━━━━━━━━━━━━━━━━━━━")
	p2start := time.Now()
	results = RunPhase2(ctx, results, cfg.Domain, cfg.PubkeyHex, cfg.Threads, cfg.Timeout)
	p2elapsed := time.Since(p2start)

	bar2 := progressBar(len(results), len(results), 20)
	fmt.Printf("  [%s] %d/%d  %.0fs\n", bar2, len(results), len(results), p2elapsed.Seconds())
	fmt.Printf("  ✅ %d resolvers can carry dnstt traffic\n\n", len(results))

	if cfg.Phase == 2 {
		printResults(results, false)
		return saveResults(cfg.Out, results)
	}

	if len(results) == 0 {
		fmt.Println("No resolvers passed Phase 2. Exiting.")
		return nil
	}

	// ─── Phase 3 ────────────────────────────────────────────────────────────────
	fmt.Println("━━━ Phase 3: E2E Tunnel Test ━━━━━━━━━━━━━━━━")
	p3start := time.Now()
	results = RunPhase3(ctx, cfg.ClientBin, results, cfg.Domain, cfg.PubkeyHex, cfg.Timeout)
	p3elapsed := time.Since(p3start)

	bar3 := progressBar(len(results), len(results), 20)
	fmt.Printf("  [%s] %d/%d  %.0fs\n", bar3, len(results), len(results), p3elapsed.Seconds())
	fmt.Printf("  ✅ %d resolvers established E2E tunnel\n\n", len(results))

	printResults(results, true)
	return saveResults(cfg.Out, results)
}

func progressBar(done, total, width int) string {
	if total == 0 {
		return strings.Repeat("░", width)
	}
	filled := width * done / total
	return strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
}

func printResults(results []ResolverResult, withE2E bool) {
	// Sort by E2ELatency if available, else Phase1RTT
	sort.Slice(results, func(i, j int) bool {
		if withE2E {
			return results[i].E2ELatency < results[j].E2ELatency
		}
		return results[i].Phase1RTT < results[j].Phase1RTT
	})

	fmt.Println("━━━ RESULTS ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	if withE2E {
		fmt.Printf("  %-4s %-20s %-10s %-10s\n", "#", "IP", "RTT", "E2E")
	} else {
		fmt.Printf("  %-4s %-20s %-10s\n", "#", "IP", "RTT")
	}
	fmt.Println("  " + strings.Repeat("─", 50))

	for i, r := range results {
		marker := ""
		if i == 0 {
			marker = "★ BEST"
		}
		if withE2E {
			fmt.Printf("  %-4d %-20s %-10s %-10s %s\n",
				i+1, r.IP,
				fmtDuration(r.Phase1RTT),
				fmtDuration(r.E2ELatency),
				marker)
		} else {
			fmt.Printf("  %-4d %-20s %-10s %s\n",
				i+1, r.IP,
				fmtDuration(r.Phase1RTT),
				marker)
		}
	}
	fmt.Println()
}

func fmtDuration(d time.Duration) string {
	if d == 0 {
		return "-"
	}
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	return fmt.Sprintf("%.1fs", d.Seconds())
}

func saveResults(path string, results []ResolverResult) error {
	if path == "" {
		return nil
	}
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("saving results: %w", err)
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(results); err != nil {
		return err
	}
	fmt.Printf("📄 Results saved to %s\n", path)
	return nil
}
