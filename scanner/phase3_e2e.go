package scanner

import (
	"bufio"
	"context"
	"embed"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

//go:embed clients
var clientFS embed.FS

// getEmbeddedClient returns the correct embedded binary for the current OS/arch.
func getEmbeddedClient() ([]byte, string) {
	key := runtime.GOOS + "-" + runtime.GOARCH
	name := "dnstt-client-" + key
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	data, err := clientFS.ReadFile("clients/" + name)
	if err != nil || len(data) == 0 {
		return nil, ""
	}
	return data, name
}

// RunPhase3 tests E2E tunnel establishment using the embedded dnstt-client binary.
// If clientBin is non-empty, it is used directly (skipping embedded binary extraction).
func RunPhase3(ctx context.Context, clientBin string, results []ResolverResult, domain string, pubkeyHex string, timeout time.Duration) []ResolverResult {
	var binPath string

	if clientBin != "" {
		// Use caller-supplied binary directly
		binPath = clientBin
	} else {
		clientData, _ := getEmbeddedClient()
		if len(clientData) == 0 {
			fmt.Fprintln(os.Stderr, "  ⚠️  No embedded dnstt-client binary found for", runtime.GOOS+"/"+runtime.GOARCH)
			fmt.Fprintln(os.Stderr, "     Run `make fetch-clients` and rebuild, or pass --client to specify a local binary.")
			// Return results as-is (Phase3OK = false)
			return results
		}

		// Extract binary to /tmp
		binPath = filepath.Join(os.TempDir(), "dnstt-client-scan")
		if runtime.GOOS == "windows" {
			binPath += ".exe"
		}

		if err := os.WriteFile(binPath, clientData, 0755); err != nil {
			fmt.Fprintf(os.Stderr, "  ⚠️  Failed to extract dnstt-client: %v\n", err)
			return results
		}
		defer os.Remove(binPath)
	}

	passing := make([]ResolverResult, 0, len(results))

	for i, res := range results {
		select {
		case <-ctx.Done():
			return passing
		default:
		}

		fmt.Fprintf(os.Stderr, "\r  Testing %d/%d: %s", i+1, len(results), res.IP)

		port, err := freePort()
		if err != nil {
			fmt.Fprintf(os.Stderr, " (no free port)\n")
			continue
		}

		listenAddr := fmt.Sprintf("127.0.0.1:%d", port)
		start := time.Now()

		cmdArgs := []string{
			"-pubkey", pubkeyHex,
			"-udp", net.JoinHostPort(res.IP, "53"),
			"-l", listenAddr,
			domain,
		}

		cmd := exec.CommandContext(ctx, binPath, cmdArgs...)
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			continue
		}
		cmd.Stderr = cmd.Stdout // merge stderr into stdout

		if err := cmd.Start(); err != nil {
			continue
		}

		// Watch for "begin session" within timeout
		sessionTimeout := 10 * time.Second
		if timeout > sessionTimeout {
			sessionTimeout = timeout
		}
		sessionCtx, cancel := context.WithTimeout(ctx, sessionTimeout)

		found := make(chan time.Duration, 1)
		go func() {
			sc := bufio.NewScanner(stdout)
			for sc.Scan() {
				line := sc.Text()
				if strings.Contains(strings.ToLower(line), "begin session") {
					found <- time.Since(start)
					return
				}
			}
			close(found)
		}()

		var latency time.Duration
		var ok bool
		select {
		case <-sessionCtx.Done():
			ok = false
		case d, open := <-found:
			if open {
				latency = d
				ok = true
			}
		}
		cancel()

		if cmd.Process != nil {
			cmd.Process.Kill()
		}
		cmd.Wait()

		if ok {
			res.Phase3OK = true
			res.E2ELatency = latency
			passing = append(passing, res)
		}
	}

	fmt.Fprintln(os.Stderr)
	return passing
}

// freePort finds an available TCP port on localhost.
func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	return port, nil
}
