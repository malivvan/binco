package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/rs/zerolog/log"
)

// generateOptions controls one generation run.
type generateOptions struct {
	// Debug keeps the temporary generator and continues after an error.
	Debug bool
	// Dry reports what would be written without changing the filesystem.
	Dry bool
}

// packageResult is one row of the run summary.
type packageResult struct {
	Package string
	Status  string
	Bytes   int
	Output  string
}

// runGenerate is the pipeline: expand the selector, scan and generate every
// matching package, and write the generated source next to its types.
//
// A failing package is reported with its import path. Processing stops at the
// first error unless debug is set, where continuing gives more context.
func runGenerate(ctx context.Context, selector, outName string, opts generateOptions) error {
	if opts.Dry && opts.Debug {
		log.Warn().Msg("--debug is ignored in dry-run mode: the temporary generator is not kept")
		opts.Debug = false
	}
	pkgs, err := expandSelectorMod(ctx, selector, opts.Dry)
	if err != nil {
		return err
	}
	var (
		results  = make([]packageResult, 0, len(pkgs))
		firstErr error
	)
	for _, info := range pkgs {
		result, err := generatePackage(ctx, info, outName, opts)
		results = append(results, result)
		if err == nil {
			continue
		}
		if firstErr == nil {
			firstErr = fmt.Errorf("%s: %w", info.ImportPath, err)
		}
		if !opts.Debug {
			break
		}
	}
	reportGenerate(os.Stdout, selector, results, opts)
	log.Info().
		Bool("dry", opts.Dry).
		Int("packages", len(results)).
		Msg("done")
	return firstErr
}

// generatePackage scans and generates one package.
func generatePackage(ctx context.Context, info pkgInfo, outName string,
	opts generateOptions,
) (result packageResult, err error) {
	result.Package = info.ImportPath
	pkg, err := scanPackage(info.Dir)
	if err != nil {
		result.Status = "failed"
		return result, err
	}
	pkg.ImportPath = info.ImportPath
	pkg.ModuleDir = info.ModuleDir
	if pkg.Name == "" {
		pkg.Name = info.Name
	}
	if !pkg.Directed() {
		result.Status = "skipped"
		log.Debug().Str("package", info.ImportPath).Msg("no //binco: directives")
		return result, nil
	}

	src, err := renderProgram(pkg, !opts.Dry)
	if err != nil {
		result.Status = "failed"
		return result, err
	}
	out, err := runProgram(ctx, pkg, src, opts.Debug, opts.Dry)
	if err != nil {
		result.Status = "failed"
		return result, err
	}
	filename := filepath.Join(pkg.Dir, outName)
	display := displayPath(filename)
	result.Bytes = len(out)
	result.Output = display
	if opts.Dry {
		result.Status = "would write"
		log.Info().Str("package", info.ImportPath).Str("path", display).
			Int("bytes", len(out)).Msg("dry run: would write generated serializers")
		return result, nil
	}
	if err = os.MkdirAll(filepath.Dir(filename), 0o755); err != nil {
		result.Status = "failed"
		return result, err
	}
	if err = os.WriteFile(filename, out, 0o644); err != nil {
		result.Status = "failed"
		return result, err
	}
	result.Status = "written"
	log.Info().Str("package", info.ImportPath).Str("path", display).
		Int("bytes", len(out)).Msg("wrote generated serializers")
	return result, nil
}

// reportGenerate pretty-prints the per-package outcome of a run.
func reportGenerate(w io.Writer, selector string, results []packageResult, opts generateOptions) {
	p := newPretty(w)
	p.title("binco %s", version)
	p.hint("selector %s · %d package(s)", selector, len(results))

	var written, wouldWrite, skipped, failed int
	for _, r := range results {
		switch r.Status {
		case "written":
			written++
		case "would write":
			wouldWrite++
		case "skipped":
			skipped++
		case "failed":
			failed++
		}
	}
	if len(results) == 0 {
		p.blank()
		p.hint("no packages matched the selector")
		return
	}

	p.section("Packages")
	rows := make([][]string, 0, len(results))
	for _, r := range results {
		var status string
		switch r.Status {
		case "written":
			status = p.status("ok", r.Status)
		case "would write":
			status = p.status("warn", r.Status)
		case "failed":
			status = p.status("bad", r.Status)
		default:
			status = p.paint(ansiDim, r.Status)
		}
		size := ""
		if r.Bytes > 0 {
			size = fmt.Sprintf("%d B", r.Bytes)
		}
		rows = append(rows, []string{r.Package, status, size, r.Output})
	}
	p.table([]string{"PACKAGE", "STATUS", "SIZE", "OUTPUT"}, rows)

	p.blank()
	var parts []string
	if written > 0 {
		parts = append(parts, fmt.Sprintf("%d written", written))
	}
	if wouldWrite > 0 {
		parts = append(parts, fmt.Sprintf("%d would be written", wouldWrite))
	}
	if skipped > 0 {
		parts = append(parts, fmt.Sprintf("%d skipped", skipped))
	}
	if failed > 0 {
		parts = append(parts, fmt.Sprintf("%d failed", failed))
	}
	p.hint("%s", strings.Join(parts, " · "))
	if opts.Dry {
		p.hint("dry run: no files were changed")
	}
}

// displayPath shortens a path relative to the working directory when it is
// inside it.
func displayPath(path string) string {
	cwd, err := os.Getwd()
	if err != nil {
		return path
	}
	rel, err := filepath.Rel(cwd, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return path
	}
	return rel
}
