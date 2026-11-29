package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
)

// pkgInfo is the part of `go list -json` the tool needs.
type pkgInfo struct {
	Dir        string
	ImportPath string
	Name       string
	ModuleDir  string
}

// goListEntry is the JSON shape of one `go list -json` object.
type goListEntry struct {
	Dir        string
	ImportPath string
	Name       string
	Module     *struct {
		Dir string
	}
}

// expandSelector resolves a package selector the way `go test` accepts it.
//
// The selector is passed verbatim to `go list -json` in dir (the process
// working directory when dir is empty): ".", "./...", import paths, path
// wildcards and "all" all behave exactly as they do for the go tool.
func expandSelector(ctx context.Context, selector string) ([]pkgInfo, error) {
	return expandSelectorMod(ctx, selector, false)
}

// expandSelectorMod is expandSelector with an optional read-only guarantee:
// with readOnly it passes -mod=readonly, so resolving the packages cannot
// update go.mod or go.sum.
func expandSelectorMod(ctx context.Context, selector string, readOnly bool) ([]pkgInfo, error) {
	args := []string{"list"}
	if readOnly {
		args = append(args, "-mod=readonly")
	}
	args = append(args, "-json", selector)
	cmd := exec.CommandContext(ctx, "go", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("go list %s: %w: %s", selector, err, stderr.String())
	}
	var out []pkgInfo
	dec := json.NewDecoder(&stdout)
	for {
		var entry goListEntry
		err := dec.Decode(&entry)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("go list %s: decoding output: %w", selector, err)
		}
		info := pkgInfo{
			Dir:        entry.Dir,
			ImportPath: entry.ImportPath,
			Name:       entry.Name,
		}
		if entry.Module != nil {
			info.ModuleDir = entry.Module.Dir
		}
		out = append(out, info)
	}
	return out, nil
}
