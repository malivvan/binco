package main

import (
	"github.com/spf13/cobra"
)

// version is the reported CLI version; override with -ldflags at release time.
var version = "devel"

// newRootCmd builds the `binco` command.
func newRootCmd() *cobra.Command {
	var (
		debug   bool
		outName string
	)
	cmd := &cobra.Command{
		Use:   "binco [flags] [selector]",
		Short: "Generate binco serializers from //binco: comments",
		Long: `Generate binco serializers from //binco: comments.

The tool scans the selected packages for //binco: directives attached to the
package clause, type declarations and struct fields, renders the usual
codegen.Generator program, runs it, and writes the generated serializers to
binco.gen.go in each package.

The selector has the same meaning as the argument of "go test": ".", "./...",
an import path, a wildcard or "all". It defaults to ".".`,
		Args:    cobra.MaximumNArgs(1),
		Version: version,
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRun: func(*cobra.Command, []string) {
			setupLogging(debug)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			selector := "."
			if len(args) == 1 {
				selector = args[0]
			}
			return runGenerate(cmd.Context(), selector, outName, debug)
		},
	}
	cmd.PersistentFlags().BoolVar(&debug, "debug", false,
		"verbose logging; keep the temporary generator program")
	cmd.Flags().StringVarP(&outName, "output", "o", "binco.gen.go",
		"generated file name, relative to each package directory")
	return cmd
}
