// Command binco generates binco serializers from //binco: comments.
//
// The command scans the selected Go packages for //binco: directives attached
// to the package clause, type declarations and struct fields, renders the usual
// emitter.Generator program, runs it, and writes the generated source to
// binco.gen.go in each package. See the repository README for the directive
// language and "binco --help" for the complete comment format.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/rs/zerolog/log"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

// run executes the command with the given arguments (without the program name)
// and returns the process exit code.
func run(args []string) int {
	opts, err := parseOptions(args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printUsage(os.Stdout)
			return 0
		}
		fmt.Fprintf(os.Stderr, "binco: %v\n", err)
		printUsage(os.Stderr)
		return 2
	}
	if opts.version {
		fmt.Printf("binco version %s\n", version)
		return 0
	}
	closeFile, err := setupLogging(logOptions{
		Level:         opts.logLevel,
		LevelExplicit: opts.levelExplicit,
		File:          opts.logFile,
		Verbose:       opts.verbose,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "binco: %v\n", err)
		return 1
	}
	defer closeFile()

	ctx := context.Background()
	if opts.scan {
		err = runScan(ctx, opts.selector)
	} else {
		err = runGenerate(ctx, opts.selector, opts.outName, generateOptions{
			Debug: opts.debug,
			Dry:   opts.dryRun,
		})
	}
	if err != nil {
		log.Error().Err(err).Msg("binco failed")
		return 1
	}
	return 0
}
