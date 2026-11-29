// Package cli implements the binco code-generation command.
//
// The command scans the selected Go packages for //binco: directives attached
// to the package clause, type declarations and struct fields, renders the usual
// codegen.Generator program, runs it, and writes the generated source to
// binco.gen.go in each package. See the repository README for the directive
// language.
//
// The repository root holds the main package that calls Run, behind a
// build-ignore tag so the root package stays the library.
package cli

import (
	"github.com/rs/zerolog/log"
)

// Run executes the command with the given arguments (without the program name)
// and returns the process exit code.
func Run(args []string) int {
	root := newRootCmd()
	root.SetArgs(normalizeFlagSpelling(args, root))
	code := 0
	if err := root.Execute(); err != nil {
		log.Error().Err(err).Msg("binco failed")
		code = 1
	}
	logClose()
	return code
}
