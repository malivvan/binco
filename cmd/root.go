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

// cliConfig holds the parsed command line.
type cliConfig struct {
	debug    bool
	dryRun   bool
	check    bool
	scan     bool
	verbose  bool
	version  bool
	outName  string
	selector string
}

// Usage is printed by -h and --help.
const usageText = `Usage: binco [flags] [selector]
Generate binco serializers from //binco: comments.

binco is short for BINary COdec: a schema-driven binary format for Go values,
with a generator that writes the serializers.

The tool scans the selected packages for //binco: directives attached to the
package clause, type declarations and struct fields, renders the usual
gen.Generator program, runs it, and writes the generated serializers to
binco.gen.go in each package.

The selector has the same meaning as the argument of "go test": ".", "./...",
an import path, a wildcard or "all". It defaults to ".".

Flags accept both the Go-style single-dash spelling and the GNU double-dash
one: -debug and --debug are the same, and -o is the shorthand of -output.
-dry-run, -check and -scan are read-only: they write no generated file, no
binco.failed.gen.go and no kept generator, and they run the go tool with
-mod=readonly. -check exits nonzero when a generated file is stale or missing.

COMMENT FORMAT

A directive is a line comment whose text begins with binco:, either
"//binco:..." or "// binco:...". The payload after the prefix is a
semicolon-separated list of parameters. A parameter is one of:

  flag        a bare lowercase identifier: stream, unsafe, hybrid,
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

  //binco:typed;validator=validatePerson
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

  stream                     gen.GeneratorConfig{Stream: true}
  unsafe                     gen.GeneratorConfig{Mode: gen.ModeUnsafe}
  hybrid                     gen.GeneratorConfig{Mode: gen.ModeHybrid}
  path=<import path>         gen.GeneratorConfig.PkgPath; overrides go list
  package=<name>             gen.GeneratorConfig.Package; overrides go list
  import=<path>              gen.GeneratorConfig.Imports
  import=<path>:<alias>      the same entry, with gen.Import.Alias set
  any=<ref,...>              RegisterInterface(reflect.TypeFor[any](),
                             gen.InterfaceRegisterConfig{StructImpls: ...})
  anydefined=<ref,...>       the same, as a gen.DefinedTypeImpl
  validator=<name>           default validator for every directed type
  num=<enc>                  default gen.TypeConfig.NumEncoding
  lenenc=<enc>               default gen.TypeConfig.LenEncoding
  lenvalidator=<name>        default gen.TypeConfig.LenValidator
  elemvalidator=<name>       default gen.TypeConfig.ElemValidator
  keyvalidator=<name>        default gen.TypeConfig.KeyValidator
  time=<unit>                default gen.TypeConfig.TimeUnit
  typehash=<bits>            gen.GeneratorConfig.TypeHash: 32, 64 (default),
                             128 or 256

import, any and anydefined may be repeated. stream, unsafe and hybrid are
mutually exclusive and generator-wide; the check covers flags hoisted from
types. The type keys are defaults: a type or field setting overrides them. A
package-scope validator becomes the validator of each struct or defined type,
not of its fields.

TYPE SCOPE

  stream, unsafe, hybrid     hoisted to the package (see above)
  interface                  AddInterface(t, gen.InterfaceConfig{Impls: ...})
  versioned                  AddVersioned(t, gen.VersionConfig{Versions: ...})
  typed                      an additional g.AddTyped(t)
  serializer=<name>          gen.GeneratorConfig.SerializerNames
  typeid=<hex>               gen.GeneratorConfig.Types: an explicit identifier
                             instead of the hash of the type's canonical name;
                             1 to 32 bytes, even number of hex digits, optional
                             0x prefix
  validator=<name>           gen.StructConfig.Validator /
                             gen.TypeConfig.Validator
  num=<enc>                  gen.TypeConfig.NumEncoding
  lenenc=<enc>               gen.TypeConfig.LenEncoding
  lenvalidator=<name>        gen.TypeConfig.LenValidator
  elemvalidator=<name>       gen.TypeConfig.ElemValidator
  keyvalidator=<name>        gen.TypeConfig.KeyValidator
  time=<unit>                gen.TypeConfig.TimeUnit
  underlyingtime             gen.StructConfig.UnderlyingTime
  underlyingtime=<unit>      the same, with gen.UnderlyingTimeConfig.Unit
  impls=<ref,...>            gen.InterfaceConfig.Impls
  definedimpls=<ref,...>     gen.InterfaceRegisterConfig.DefinedTypeImpls
  register                   RegisterInterface instead of AddInterface
  marshaller                 gen.InterfaceConfig.Marshaller /
                             gen.InterfaceRegisterConfig.Marshaller
  versions=<ref[:migration],...>
                             gen.VersionConfig.Versions
  instances=<TypeRef>[:<Name>]
                             one concrete instantiation of a generic type;
                             repeatable, structs/defined types only

An interface declaration must carry interface or versioned. register,
marshaller and impls require interface; definedimpls requires interface and
register; versions requires versioned and exactly one entry without a
:migration (the current version). typed does not apply to interface or
versioned declarations. For a struct, the type keys are the defaults of its
fields.

FIELD SCOPE

  ignore                     gen.FieldConfig.Ignore
  validator=<name>           gen.FieldConfig.Validator
  num=<enc>, lenenc=<enc>, time=<unit>
                             gen.FieldConfig.NumEncoding, .LenEncoding,
                             .TimeUnit
  lenvalidator=<name>, elemvalidator=<name>, keyvalidator=<name>
                             gen.FieldConfig.LenValidator, .ElemValidator,
                             .KeyValidator

gen.StructConfig.Fields is positional: the tool emits exactly one
gen.FieldConfig per struct field in declaration order, including ignored
fields. A field that declares several names (A, B string) counts once per
name. Ignore is a gen.FieldConfig field, so it cannot be combined with the
other field keys.

TYPE IDENTIFIERS

Type identifiers are deterministic. The generator hashes the type's canonical
identity, "package import path + '.' + type name", with XXH32 (32 bits),
XXH3-64 (64 bits, the default), XXH3-128 (128 bits) or HighwayHash-256
(256 bits). Use package-scope typehash=<bits> to select a width. Use
typeid=<hex> on a type to override the computed identifier. Two types in one
run that resolve to the same identifier fail generation with
binco.ErrDuplicateType; generation also fails when an explicit identifier is
empty, longer than 32 bytes, or collides with a computed one.

VALUES

  num, lenenc   varint | varintpositive | fixed | undefined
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
binco.ErrDuplicateType.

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
func newFlagSet(opts *cliConfig) *flag.FlagSet {
	fs := flag.NewFlagSet("binco", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	fs.BoolVar(&opts.debug, "debug", false,
		"keep the temporary generator program; continue after a failing package")
	fs.BoolVar(&opts.dryRun, "dry-run", false,
		"report what would be generated without writing any file")
	fs.BoolVar(&opts.check, "check", false,
		"verify that generated files are up to date without writing")
	fs.BoolVar(&opts.scan, "scan", false,
		"scan for encodings binco could replace instead of generating")
	fs.BoolVar(&opts.verbose, "verbose", false,
		"verbose logging: show debug events")
	fs.BoolVar(&opts.version, "version", false, "print the version and exit")
	fs.StringVar(&opts.outName, "o", "binco.gen.go",
		"generated file name, relative to each package directory")
	fs.StringVar(&opts.outName, "output", "binco.gen.go",
		"generated file name, relative to each package directory")
	return fs
}

// parseFlags parses args (without the program name). "-h" and "--help" return
// flag.ErrHelp.
func parseFlags(args []string) (*cliConfig, error) {
	opts := &cliConfig{outName: "binco.gen.go", selector: "."}
	fs := newFlagSet(opts)
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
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
	fs := newFlagSet(&cliConfig{})
	fs.SetOutput(w)
	fs.PrintDefaults()
}
