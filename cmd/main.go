// Command binco generates binco serializers from //binco: comments.
//
// The command scans the selected Go packages for directives attached to the
// package clause, type declarations and struct fields, renders the usual
// codegen.Generator program, runs it, and writes the generated source to
// binco.gen.go in each package. See the repository README for the directive
// language.
package main

import (
	"os"

	"github.com/rs/zerolog/log"
)

func main() {
	root := newRootCmd()
	root.SetArgs(normalizeFlagSpelling(os.Args[1:], root))
	code := 0
	if err := root.Execute(); err != nil {
		log.Error().Err(err).Msg("binco failed")
		code = 1
	}
	logClose()
	os.Exit(code)
}
