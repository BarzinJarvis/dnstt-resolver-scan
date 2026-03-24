package scanner

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

// RunPhase1 probes each resolver by sending a DNS A query for a random subdomain.
// Resolvers that respond (even NXDOMAIN/SERVFAIL) are considered reachable.
func RunPhase1(ctx context.Context, resolvers []string, domain string, threads int, timeout time.Duration) []ResolverResult {
	total := len(resolvers)
	results := make([]ResolverResult, 0, total)
	var mu sync.Mutex
	var done int64

	sem := make(chan struct{}, threads)
	var wg sync.WaitGroup

	for _, ip := range resolvers {
		select {
		case <-ctx.Done():
			break
		default:
		}

		wg.Add(1)
		sem <- struct{}{}

		go func(resolver string) {
			defer wg.Done()
			defer func() { <-sem }()

			rtt, ok := probePhase1(ctx, resolver, domain, timeout)
			cur := atomic.AddInt64(&done, 1)

			// Progress bar
			pct := float64(cur) / float64(total)
			barWidth := 20
			filled := int(pct * float64(barWidth))
			bar := ""
			for i := 0; i < barWidth; i++ {
				if i < filled {
					bar += "█"
				} else {
					bar += "░"
				}
			}
			fmt.Fprintf(nopWriterStderr{}, "\r  [%s] %d/%d", bar, cur, total)

			if ok {
				mu.Lock()
				results = append(results, ResolverResult{
					IP:        resolver,
					Phase1RTT: rtt,
				})
				mu.Unlock()
			}
		}(ip)
	}

	wg.Wait()
	fmt.Fprintln(nopWriterStderr{})
	return results
}

// probePhase1 sends a DNS A query and returns RTT + success.
func probePhase1(ctx context.Context, resolver, domain string, timeout time.Duration) (time.Duration, bool) {
	// Random 8-hex subdomain
	b := make([]byte, 4)
	rand.Read(b)
	qname := fmt.Sprintf("probe-%s.%s", hex.EncodeToString(b), domain)

	msg := dnsmessage.Message{
		Header: dnsmessage.Header{
			ID:               1,
			RecursionDesired: true,
		},
		Questions: []dnsmessage.Question{
			{
				Name:  mustName(qname + "."),
				Type:  dnsmessage.TypeA,
				Class: dnsmessage.ClassINET,
			},
		},
	}

	packed, err := msg.Pack()
	if err != nil {
		return 0, false
	}

	addr := net.JoinHostPort(resolver, "53")
	d := net.Dialer{Timeout: timeout}
	conn, err := d.DialContext(ctx, "udp", addr)
	if err != nil {
		return 0, false
	}
	defer conn.Close()

	deadline := time.Now().Add(timeout)
	conn.SetDeadline(deadline)

	start := time.Now()
	if _, err := conn.Write(packed); err != nil {
		return 0, false
	}

	buf := make([]byte, 512)
	n, err := conn.Read(buf)
	if err != nil {
		return 0, false
	}
	rtt := time.Since(start)

	var resp dnsmessage.Message
	if err := resp.Unpack(buf[:n]); err != nil {
		return 0, false
	}

	// Accept anything except REFUSED
	if resp.Header.RCode == dnsmessage.RCodeRefused {
		return 0, false
	}

	return rtt, true
}

func mustName(s string) dnsmessage.Name {
	n, err := dnsmessage.NewName(s)
	if err != nil {
		panic(err)
	}
	return n
}
