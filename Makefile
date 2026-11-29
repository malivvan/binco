# Developer entry points.

GO        ?= go
PKGS      := $(shell $(GO) list ./...)
COVEROUT  ?= coverage.out

.PHONY: build test race vet fmt lint cover clean doc-check examples portable portable-quick cli-build cli-release cli-test cli-vet cli-race cli-lint offline deps-check cli-portable bench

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

# README.md and AGENTS.md are part of the contract. The doccheck test verifies
# every internal link, every documented symbol (through `go doc`), the section
# numbering, the table of contents and the retired names.
doc-check:
	$(GO) test -count=1 -run TestDocumentation -v ./internal/doccheck

# Every target Go supports must build. The full run cross-compiles every target
# in `go tool dist list`, then compiles the test files on a representative
# cross-section (both byte orders, 32-bit hosts, Windows, the BSDs and both wasm
# environments). portable-quick skips the full matrix for a fast local check.
#
# Android and iOS link the runtime through cgo, so the Go tool refuses to link a
# main package for them with CGO_ENABLED=0 ("requires external (cgo) linking").
# There the recipe builds the non-main packages only; linking the tools would
# need an NDK or Xcode.
#
# /bin/true is what `go test -exec` runs instead of the test binary: the tests
# are compiled and linked, never executed. A POSIX shell is required.
PORTABLE_TEST_TARGETS := \
	linux/386 linux/amd64 linux/arm linux/arm64 linux/loong64 linux/mips \
	linux/mips64 linux/ppc64 linux/ppc64le linux/riscv64 linux/s390x \
	darwin/amd64 darwin/arm64 windows/amd64 windows/arm64 freebsd/amd64 \
	js/wasm wasip1/wasm plan9/amd64 aix/ppc64

PORTABLE_QUICK_TARGETS := linux/386 linux/ppc64 windows/amd64 js/wasm

define run-portable
	@set -eu; \
	quick=$(1); \
	test_targets="$(PORTABLE_TEST_TARGETS)"; \
	if [ "$$quick" -eq 0 ]; then \
		nonmain="$$($(GO) list -f '{{if ne .Name "main"}}{{.ImportPath}}{{end}}' ./...)"; \
		count=0; \
		for target in $$($(GO) tool dist list); do \
			count=$$((count + 1)); \
			printf 'build %-18s ' "$$target"; \
			case "$$target" in \
			android/*|ios/*) \
				GOOS=$${target%%/*} GOARCH=$${target#*/} CGO_ENABLED=0 $(GO) build $$nonmain || { echo "portable: build failed for $$target" >&2; exit 1; }; \
				echo "ok (library; main packages need a cgo toolchain)" ;; \
			*) \
				GOOS=$${target%%/*} GOARCH=$${target#*/} $(GO) build ./... || { echo "portable: build failed for $$target" >&2; exit 1; }; \
				echo ok ;; \
			esac; \
		done; \
		echo "portable: $$count targets build"; \
	else \
		test_targets="$(PORTABLE_QUICK_TARGETS)"; \
	fi; \
	for target in $$test_targets; do \
		printf 'test-compile %-18s ' "$$target"; \
		GOOS=$${target%%/*} GOARCH=$${target#*/} $(GO) test -exec=/bin/true -count=1 ./... || { echo "portable: the test files do not compile for $$target" >&2; exit 1; }; \
		echo ok; \
	done; \
	echo "portable: the test files compile on every listed target"
endef

portable:
	$(call run-portable,0)

portable-quick:
	$(call run-portable,1)

# The CLI is a nested module (cmd/go.mod), so ./... from the root does not see
# it. Release builds are reproducible and stripped: no local paths, no debug
# info.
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
	cd cmd && GOPROXY=off $(GO) test -count=1 ./...
	cd cmd && GOPROXY=off $(GO) build -trimpath -o /dev/null .

deps-check:
	@test ! -e go.sum || { echo "go.sum must not exist"; exit 1; }
	@test ! -d vendor || { echo "vendor/ must not exist"; exit 1; }
	@cd cmd && test ! -e go.sum || { echo "cmd/go.sum must not exist"; exit 1; }
	@cd cmd && test ! -d vendor || { echo "cmd/vendor/ must not exist"; exit 1; }

# Cross-build the declared CLI release matrix.
cli-portable:
	@set -eu; while read -r goos goarch; do 	  [ -z "$$goos" ] && continue; 	  case "$$goos" in \#*) continue;; esac; 	  printf 'cli build %-16s ' "$$goos/$$goarch"; 	  ( cd cmd && GOOS="$$goos" GOARCH="$$goarch" CGO_ENABLED=0 	      $(GO) build -trimpath -o /dev/null . ) || { echo failed >&2; exit 1; }; 	  echo ok; 	done < cmd/targets.txt

bench:
	$(GO) test -run='^$$' -bench=. -benchmem ./...

# Compile and run the complete Go programs in README.md.
examples:
	$(GO) test -count=1 -run TestReadmeExamples -v ./internal/docexamples
