package scanner

import "time"

// ResolverResult holds the scan results for a single DNS resolver.
type ResolverResult struct {
	IP         string
	Phase1RTT  time.Duration
	Phase2OK   bool
	Phase3OK   bool
	E2ELatency time.Duration
}
