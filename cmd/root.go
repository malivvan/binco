package main

import (
	"github.com/spf13/cobra"
)

// version is the reported CLI version; override with -ldflags at release time.
var version = "devel"

// logClose closes the JSON log file, when one was opened.
var logClose = func() {}

// cliOptions holds the flags of the root command.
type cliOptions struct {
	debug    bool
	dry      bool
	logFile  string
	logLevel string
	outName  string
}

// newRootCmd builds the `binco` command.
func newRootCmd() *cobra.Command {
	opts := &cliOptions{}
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
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			closeFile, err := setupLogging(logOptions{
				Level:         opts.logLevel,
				LevelExplicit: flagChanged(cmd, "loglevel"),
				File:          opts.logFile,
				Debug:         opts.debug,
			})
			if err != nil {
				return err
			}
			logClose = closeFile
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			selector := "."
			if len(args) == 1 {
				selector = args[0]
			}
			return runGenerate(cmd.Context(), selector, opts.outName, generateOptions{
				Debug: opts.debug,
				Dry:   opts.dry,
			})
		},
	}
	cmd.PersistentFlags().BoolVar(&opts.debug, "debug", false,
		"verbose logging; keep the temporary generator program")
	cmd.PersistentFlags().BoolVar(&opts.dry, "dry", false,
		"report what would be generated without writing any file")
	cmd.PersistentFlags().StringVar(&opts.logFile, "logfile", "",
		"write a JSON log to this file, in addition to the console")
	cmd.PersistentFlags().StringVar(&opts.logLevel, "loglevel", "info",
		"minimum log level: trace, debug, info, warn, error, fatal, panic or disabled")
	cmd.Flags().StringVarP(&opts.outName, "output", "o", "binco.gen.go",
		"generated file name, relative to each package directory")
	return cmd
}
