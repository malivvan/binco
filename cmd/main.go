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
	if err := newRootCmd().Execute(); err != nil {
		log.Error().Err(err).Msg("binco failed")
		os.Exit(1)
	}
}
