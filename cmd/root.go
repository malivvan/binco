package main

import (
	"flag"
	"fmt"
	"io"
	"runtime/debug"
)

// version is the reported CLI version; a release build overrides it with
// -ldflags, and a go install build falls back to its module version.
var version = "devel"

func init() {
	if version != "devel" {
		return
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		version = moduleVersion(info, version)
	}
}

// moduleVersion returns the version recorded in the build info when it names a
// real module version, and fallback otherwise.
func moduleVersion(info *debug.BuildInfo, fallback string) string {
	if info == nil || info.Main.Version == "" || info.Main.Version == "(devel)" {
		return fallback
	}
	return info.Main.Version
}

// cliOptions holds the parsed command line.
type cliOptions struct {
	debug    bool
	dryRun   bool
	scan     bool
	verbose  bool
	version  bool
	logFile  string
	logLevel string
	outName  string
	selector string
	// levelExplicit reports whether -loglevel was given, so -verbose does not
	// override it.
	levelExplicit bool
}

// Usage is printed by -h and --help.
const usageText = `Usage: binco [flags] [selector]
Generate binco serializers from //binco: comments.

binco is short for BINary COdec: a schema-driven binary format for Go values,
with a generator that writes the serializers.

The tool scans the selected packages for //binco: directives attached to the
package clause, type declarations and struct fields, renders the usual
emitter.Generator program, runs it, and writes the generated serializers to
binco.gen.go in each package.

The selector has the same meaning as the argument of "go test": ".", "./...",
an import path, a wildcard or "all". It defaults to ".".

Flags accept both the Go-style single-dash spelling and the GNU double-dash
one: -debug and --debug are the same, and -o is the shorthand of -output.
-dry-run and -scan are read-only: they write no generated file, no
binco.failed.gen.go and no kept generator, and they run the go tool with
-mod=readonly.

COMMENT FORMAT

A directive is a line comment whose text begins with binco:, either
"//binco:..." or "// binco:...". The payload after the prefix is a
semicolon-separated list of parameters. A parameter is one of:

  flag        a bare lowercase identifier: stream, unsafe, notunsafe,
              interface, versioned, typed, register, marshaller, ignore,
              underlyingtime
  key=value   split on the first '=', the key a lowercase identifier; the
              value is trimmed, may not contain whitespace, and uses commas
              to separate list entries

A trailing ';' and empty items are ignored. Consecutive //binco: lines in one
comment group are joined with ';', so a long directive can wrap. Package and
type directives sit on the line immediately above their declaration: a blank
line in between detaches the directive. Ordinary doc lines in the same group
are ignored.

A field directive is a trailing comment on the field's own line; a directive
above the field is still accepted. The scanner reads the trailing comment
first.

  // Package people declares the people types.
  //
  //binco:stream
  package people

  //binco:dtm=1;typed;validator=validatePerson
  type Person struct {
      internalID uint64    //binco:ignore
      Born       time.Time //binco:time=secutc
      Name       string
  }

SCOPES

  package   attached to the package clause
  type      attached to a type declaration
  field     the field's line, as a trailing comment

PACKAGE SCOPE

  stream                    genopts.WithStream()
  unsafe                    genopts.WithUnsafe()
  notunsafe                 genopts.WithNotUnsafe()
  path=<import path>        genopts.WithPath(...); overrides go list
  package=<name>            genopts.WithPackage(...); overrides go list
  import=<path>             genopts.WithImport(...)
  import=<path>:<alias>     genopts.WithImportAlias(...)
  any=<ref,...>             RegisterInterface(reflect.TypeFor[any](), ...)
  anydefined=<ref,...>      the same, with intropts.WithDefinedTypeImpl(...)
  validator=<name>          default validator for every directed type
  num=<enc>                 default tpopts.WithNumEncoding(...)
  lenenc=<enc>              default tpopts.WithLenEncoding(...)
  lenvalidator=<name>       default tpopts.WithLenValidator(...)
  elemvalidator=<name>      default tpopts.WithElemValidator(...)
  keyvalidator=<name>       default tpopts.WithKeyValidator(...)
  time=<unit>               default tpopts.WithTimeUnit(...)

import, any and anydefined may be repeated. stream, unsafe and notunsafe are
mutually exclusive and generator-wide; the check covers flags hoisted from
types. The type-option keys are defaults: a type or field setting overrides
them. A package-scope validator becomes the validator of each struct or
defined type, not of its fields.

TYPE SCOPE

  stream, unsafe, notunsafe   hoisted to the package (see above)
  interface                   an interface dispatcher
  versioned                   a versioned dispatcher
  typed                       an additional g.AddTyped(...)
  serializer=<name>           genopts.WithSerializer(...)
  dtm=<positive int>          genopts.WithDTM(...)
  validator=<name>            stopts.WithValidator / tpopts.WithValidator
  num=<enc>                   tpopts.WithNumEncoding(...)
  lenenc=<enc>                tpopts.WithLenEncoding(...)
  lenvalidator=<name>         tpopts.WithLenValidator(...)
  elemvalidator=<name>        tpopts.WithElemValidator(...)
  keyvalidator=<name>         tpopts.WithKeyValidator(...)
  time=<unit>                 tpopts.WithTimeUnit(...)
  underlyingtime              stopts.WithUnderlyingTime()
  underlyingtime=<unit>       stopts.WithUnderlyingTime(
                                stopts.WithUnderlyingTimeUnit(...))
  impls=<ref,...>             intropts.WithImpl / intropts.WithStructImpl
  definedimpls=<ref,...>      intropts.WithDefinedTypeImpl (register form)
  register                    use RegisterInterface instead of AddInterface
  marshaller                  intropts.WithMarshaller /
                              intropts.WithRegisterMarshaller
  versions=<ref[:migration],...>
                              veropts.WithVersion / WithCurrentVersion

An interface declaration must carry interface or versioned. register,
marshaller and impls require interface; definedimpls requires interface and
register; versions requires versioned and exactly one entry without a
:migration (the current version). typed does not apply to interface or
versioned declarations. For a struct, the type-option keys are the defaults
of its fields.

FIELD SCOPE

  ignore                    fldopts.WithIgnore()
  validator=<name>          fldopts.WithType(tpopts.WithValidator(...))
  num=<enc>, lenenc=<enc>, time=<unit>
                            the matching tpopts option inside WithType
  lenvalidator=<name>, elemvalidator=<name>, keyvalidator=<name>
                            the matching tpopts option inside WithType

stopts.WithField is positional: the tool emits exactly one call per struct
field in declaration order, including ignored fields. A field that declares
several names (A, B string) counts once per name. ignore cannot be combined
with other field options.

VALUES

  num, lenenc   varint | varintpositive | raw | undefined
  time          sec | milli | micro | nano | secutc | milliutc | microutc |
                nanoutc

The aliases numenc=num, len=lenenc, lenval=lenvalidator, elemval=elemvalidator
and keyval=keyvalidator are accepted. Keys that are not valid for the scope,
repeated single-value keys and values containing whitespace are errors.

TYPE REFERENCES

A value that names types (impls, definedimpls, any, anydefined, versions) is a
comma-separated list of references:

  Person                            a type in the target package
  Foo[Int]                          a generic instantiation
  example.com/app/impl.Envelope     a foreign type
  example.com/app/pair.Pair[A,B]    a foreign generic type

A reference is split on the last top-level '.', and the left side is an import
path when it contains '/' or '.'. Generic arguments are references too.

The any registration uses reflect.TypeFor[any]() and is emitted before every
type call, because a struct that holds any needs it first. Register each
implementation once: a type registered in two interfaces fails with
binco.ErrDuplicateDTM.

EXAMPLES

  //binco:any=Login,Count;anydefined=Count
  package events

  //binco:interface;impls=Circle,Square;marshaller
  type Shape interface { area() float64 }

  //binco:versioned;versions=PersonV1:toV2,PersonV2
  type Person = PersonV2

Run "binco -scan <selector>" to audit a codebase for other encodings that
binco could replace, and "binco -dry-run <selector>" to validate the comments
without writing any file.
`

// newFlagSet registers the flags on opts. The standard flag package accepts
// both -flag and --flag, so the documented single-dash spellings need no
// normalization.
func newFlagSet(opts *cliOptions) *flag.FlagSet {
	fs := flag.NewFlagSet("binco", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	fs.BoolVar(&opts.debug, "debug", false,
		"keep the temporary generator program; continue after a failing package")
	fs.BoolVar(&opts.dryRun, "dry-run", false,
		"report what would be generated without writing any file")
	fs.BoolVar(&opts.scan, "scan", false,
		"scan for encodings binco could replace instead of generating")
	fs.BoolVar(&opts.verbose, "verbose", false,
		"verbose logging: set the level to debug unless -loglevel is given")
	fs.BoolVar(&opts.version, "version", false, "print the version and exit")
	fs.StringVar(&opts.logFile, "logfile", "",
		"write a JSON log to this file, in addition to the console")
	fs.StringVar(&opts.logLevel, "loglevel", "info",
		"minimum log level: trace, debug, info, warn, error, fatal, panic or disabled")
	fs.StringVar(&opts.outName, "o", "binco.gen.go",
		"generated file name, relative to each package directory")
	fs.StringVar(&opts.outName, "output", "binco.gen.go",
		"generated file name, relative to each package directory")
	return fs
}

// parseOptions parses args (without the program name). "-h" and "--help" return
// flag.ErrHelp.
func parseOptions(args []string) (*cliOptions, error) {
	opts := &cliOptions{logLevel: "info", outName: "binco.gen.go", selector: "."}
	fs := newFlagSet(opts)
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "loglevel" {
			opts.levelExplicit = true
		}
	})
	switch fs.NArg() {
	case 0:
	case 1:
		opts.selector = fs.Arg(0)
	default:
		return nil, fmt.Errorf("want at most one selector, got %d", fs.NArg())
	}
	return opts, nil
}

// printUsage writes the complete help text, including the flag defaults.
func printUsage(w io.Writer) {
	_, _ = fmt.Fprint(w, usageText)
	_, _ = fmt.Fprintln(w)
	fs := newFlagSet(&cliOptions{})
	fs.SetOutput(w)
	fs.PrintDefaults()
}
