# binco CLI

The `binco` CLI is the main package `./cmd` of this module. It walks
Go packages, applies the code generator and writes the serializers to disk; the
read-only modes check or print what it would do.

## Install the CLI

The `binco` CLI applies the code generator to your packages. It is the main
package `./cmd` of this module, so the usual command installs it:

```bash
go install github.com/malivvan/binco/cmd@latest
```

Every release also publishes the uncompressed binary for each target in the CLI
release matrix (`CLI_TARGETS` in the Makefile, mirrored in the publish workflow)
next to a `checksums.txt`. A downloaded binary is the executable itself: on Linux
and macOS run `chmod +x binco_linux_amd64` first, and on Windows use the `.exe`
asset. From a checkout, build the working tree instead:

```bash
make cli-build        # builds ./binco from the checkout
binco ./...           # generate the serializers of every package
```

The [command reference](#command-reference) section documents the flags and the
read-only modes. The library needs no tooling on its own:
[Install and requirements](../README.md#1-general).

## Command reference

`binco` is a command line front end for the generator: it reads `//binco:`
comments out of your types, renders the usual `gen.Generator` program,
runs it, and writes `binco.gen.go` next to the package. The implementation is
the main package `./cmd` of this module, so it links the library and its single
generator dependency, and `go install` builds it like any other command.

```bash
go install github.com/malivvan/binco/cmd@latest
make cli-build                  # or: cd cmd && go build -o ../binco .
cd cmd && go run . ./...        # run from a checkout without installing
binco ./...                     # every package in the module
binco ./pkg/people              # one package
binco .                         # the current directory (the default)
```

The selector has the same meaning as the argument of `go test`: `.`, `./...`,
an import path, a wildcard or `all`. Every flag accepts both the Go-style
single-dash spelling and the GNU double-dash one (`-debug` or `--debug`).

| Flag | Meaning |
|------|---------|
| `-o`, `-output` | generated file name, relative to each package directory (default `binco.gen.go`) |
| `-verbose` | verbose logging: also show debug events |
| `-debug` | keep the temporary generator program on disk, and continue after a failing package |
| `-dry-run` | dry run: scan, render and validate, but change nothing |
| `-check` | verify that generated files are up to date, write nothing, and exit nonzero when stale or missing |
| `-scan` | read-only audit of the selected packages for encodings binco could replace |
| `-version` | print the version and exit |
| `-h`, `-help` | print the full usage and exit |

Logs are plain console lines on stderr; `-verbose` adds debug events. Every
generation run ends with an aligned table on stdout listing each package,
whether it was written, skipped or failed, the size of the result and its path;
a dry run shows `would write`.

**Read-only modes.** `-dry-run`, `-check` and `-scan` never modify the selected
packages: they write no generated file, no `binco.failed.gen.go` diagnostic and
no kept generator (even when `-debug` is also set, which logs a warning), and
they resolve packages with `-mod=readonly` so `go.mod` stays untouched. A
package without directives is skipped; a failing package stops the run at the
first error, and `-debug` lets the run continue across packages for triage.

**Directive syntax**

The same reference is printed by `binco --help`: the syntax, scopes, every key
per scope, the accepted values, type references and examples all live in the
command's help text, so the comment format is available without this file.

A directive is a line comment whose text begins with `binco:`; both
`//binco:...` and `// binco:...` are accepted. The payload is a `;`-separated
list of bare flags and `key=value` settings. Values may not contain whitespace,
a trailing `;` is ignored, and several consecutive `//binco:` lines in one
comment group are concatenated. A package or type directive applies to the
declaration immediately below it, with no blank line in between; a field
directive is a trailing comment on the field's own line.

| Scope | Attached to |
|-------|-------------|
| package | the `package` clause |
| type | a `type` declaration |
| field | the field's line, as a trailing comment |

**Package keys**

| Key | Generated code |
|-----|----------------|
| `byte` | `Byte: true` |
| `wire` | `Wire: true` |
| `hash` | `Hash: true` |
| `string` | `String: true` |
| `unsafe` | `Mode: gen.ModeUnsafe` |
| `hybrid` | `Mode: gen.ModeHybrid` |
| `path=<import path>` | `PkgPath: ...`, overriding the detected path |
| `package=<name>` | `Package: ...` |
| `import=<path>` / `import=<path>:<alias>` | `Imports: []gen.Import{{Path: ...}}` with an optional `Alias` |

`byte` and `wire` are independent and may be combined; with neither, byte is
generated. `hash` adds the `<Type>Hash` constant. `string` adds a
`String() string` method to every generated type. `unsafe` and `hybrid` are
mutually exclusive and apply to the byte codecs. All six are generator-wide: a
flag on a type is hoisted to the package. `import` may be repeated. The
type-option keys below are also accepted at package scope, where they become
the defaults of every directed type.

**Type keys**

| Key | Generated code |
|-----|----------------|
| `byte`, `wire`, `hash`, `string`, `unsafe`, `hybrid` | hoisted to the package (see above) |
| `serializer=<name>` | `SerializerNames: map[reflect.Type]string{...}` |
| `validator=<name>` | `Validator: ...` on the struct or type config |
| `num=<enc>` | `NumEncoding: ...` |
| `lenenc=<enc>` | `LenEncoding: ...` |
| `lenvalidator=<name>` | `LenValidator: ...` |
| `elemvalidator=<name>` | `ElemValidator: ...` |
| `keyvalidator=<name>` | `KeyValidator: ...` |
| `time=<unit>` | `TimeUnit: ...` |
| `underlyingtime` / `underlyingtime=<unit>` | `UnderlyingTime: &gen.UnderlyingTimeConfig{...}` for a `time.Time` wrapper |
| `instances=<TypeRef>[:<Name>]` | one concrete instantiation of a generic type |

The numeric encodings are `varint`, `varintpositive`, `fixed` and `undefined`;
the time units are `sec`, `milli`, `micro`, `nano` and their `...utc` forms
(`secutc` decodes to UTC). `numenc`, `len`, `lenval`, `elemval` and `keyval`
are accepted as shorter spellings of `num`, `lenenc`, `lenvalidator`,
`elemvalidator` and `keyvalidator`.

**Field keys**

| Key | Generated code inside `gen.FieldConfig{...}` |
|-----|-----------------------------------------------|
| `ignore` | `Ignore: true` |
| `validator=<name>` | `Validator: ...` |
| `num=<enc>`, `lenenc=<enc>`, `time=<unit>` | `NumEncoding`, `LenEncoding`, `TimeUnit` |
| `lenvalidator`, `elemvalidator`, `keyvalidator` | `LenValidator`, `ElemValidator`, `KeyValidator` |

`gen.StructConfig.Fields` is positional: the CLI emits exactly one entry per struct
field, in declaration order, including ignored fields. A multi-name field
(`A, B string`) gets one call per name. Write a field directive after the
field, as in `Born time.Time //binco:time=secutc`.

**Auditing a codebase**

`binco -scan <selector>` does not generate anything: it walks the selected
packages, finds imports of common encodings binco could replace, counts their
selector uses and prints a detailed report on stdout:

```
$ binco -scan ./...
binco devel · encoding scan
selector ./... · 12 package(s), 84 file(s), 3 already import binco

JSON - 4 import(s), 31 use(s)
PACKAGE                  LOCATION             ALIAS  USES  FIRST USE             IMPORT
example.com/app/client   client/client.go:9   json      18  client/client.go:41   encoding/json
example.com/app/store    store/state.go:6     json       7  store/state.go:20     encoding/json
...
keep JSON at external interfaces; use binco for internal payloads

Summary
FORMAT  IMPORTS  USES
Gob           1     2
JSON          4    31

5 import(s) of known non-binco encodings, 33 selector use(s)
binco is a schema-driven binary format for typed values: a good fit for internal
wire formats and storage; JSON, YAML, XML and CSV usually stay at external boundaries.
```

The scan covers the standard `encoding` packages relevant to data (JSON, gob,
XML, CSV, ASN.1, binary, base64 and hex) plus YAML, MessagePack, CBOR,
protobuf, Thrift, Avro and BSON, including their common third-party packages.
It reports imports and `<alias>.Name` uses in the same file, so a finding is
evidence to review, not a guess; a package that already imports binco is
marked in the header so a partial migration is visible.

**Type references**

A type reference is a local identifier, optionally instantiated (`Person`,
`Foo[Int]`), or a foreign reference whose import path comes before the last `.`
(`example.com/app/impl.Envelope`, `example.com/app/pair.Pair[A,B]`). Generic
arguments are references too.

**A complete example**

`pkg/people/types.go`:

```go
// Package people declares the people types.
//
//binco:byte;wire;hash
package people

import "time"

//binco:validator=validatePerson
type Person struct {
	internalID uint64    //binco:ignore
	Born       time.Time //binco:time=secutc
	Name       string
}

func validatePerson(Person) error { return nil }

//binco:num=fixed
type Count int
```

```bash
binco ./pkg/people
```

writes `pkg/people/binco.gen.go`, the file the generator program from
[Getting started](../gen/README.md#getting-started) would produce:

```go
// Code generated by binco/gen. DO NOT EDIT.

package people

var PersonByteCodec = personByteCodec{}
var PersonWireCodec = personWireCodec{}
const PersonHash = "..."
var CountByteCodec = countByteCodec{}
var CountWireCodec = countWireCodec{}
```

Because `wire` is set, the wire serializers take a `wire.Reader` and a
`wire.Writer`; `byte` adds the `[]byte` serializers, and `hash` adds the
`PersonHash` constant. Each format can be requested alone, exactly as in
[Wire mode](../gen/README.md#wire-mode). The result is ordinary generated code:
commit it and run the CLI in CI to fail when it drifts.

Release binaries are built with `-trimpath -ldflags='-s -w'` and report the
release tag (`-X main.version=<tag>`): `make cli-build` and
`make cli-release GOOS=… GOARCH=… OUT=… CLI_VERSION=…` always pass them, and the
release job builds every target through `cli-release`. Local builds report the
nearest git tag (via `git describe`), and a `-ldflags` value always wins.

The CLI release matrix is the 9 OS/architecture pairs (Linux amd64/arm64/386/arm,
Darwin amd64/arm64, Windows amd64/arm64/386). It is declared as `CLI_TARGETS` in
the Makefile and, because the publish job does not read the Makefile's
variables, as `CLI_TARGETS` in `.github/workflows/ci.yml` as well.
`make cli-targets` prints it, `make cli-cross` builds it, the CI `Build` job
compiles every package for each entry as a matrix, and the `CLI matrix` job fails
when the two lists differ, so the published assets cannot drift from the
declared contract. Every target also builds as a
`go install` from source. wasm, plan9, aix, mips, loong64, riscv64, s390x and the
BSDs are not shipped as CLI binaries.

The release runs the repository benchmarks first and appends a styled
benchmark table to the draft release body. Every target's binary is then built
and uploaded as it is - no archive, so a download is the executable - a
`checksums.txt` is generated from those binaries, and only then is the draft
published. A failed CLI build therefore leaves an invisible draft instead of a
public tag with no binaries.
