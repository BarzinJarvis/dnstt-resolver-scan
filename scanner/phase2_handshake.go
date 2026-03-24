package scanner

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"fmt"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

// RunPhase2 tests whether a resolver can carry dnstt traffic by sending a
// base32-encoded TXT query (mimicking dnstt's query format).
func RunPhase2(ctx context.Context, results []ResolverResult, domain string, pubkeyHex string, threads int, timeout time.Duration) []ResolverResult {
	total := len(results)
	passing := make([]ResolverResult, 0, total)
	var mu sync.Mutex
	var done int64

	sem := make(chan struct{}, threads)
	var wg sync.WaitGroup

	for _, r := range results {
		select {
		case <-ctx.Done():
			break
		default:
		}

		wg.Add(1)
		sem <- struct{}{}

		go func(res ResolverResult) {
			defer wg.Done()
			defer func() { <-sem }()

			ok := probePhase2(ctx, res.IP, domain, timeout)
			cur := atomic.AddInt64(&done, 1)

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
				res.Phase2OK = true
				mu.Lock()
				passing = append(passing, res)
				mu.Unlock()
			}
		}(r)
	}

	wg.Wait()
	fmt.Fprintln(nopWriterStderr{})
	return passing
}

// probePhase2 encodes a random payload as base32 DNS labels (dnstt-style) and
// sends a TXT query. Any non-REFUSED response is treated as success.
func probePhase2(ctx context.Context, resolver, domain string, timeout time.Duration) bool {
	// Build a random 32-byte payload and base32-encode it
	payload := make([]byte, 32)
	rand.Read(payload)

	enc := base32.StdEncoding.WithPadding(base32.NoPadding)
	encoded := strings.ToLower(enc.EncodeToString(payload))

	// Split into 63-char labels
	var labels []string
	for len(encoded) > 63 {
		labels = append(labels, encoded[:63])
		encoded = encoded[63:]
	}
	if len(encoded) > 0 {
		labels = append(labels, encoded)
	}

	qname := strings.Join(labels, ".") + "." + domain + "."

	// Ensure qname isn't too long for a DNS name (max 253 chars)
	if len(qname) > 253 {
		qname = qname[:253]
		// Ensure it ends with a dot (if possible)
		if !strings.HasSuffix(qname, ".") {
			qname = qname[:strings.LastIndex(qname, ".")+1]
		}
	}

	msg := dnsmessage.Message{
		Header: dnsmessage.Header{
			ID:               2,
			RecursionDesired: true,
		},
		Questions: []dnsmessage.Question{
			{
				Name:  mustNameSafe(qname),
				Type:  dnsmessage.TypeTXT,
				Class: dnsmessage.ClassINET,
			},
		},
	}

	if msg.Questions[0].Name.Length == 0 {
		return false
	}

	packed, err := msg.Pack()
	if err != nil {
		return false
	}

	addr := net.JoinHostPort(resolver, "53")
	d := net.Dialer{Timeout: timeout}
	conn, err := d.DialContext(ctx, "udp", addr)
	if err != nil {
		return false
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(timeout))

	if _, err := conn.Write(packed); err != nil {
		return false
	}

	buf := make([]byte, 512)
	n, err := conn.Read(buf)
	if err != nil {
		return false
	}

	var resp dnsmessage.Message
	if err := resp.Unpack(buf[:n]); err != nil {
		return false
	}

	if resp.Header.RCode == dnsmessage.RCodeRefused {
		return false
	}

	return true
}

func mustNameSafe(s string) dnsmessage.Name {
	n, err := dnsmessage.NewName(s)
	if err != nil {
		return dnsmessage.Name{}
	}
	return n
}
