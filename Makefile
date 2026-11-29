# Developer entry points.

GO        ?= go
PKGS      := $(shell $(GO) list ./...)
COVEROUT  ?= coverage.out

.PHONY: build test race vet fmt lint cover clean doc-check examples cross cross-quick cli-build cli-release cli-targets cli-test cli-vet cli-race cli-lint offline deps-check cli-cross bench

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
	golangci-lint run --timeout=5m --build-tags=fuzz

clean:
	rm -f binco binco.exe cmd/cmd cmd/cmd.exe coverage.out coverage.html *.test *.test.exe
	rm -rf dist

# Coverage of every package in the module.
cover:
	$(GO) test -coverprofile=$(COVEROUT) $(PKGS)
	$(GO) tool cover -func=$(COVEROUT) | tail -1

# README.md and AGENTS.md are part of the contract. main.go verifies
# every internal link, every documented symbol (through `go doc`), the section
# numbering, the table of contents and the retired names.
doc-check:
	$(GO) run main.go doc-check

# Every target Go supports must build. The full run cross-compiles every target
# in `go tool dist list`, then compiles the test files on a representative
# cross-section (both byte orders, 32-bit hosts, Windows, the BSDs and both wasm
# environments). cross-quick skips the full matrix for a fast local check.
#
# Android and iOS link the runtime through cgo, so the Go tool refuses to link a
# main package for them with CGO_ENABLED=0 ("requires external (cgo) linking").
# There the recipe builds the non-main packages only; linking the tools would
# need an NDK or Xcode.
#
# /bin/true is what `go test -exec` runs instead of the test binary: the tests
# are compiled and linked, never executed. A POSIX shell is required.
CROSS_TEST_TARGETS := \
	linux/386 linux/amd64 linux/arm linux/arm64 linux/loong64 linux/mips \
	linux/mips64 linux/ppc64 linux/ppc64le linux/riscv64 linux/s390x \
	darwin/amd64 darwin/arm64 windows/amd64 windows/arm64 freebsd/amd64 \
	js/wasm wasip1/wasm plan9/amd64 aix/ppc64

CROSS_QUICK_TARGETS := linux/386 linux/ppc64 windows/amd64 js/wasm

define run-cross
	@set -eu; \
	quick=$(1); \
	test_targets="$(CROSS_TEST_TARGETS)"; \
	if [ "$$quick" -eq 0 ]; then \
		nonmain="$$($(GO) list -f '{{if ne .Name "main"}}{{.ImportPath}}{{end}}' ./...)"; \
		count=0; \
		for target in $$($(GO) tool dist list); do \
			count=$$((count + 1)); \
			printf 'build %-18s ' "$$target"; \
			case "$$target" in \
			android/*|ios/*) \
				GOOS=$${target%%/*} GOARCH=$${target#*/} CGO_ENABLED=0 $(GO) build $$nonmain || { echo "cross: build failed for $$target" >&2; exit 1; }; \
				echo "ok (library; main packages need a cgo toolchain)" ;; \
			*) \
				GOOS=$${target%%/*} GOARCH=$${target#*/} $(GO) build ./... || { echo "cross: build failed for $$target" >&2; exit 1; }; \
				echo ok ;; \
			esac; \
		done; \
		echo "cross: $$count targets build"; \
	else \
		test_targets="$(CROSS_QUICK_TARGETS)"; \
	fi; \
	for target in $$test_targets; do \
		printf 'test-compile %-18s ' "$$target"; \
		GOOS=$${target%%/*} GOARCH=$${target#*/} $(GO) test -exec=/bin/true -count=1 ./... || { echo "cross: the test files do not compile for $$target" >&2; exit 1; }; \
		echo ok; \
	done; \
	echo "cross: the test files compile on every listed target"
endef

cross:
	$(call run-cross,0)

cross-quick:
	$(call run-cross,1)

# The CLI is the main package ./cmd in this module. Release builds are
# reproducible and stripped: no local paths, no debug info.
# CLI_VERSION defaults to the nearest git tag for local builds; the release job
# passes the tag explicitly so the binary reports it.
CLI_VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo devel)
CLI_LDFLAGS ?= -s -w -X main.version=$(CLI_VERSION)
CLI_BUILD   ?= -trimpath -ldflags='$(CLI_LDFLAGS)'

cli-build:
	cd cmd && $(GO) build $(CLI_BUILD) -o ../binco .

# cli-release builds one target, for the release job:
#   make cli-release GOOS=linux GOARCH=amd64 OUT=dist/binco
GOOS     ?= $(shell $(GO) env GOOS)
GOARCH   ?= $(shell $(GO) env GOARCH)
OUT      ?= dist/binco
cli-release:
	@mkdir -p "$(dir $(abspath $(OUT)))"
	cd cmd && GOOS=$(GOOS) GOARCH=$(GOARCH) CGO_ENABLED=0 $(GO) build $(CLI_BUILD) -o "$(abspath $(OUT))" .

cli-test:
	cd cmd && $(GO) test ./...

cli-vet:
	cd cmd && $(GO) vet ./...

cli-race:
	cd cmd && $(GO) test -race ./...

cli-lint:
	cd cmd && golangci-lint run

# Offline and dependency-free guarantees (see AGENTS.md section 2).
offline:
	GOPROXY=off $(GO) build ./...
	GOPROXY=off $(GO) test -count=1 ./...
	GOPROXY=off $(GO) build -o /dev/null ./cmd

deps-check:
	@$(GO) mod verify
	@$(GO) mod tidy -diff >/dev/null 2>&1 || { \
		echo "go.mod/go.sum are not tidy; run go mod tidy"; exit 1; }
	@test ! -d vendor || { echo "vendor/ must not exist"; exit 1; }
	@if $(GO) list -deps . ./varint ./scalar ./values ./stream/... \
		| grep -qx 'github.com/malivvan/xxhash'; then \
		echo "the runtime packages must not import xxhash"; exit 1; \
	fi

# The CLI release matrix: the publish job ships exactly these OS/architecture
# pairs. .github/workflows/ci.yml declares the same list in CLI_TARGETS and the
# CLI matrix job fails when the two drift apart.
CLI_TARGETS ?= linux/amd64 linux/arm64 linux/386 linux/arm \
	darwin/amd64 darwin/arm64 \
	windows/amd64 windows/arm64 windows/386

# cli-targets prints the matrix, so CI can compare it with its own copy.
cli-targets:
	@echo "$(CLI_TARGETS)"

# Cross-build the CLI release matrix. The publish job packages this list, so the
# target fails when one of its entries stops building or when the list is empty.
cli-cross:
	@set -eu; \
	built=0; \
	for target in $(CLI_TARGETS); do \
		goos=$${target%%/*}; \
		goarch=$${target#*/}; \
		printf 'cli build %-16s ' "$$target"; \
		( cd cmd && GOOS="$$goos" GOARCH="$$goarch" CGO_ENABLED=0 \
			$(GO) build -trimpath -o /dev/null . ) || { echo failed >&2; exit 1; }; \
		built=$$((built + 1)); \
		echo ok; \
	done; \
	if [ "$$built" -eq 0 ]; then echo "CLI_TARGETS lists no target" >&2; exit 1; fi

bench:
	$(GO) test -run='^$$' -bench=. -benchmem ./...

# Compile and run the complete Go programs in README.md.
examples:
	$(GO) run main.go examples
