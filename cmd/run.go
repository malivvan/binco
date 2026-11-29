package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/rs/zerolog/log"
)

// runGenerate is the pipeline: expand the selector, scan and generate every
// matching package, and write the generated source next to its types.
//
// A failing package is reported with its import path. Processing stops at the
// first error unless debug is set, where continuing gives more context.
func runGenerate(ctx context.Context, selector, outName string, debug bool) error {
	pkgs, err := expandSelector(ctx, selector)
	if err != nil {
		return err
	}
	var (
		scanned   int
		generated int
		firstErr  error
	)
	fail := func(err error) bool {
		if firstErr == nil {
			firstErr = err
		}
		return !debug
	}
	for _, info := range pkgs {
		pkg, err := scanPackage(info.Dir)
		if err != nil {
			if fail(fmt.Errorf("%s: %w", info.ImportPath, err)) {
				return firstErr
			}
			continue
		}
		pkg.ImportPath = info.ImportPath
		pkg.ModuleDir = info.ModuleDir
		if pkg.Name == "" {
			pkg.Name = info.Name
		}
		scanned++
		if !pkg.Directed() {
			log.Debug().Str("package", info.ImportPath).Msg("no //binco: directives")
			continue
		}

		src, err := renderProgram(pkg)
		if err != nil {
			if fail(fmt.Errorf("%s: %w", info.ImportPath, err)) {
				return firstErr
			}
			continue
		}
		out, err := runProgram(ctx, pkg, src, debug)
		if err != nil {
			if fail(fmt.Errorf("%s: %w", info.ImportPath, err)) {
				return firstErr
			}
			continue
		}
		filename := filepath.Join(pkg.Dir, outName)
		if err = os.MkdirAll(filepath.Dir(filename), 0o755); err != nil {
			if fail(fmt.Errorf("%s: %w", info.ImportPath, err)) {
				return firstErr
			}
			continue
		}
		if err = os.WriteFile(filename, out, 0o644); err != nil {
			if fail(fmt.Errorf("%s: %w", info.ImportPath, err)) {
				return firstErr
			}
			continue
		}
		generated++
		log.Info().Str("package", info.ImportPath).Str("path", filename).Msg("wrote generated serializers")
	}
	log.Info().
		Int("scanned", scanned).
		Int("generated", generated).
		Msg("done")
	return firstErr
}
