# Developer entry points.

GO        ?= go
PKGS      := $(shell $(GO) list ./...)
COVEROUT  ?= coverage.out

.PHONY: build test race vet fmt lint cover doc-check portable portable-quick cli-build cli-test cli-vet

build:
	$(GO) build ./...

test:
	$(GO) test ./...

race:
	$(GO) test -race ./...

vet:
	$(GO) vet ./...

fmt:
	@gofmt -l .

lint:
	golangci-lint run --build-tags=fuzz

# Coverage of every package in the module.
cover:
	$(GO) test -coverprofile=$(COVEROUT) $(PKGS)
	$(GO) tool cover -func=$(COVEROUT) | tail -1

# Prove that every target Go supports builds, and that the test files compile on
# a representative cross-section (both byte orders, 32-bit, wasm). Slow: CI runs
# it on every push, locally run it before a release.
portable:
	sh scripts/portable.sh

portable-quick:
	sh scripts/portable.sh --quick

# README.md and AGENTS.md are part of the contract: this checks their links,
# documented symbols, numbering and table of contents.
doc-check:
	python3 scripts/doccheck.py

# The CLI is a nested module (cmd/go.mod), so the targets above do not see it.
cli-build:
	cd cmd && $(GO) build -o ../binco .

cli-test:
	cd cmd && $(GO) test ./...

cli-vet:
	cd cmd && $(GO) vet ./...
