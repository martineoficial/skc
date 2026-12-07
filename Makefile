# skc - Makefile
#
# Common targets:
#   make build             Build the skc binary
#   make build-release     Build a stripped, size-optimized binary
#   make build-windows     Cross-compile for windows/amd64
#   make test              Run unit tests + shell test suites
#   make test-unit         Run Go unit tests only
#   make test-shell        Run shell test suites only
#   make test-integration  Run real sshd integration tests
#   make coverage          Generate coverage.html from the unit tests
#   make vet               Run go vet
#   make lint              Run go vet + golangci-lint + shellcheck
#   make clean             Remove build artifacts and coverage files
#   make install           Install a release build into $GOBIN (or $GOPATH/bin)
#   make help              Show this help

BINARY      := skc
CMD_PKG     := ./cmd/skc
COVER_OUT   := cover.out
COVER_HTML  := coverage.html
VERSION     ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
VERSION_PKG := github.com/martineoficial/skc/internal/cli
LDFLAGS     := -X $(VERSION_PKG).version=$(VERSION)
RELEASE_FLAGS := -trimpath -ldflags "-s -w $(LDFLAGS)"
GOBIN       ?= $(shell go env GOBIN)
GOPATH_BIN  := $(shell go env GOPATH)/bin

ifeq ($(GOBIN),)
INSTALL_DIR := $(GOPATH_BIN)
else
INSTALL_DIR := $(GOBIN)
endif

.PHONY: all build build-release build-windows test test-unit test-shell test-integration coverage vet lint clean install help

all: build

## build: compile the skc binary (with debug info)
build:
	go build -ldflags "$(LDFLAGS)" -o $(BINARY) $(CMD_PKG)

## build-release: compile a stripped, size-optimized binary
build-release:
	go build $(RELEASE_FLAGS) -o $(BINARY) $(CMD_PKG)
	@echo "Size: $$(du -h $(BINARY) | cut -f1)"

## build-windows: cross-compile for windows/amd64
build-windows:
	GOOS=windows GOARCH=amd64 go build $(RELEASE_FLAGS) -o $(BINARY).exe $(CMD_PKG)
	@echo "Size: $$(du -h $(BINARY).exe | cut -f1)"

## test: run unit tests and shell test suites
test: test-unit test-shell

## test-unit: run Go unit tests with coverage
test-unit:
	go test ./... -coverprofile=$(COVER_OUT)
	go tool cover -func=$(COVER_OUT) | tail -1

## test-shell: build and run shell test suites
test-shell: build
	./scripts/test-all.sh

## test-integration: run real sshd integration tests (skipped if sshd missing)
test-integration: build
	./scripts/test-integration.sh

## coverage: generate an HTML coverage report
coverage: test-unit
	go tool cover -html=$(COVER_OUT) -o $(COVER_HTML)
	@echo "Wrote $(COVER_HTML)"

## vet: run go vet
vet:
	go vet ./...

## lint: go vet, then golangci-lint and shellcheck if installed
lint: vet
	@if command -v golangci-lint >/dev/null 2>&1; then \
		echo "Running golangci-lint..."; \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed, skipping"; \
	fi
	@if command -v shellcheck >/dev/null 2>&1; then \
		echo "Running shellcheck..."; \
		shellcheck scripts/*.sh; \
	else \
		echo "shellcheck not installed, skipping"; \
	fi

## clean: remove build artifacts and coverage files
clean:
	rm -f $(BINARY) $(BINARY).exe $(COVER_OUT) $(COVER_HTML)
	rm -rf dist/

## install: install a release build into $(INSTALL_DIR)
install: build-release
	@mkdir -p $(INSTALL_DIR)
	install -m 0755 $(BINARY) $(INSTALL_DIR)/$(BINARY)
	@echo "Installed $(BINARY) to $(INSTALL_DIR)/$(BINARY)"

## help: show this help
help:
	@echo "Targets:"
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/^## /  /'