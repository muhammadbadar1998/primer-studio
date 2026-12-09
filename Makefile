GO ?= go
BIN := bin/primer-studio
WASM_DIR := web
WASM := $(WASM_DIR)/primer-studio.wasm

.PHONY: build run run-soft test race bench fmt vet progress wasm serve verify clean

build:
	CGO_ENABLED=0 $(GO) build -trimpath -o $(BIN) ./cmd/primer-studio

run:
	$(GO) run ./cmd/primer-studio

# Software-EGL fallback for hosts where the default EGL display call crashes.
run-soft:
	EGL_PLATFORM=x11 GALLIUM_DRIVER=llvmpipe LIBGL_ALWAYS_SOFTWARE=1 $(GO) run ./cmd/primer-studio

test:
	$(GO) test ./...

race:
	$(GO) test -race ./...

bench:
	GOMAXPROCS=2 GOMEMLIMIT=1GiB $(GO) test ./internal/modules -run '^$$' -bench 'BenchmarkStepDay|BenchmarkAdvanceFrame' -benchtime=200ms -benchmem
	GOMAXPROCS=2 GOMEMLIMIT=1GiB $(GO) test ./internal/ui -run '^$$' -bench 'BenchmarkAnalyticsDataPrep|BenchmarkTelemetryCacheHit' -benchtime=200ms -benchmem

fmt:
	gofmt -w cmd internal

vet:
	$(GO) vet ./...

progress:
	$(GO) run ./cmd/progress-gen -work .kilo/work -out $(WASM_DIR)/progress-data.json
	test -s $(WASM_DIR)/progress-data.json

wasm: progress
	mkdir -p $(WASM_DIR)
	GOOS=js GOARCH=wasm CGO_ENABLED=0 $(GO) build -trimpath -ldflags="-s -w" -o $(WASM) ./cmd/primer-studio
	cp "$$($(GO) env GOROOT)/lib/wasm/wasm_exec.js" $(WASM_DIR)/wasm_exec.js
	test -f $(WASM_DIR)/index.html

serve: progress
	$(GO) run ./cmd/wasm-serve -addr 127.0.0.1:8080 -dir web

verify:
	bash scripts/verify.sh

clean:
	rm -rf bin $(WASM) $(WASM_DIR)/wasm_exec.js $(WASM_DIR)/progress-data.json
