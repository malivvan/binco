package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// runProgram writes the temporary generator program to a scratch directory,
// runs it from the target package directory and returns the generated source.
//
// The program is compiled in the module context of pkg.Dir, so it can import
// both the target package and github.com/malivvan/binco/gen through the
// user's go.mod. The scratch directory is removed unless debug is set and the
// run is not dry: a dry run must not leave anything behind.
func runProgram(ctx context.Context, pkg *Package, src []byte, debug, readOnly bool) ([]byte, error) {
	dir, err := os.MkdirTemp("", "binco-gen-*")
	if err != nil {
		return nil, err
	}
	keep := debug && !readOnly
	if !keep {
		defer func() { _ = os.RemoveAll(dir) }()
	}
	filename := filepath.Join(dir, "main.go")
	if err = os.WriteFile(filename, src, 0o644); err != nil {
		return nil, err
	}
	log.Debug().Str("dir", dir).Msg("wrote the temporary generator")
	log.Debug().Str("source", string(src)).Msg("generator source")
	if keep {
		log.Info().Str("dir", dir).Msg("kept the temporary generator")
	}

	args := []string{"run"}
	if readOnly {
		// Resolving the ad-hoc program must not add entries to go.mod/go.sum.
		args = append(args, "-mod=readonly")
	}
	args = append(args, filename)
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = pkg.Dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	log.Debug().Str("dir", pkg.Dir).Strs("argv", cmd.Args).Msg("running the generator")
	if err = cmd.Run(); err != nil {
		hint := ""
		if readOnly {
			msg := stderr.String()
			if strings.Contains(msg, "missing go.sum entry") ||
				strings.Contains(msg, "updates to go.mod needed") {
				hint = "\nrun \"go mod tidy\" once to add github.com/malivvan/xxhash to the module's go.sum, then retry"
			}
		}
		if keep {
			return nil, fmt.Errorf("generator failed for %s: %w\n%s%s\nkept the generator at %s",
				pkg.ImportPath, err, stderr.String(), hint, dir)
		}
		return nil, fmt.Errorf("generator failed for %s: %w\n%s%s",
			pkg.ImportPath, err, stderr.String(), hint)
	}
	if stdout.Len() == 0 {
		return nil, fmt.Errorf("generator produced no source for %s\n%s",
			pkg.ImportPath, stderr.String())
	}
	return stdout.Bytes(), nil
}
