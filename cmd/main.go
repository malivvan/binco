// Command binco generates binco serializers from //binco: comments.
//
// The command scans the selected Go packages for //binco: directives attached
// to the package clause, type declarations and struct fields, renders the usual
// emitter.Generator program, runs it, and writes the generated source to
// binco.gen.go in each package. See the repository README for the directive
// language and "binco --help" for the complete comment format.
package main

import (
	"os"

	"github.com/rs/zerolog/log"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

// run executes the command with the given arguments (without the program name)
// and returns the process exit code.
func run(args []string) int {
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
