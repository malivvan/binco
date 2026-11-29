package main

import (
	"strings"

	"github.com/spf13/cobra"
)

// normalizeFlagSpelling accepts Go-style single-dash long flags.
//
// pflag only knows --long and -s, but the tool documents and accepts -scan,
// -dry, -logfile and -loglevel as well. A single-dash token is rewritten to its
// double-dash form when it names a long flag of the command and is not itself a
// shorthand; everything else, including unknown flags, is left for pflag to
// reject.
func normalizeFlagSpelling(args []string, cmd *cobra.Command) []string {
	out := make([]string, 0, len(args))
	for _, arg := range args {
		out = append(out, normalizeFlag(arg, cmd))
	}
	return out
}

// normalizeFlag rewrites one argument when it is a single-dash long flag.
func normalizeFlag(arg string, cmd *cobra.Command) string {
	if len(arg) < 3 || arg[0] != '-' || arg[1] == '-' {
		return arg
	}
	body := arg[1:]
	name := body
	if i := strings.IndexByte(body, '='); i >= 0 {
		name = body[:i]
	}
	if lookupLongFlag(cmd, name) && !lookupShorthand(cmd, name) {
		return "-" + arg
	}
	return arg
}

// lookupLongFlag reports whether name is a long flag of cmd.
func lookupLongFlag(cmd *cobra.Command, name string) bool {
	return cmd.Flags().Lookup(name) != nil || cmd.PersistentFlags().Lookup(name) != nil
}

// lookupShorthand reports whether name is a registered shorthand of cmd.
// pflag panics when asked for a shorthand longer than one ASCII character.
func lookupShorthand(cmd *cobra.Command, name string) bool {
	if len(name) != 1 {
		return false
	}
	return cmd.Flags().ShorthandLookup(name) != nil || cmd.PersistentFlags().ShorthandLookup(name) != nil
}

// flagChanged reports whether a flag was set on the command line, checking the
// command's own flags and its persistent flags.
func flagChanged(cmd *cobra.Command, name string) bool {
	if flag := cmd.Flags().Lookup(name); flag != nil {
		return flag.Changed
	}
	if flag := cmd.PersistentFlags().Lookup(name); flag != nil {
		return flag.Changed
	}
	return false
}
