//go:build ignore

// Command binco generates binco serializers from //binco: comments.
//
// It is the entry point of the command implemented by the package cli. The
// build-ignore tag keeps this file out of the library package: run it with
// "go run main.go" or build it with "go build -o binco main.go".
package main

import (
	"os"

	"github.com/malivvan/binco/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
