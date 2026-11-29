// Command portable proves that binco builds on every target Go supports.
//
// usage: go run ./tools/portable [-quick]
//
// Stage 1 (full run only) cross-compiles every target from "go tool dist
// list". Stage 2 compiles the test files on a representative cross-section,
// which is what catches test-only platform code (the go test binary is not
// built by go build).
//
// -quick skips the full matrix and the long test-compile list, for a fast local
// check. CI runs the full tool and so should a release.
//
// /bin/true is what "go test -exec" runs instead of the test binary: the tests
// are compiled and linked, never executed. A POSIX environment is required.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// testTargets are compiled as tests: both byte orders, every integer width, the
// desktop OS families and both wasm environments.
var testTargets = []string{
	"linux/386",
	"linux/amd64",
	"linux/arm",
	"linux/arm64",
	"linux/loong64",
	"linux/mips",
	"linux/mips64",
	"linux/ppc64",
	"linux/ppc64le",
	"linux/riscv64",
	"linux/s390x",
	"darwin/amd64",
	"darwin/arm64",
	"windows/amd64",
	"windows/arm64",
	"freebsd/amd64",
	"js/wasm",
	"wasip1/wasm",
	"plan9/amd64",
	"aix/ppc64",
}

// quickTargets is the cross-section -quick compiles.
var quickTargets = []string{
	"linux/386",
	"linux/ppc64",
	"windows/amd64",
	"js/wasm",
}

func main() {
	quick := flag.Bool("quick", false, "skip the full matrix and the long test-compile list")
	flag.Parse()
	if err := run(*quick); err != nil {
		fmt.Fprintf(os.Stderr, "portable: %v\n", err)
		os.Exit(1)
	}
}

func run(quick bool) error {
	if _, err := exec.LookPath("go"); err != nil {
		return fmt.Errorf("the go tool is not in PATH")
	}

	if !quick {
		targets, err := distList()
		if err != nil {
			return err
		}
		nonMain, err := nonMainPackages()
		if err != nil {
			return err
		}
		for _, target := range targets {
			fmt.Printf("build %-18s ", target)
			if needsToolchain(target) {
				// Android and iOS link the runtime through cgo, so the Go tool
				// refuses to link a main package for them with CGO_ENABLED=0
				// ("requires external (cgo) linking"). The library packages
				// build unchanged; linking the tools would need an NDK or
				// Xcode. These are the only targets handled differently.
				if err := runFor(target, map[string]string{"CGO_ENABLED": "0"}, "go",
					append([]string{"build"}, nonMain...)...); err != nil {
					return fmt.Errorf("build failed for %s", target)
				}
				fmt.Println("ok (library; main packages need a cgo toolchain)")
				continue
			}
			if err := runFor(target, nil, "go", "build", "./..."); err != nil {
				return fmt.Errorf("build failed for %s", target)
			}
			fmt.Println("ok")
		}
		fmt.Printf("portable: %d targets build\n", len(targets))
	} else {
		testTargets = quickTargets
	}

	for _, target := range testTargets {
		fmt.Printf("test-compile %-18s ", target)
		if err := runFor(target, nil, "go", "test", "-exec=/bin/true", "-count=1", "./..."); err != nil {
			return fmt.Errorf("the test files do not compile for %s", target)
		}
		fmt.Println("ok")
	}
	fmt.Println("portable: the test files compile on every listed target")
	return nil
}

// goList returns the packages matched by pattern. When filterMain is true,
// packages named main are dropped.
func goList(dir, pattern string, filterMain bool) ([]string, error) {
	format := "{{.ImportPath}}"
	if filterMain {
		format = `{{if ne .Name "main"}}{{.ImportPath}}{{end}}`
	}
	cmd := exec.Command("go", "list", "-f", format, pattern)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list %s: %w", pattern, err)
	}
	var pkgs []string
	for _, line := range strings.Split(string(out), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			pkgs = append(pkgs, line)
		}
	}
	return pkgs, nil
}

// nonMainPackages returns every package that is not a main package.
func nonMainPackages() ([]string, error) {
	return goList("", "./...", true)
}

// distList returns every "os/arch" target of the installed Go.
func distList() ([]string, error) {
	out, err := exec.Command("go", "tool", "dist", "list").Output()
	if err != nil {
		return nil, fmt.Errorf("go tool dist list: %w", err)
	}
	var targets []string
	for _, line := range strings.Split(string(out), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			targets = append(targets, line)
		}
	}
	return targets, nil
}

// needsToolchain reports whether a target links main packages through cgo only.
func needsToolchain(target string) bool {
	return strings.HasPrefix(target, "android/") || strings.HasPrefix(target, "ios/")
}

// runFor sets GOOS/GOARCH (and any extra environment) for one "os/arch" target
// and runs the command with output on the terminal.
func runFor(target string, extra map[string]string, name string, args ...string) error {
	osName, arch, ok := strings.Cut(target, "/")
	if !ok {
		return fmt.Errorf("invalid target %q", target)
	}
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(), "GOOS="+osName, "GOARCH="+arch)
	for key, value := range extra {
		cmd.Env = append(cmd.Env, key+"="+value)
	}
	return cmd.Run()
}
