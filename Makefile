BINARY   := clean-agents
CMD      := ./cmd/clean-agents
DIST_DIR := dist
VERSION  ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS  := -s -w -X main.version=$(VERSION)

PLATFORMS := \
	darwin/arm64 \
	darwin/amd64 \
	linux/amd64 \
	linux/arm64 \
	windows/amd64 \
	windows/arm64

.PHONY: all build build-darwin-arm64 build-all test vet fmt install clean help

all: vet test build

## Build binary for the current platform
build:
	go build -ldflags "$(LDFLAGS)" -o $(BINARY) $(CMD)

## Cross-compile binary for macOS arm64
build-darwin-arm64:
	@mkdir -p $(DIST_DIR)
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(BINARY)-darwin-arm64 $(CMD)

## Cross-compile binaries for all release platforms
build-all:
	@mkdir -p $(DIST_DIR)
	@for platform in $(PLATFORMS); do \
		os=$${platform%/*}; \
		arch=$${platform#*/}; \
		ext=""; \
		if [ "$$os" = "windows" ]; then ext=".exe"; fi; \
		out="$(DIST_DIR)/$(BINARY)-$$os-$$arch$$ext"; \
		echo "Building $$out..."; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -ldflags "$(LDFLAGS)" -o "$$out" $(CMD) || exit 1; \
	done

## Run unit tests with race detector
test:
	go test -race -v ./...

## Run go vet
vet:
	go vet ./...

## Format Go source files
fmt:
	gofmt -w .

## Install binary to GOPATH/bin
install:
	go install -ldflags "$(LDFLAGS)" $(CMD)

## Remove build artifacts
clean:
	rm -rf $(BINARY) $(DIST_DIR) coverage.out

## Show available targets
help:
	@awk '/^## /{desc=substr($$0,4); next} /^[a-zA-Z0-9_-]+:/ && desc {printf "  %-20s %s\n", substr($$1,1,length($$1)-1), desc; desc=""}' $(MAKEFILE_LIST)
