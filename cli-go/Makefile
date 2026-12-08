BINARY := linear
MODULE := github.com/piyush-gambhir/linear-cli/cli-go
VERSION ?= $(shell git describe --tags --match 'v*' --always --dirty 2>/dev/null || echo "dev")
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_TIME ?= $(shell date -u '+%Y-%m-%dT%H:%M:%SZ')
# Public OAuth app client id baked into the binary (not a secret; PKCE proves logins).
OAUTH_CLIENT_ID ?= $(LINEAR_OAUTH_CLIENT_ID)

LDFLAGS := -s -w \
	-X $(MODULE)/internal/version.Version=$(VERSION) \
	-X $(MODULE)/internal/version.Commit=$(COMMIT) \
	-X $(MODULE)/internal/version.BuildTime=$(BUILD_TIME) \
	-X $(MODULE)/internal/auth.BuiltinClientID=$(OAUTH_CLIENT_ID)

INSTALL_DIR ?= $(shell go env GOBIN)
ifeq ($(strip $(INSTALL_DIR)),)
INSTALL_DIR := $(shell go env GOPATH)/bin
endif

.PHONY: build install test lint fmt vet clean tidy

build:
	@echo "building $(BINARY) $(VERSION)"
	@go build -ldflags "$(LDFLAGS)" -o bin/$(BINARY) .

install:
	@echo "installing $(BINARY) $(VERSION)"
	@mkdir -p "$(INSTALL_DIR)"
	@go build -ldflags "$(LDFLAGS)" -o "$(INSTALL_DIR)/$(BINARY)$(shell go env GOEXE)" .

test:
	go test -v -race ./...

lint:
	golangci-lint run ./...

fmt:
	gofmt -s -w .

vet:
	go vet ./...

clean:
	rm -rf bin/
	go clean

tidy:
	go mod tidy

.PHONY: llms-check live-test
llms-check: ## verify docs/llms.txt documents every command
	@bash scripts/check-llms.sh

.PHONY: docs
docs: ## regenerate linear/references/commands.md from --help
	@bash scripts/gen-commands.sh

# Exercise every command against a real workspace (writes test data, then removes it).
# Uses the current profile, or LIVE_PROFILE=<name>.
live-test: build
	python3 -I scripts/live-test.py $(CURDIR)/bin/$(BINARY)
