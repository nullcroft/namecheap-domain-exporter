GO ?= go
GOLANGCI_LINT ?= golangci-lint

BINARY_NAME ?= namecheap-domain-exporter
BIN_DIR ?= bin
BIN_PATH := $(BIN_DIR)/$(BINARY_NAME)

.PHONY: help run build test lint golangci-lint golintci clean purge

help:
	@printf "Available targets:\n"
	@printf "  make run             Run the exporter locally\n"
	@printf "  make build           Build $(BIN_PATH)\n"
	@printf "  make test            Run all Go tests\n"
	@printf "  make lint            Run golangci-lint\n"
	@printf "  make clean           Remove build artifacts\n"
	@printf "  make purge           Remove artifacts and Go build/test caches\n"

run:
	$(GO) run .

build:
	mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 $(GO) build -trimpath -o $(BIN_PATH) .

test:
	$(GO) test ./...

lint:
	$(GOLANGCI_LINT) run ./...

golangci-lint: lint

golintci: lint

clean:
	rm -rf $(BIN_DIR)

purge: clean
	$(GO) clean -cache -testcache
