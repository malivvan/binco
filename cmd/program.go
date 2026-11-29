package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/rs/zerolog/log"
)

// runProgram writes the temporary generator program to a scratch directory,
// runs it from the target package directory and returns the generated source.
//
// The program is compiled in the module context of pkg.Dir, so it can import
// both the target package and github.com/malivvan/binco/codegen through the
// user's go.mod. The scratch directory is removed unless debug is set.
func runProgram(ctx context.Context, pkg *Package, src []byte, debug bool) ([]byte, error) {
	dir, err := os.MkdirTemp("", "binco-gen-*")
	if err != nil {
		return nil, err
	}
	if !debug {
		defer os.RemoveAll(dir)
	}
	filename := filepath.Join(dir, "main.go")
	if err = os.WriteFile(filename, src, 0o644); err != nil {
		return nil, err
	}
	log.Debug().Str("dir", dir).Msg("wrote the temporary generator")
	log.Debug().Str("source", string(src)).Msg("generator source")
	if debug {
		log.Info().Str("dir", dir).Msg("kept the temporary generator")
	}

	cmd := exec.CommandContext(ctx, "go", "run", filename)
	cmd.Dir = pkg.Dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	log.Debug().Str("dir", pkg.Dir).Strs("argv", cmd.Args).Msg("running the generator")
	if err = cmd.Run(); err != nil {
		return nil, fmt.Errorf("generator failed for %s: %w\n%s\nkept the generator at %s",
			pkg.ImportPath, err, stderr.String(), dir)
	}
	if stdout.Len() == 0 {
		return nil, fmt.Errorf("generator produced no source for %s", pkg.ImportPath)
	}
	return stdout.Bytes(), nil
}
