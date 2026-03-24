.PHONY: build clean fetch-clients test

BINARY := dnstt-scan
CLIENTS_DIR := scanner/clients
DNSTT_VERSION := v0.20220208

build:
	go build -ldflags="-s -w" -o $(BINARY) .

test:
	go test ./...

clean:
	rm -f $(BINARY)
	rm -f $(CLIENTS_DIR)/dnstt-client-*

# Download prebuilt dnstt-client binaries for Phase 3 E2E testing.
# After running this, rebuild with `go build` to embed the binaries.
fetch-clients:
	@echo "Fetching dnstt-client binaries..."
	@mkdir -p $(CLIENTS_DIR)
	@BASE=https://www.bamsoftware.com/software/dnstt; \
	for PLATFORM in linux-amd64 linux-arm64 darwin-amd64 darwin-arm64; do \
		echo "  → $$PLATFORM"; \
		curl -sSfL "$$BASE/dnstt-client-$$PLATFORM" -o $(CLIENTS_DIR)/dnstt-client-$$PLATFORM && \
		chmod +x $(CLIENTS_DIR)/dnstt-client-$$PLATFORM || echo "  ⚠️  Failed: $$PLATFORM"; \
	done
	@echo "  → windows-amd64"
	@curl -sSfL "https://www.bamsoftware.com/software/dnstt/dnstt-client-windows-amd64.exe" \
		-o $(CLIENTS_DIR)/dnstt-client-windows-amd64.exe || echo "  ⚠️  Failed: windows-amd64"
	@echo "Done. Now run: go build -o $(BINARY) ."

install:
	go install .
