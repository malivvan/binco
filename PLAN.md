# PLAN — the `binco` CLI code-generation tool

This document is a complete, implementation-ready plan for a new CLI tool named
`binco`, living under `./cmd`, that generates binco serializer code from special
`//binco:` comments instead of a hand-written `gen/main.go` program. It is
written to be executed by another agent (e.g. Reasonix running deepseek-flash):
every file, flag, grammar rule, mapping and workflow change is spelled out.

## Progress

Executed in order; each line is committed on its own.

- [x] 1. `cmd/go.mod` + `cmd/go.sum`, module builds
- [x] 2. `directive.go` + parser tests
- [x] 3. `spec.go` (model, enums, TypeRef)
- [x] 4. `scan.go` + scanner tests
- [x] 5. `render.go` + renderer tests
- [ ] 6. `program.go`
- [ ] 7. `selector.go` + tests
- [ ] 8. `run.go`, `log.go`, `root.go`, `main.go`
- [ ] 9. `e2e_test.go`, CLI test suite
- [ ] 10. CI workflow
- [ ] 11. Makefile, `.gitignore`
- [ ] 12. README, AGENTS.md, CHANGELOG, doc-check
- [ ] 13. full verification matrix

---

## 1. Goal and scope

**Goal.** A single binary `binco` that:

1. Scans Go packages (selected exactly like `go test` selects them) for
   `//binco:` directives attached to the `package` clause, `type` declarations
   and struct fields.
2. Turns the contents behind `binco:` into full generator configuration (mode,
   stream/unsafe, DTM pins, serializers, validators, per-field options,
   interfaces, versioning, `any`).
3. Generates the *usual* generator `main` program (the same shape the README §7
   shows: `codegen.NewGenerator(...)` + `AddStruct`/`AddDefinedType`/`AddInterface`/… +
   `Generate()`), compiles and runs it, captures the generated source, writes it
   to **`binco.gen.go`** in each package, and removes the temporary generator.
4. Supports a `--debug` flag: verbose logging **and** keeping the temporary
   generator source on disk.

**In scope.**

- `./cmd` module (nested Go module) with cobra + zerolog.
- Comment DSL + parser + spec model.
- Temporary generator program renderer + executor.
- Selector expansion via `go list`.
- Tests (unit + end-to-end).
- CI workflow: build + test the CLI, and publish release binaries on every tag.
- Makefile, `.gitignore`, README, AGENTS.md, CHANGELOG updates.

**Out of scope (explicitly).**

- Changing any existing library code path. The library (`binco`, `codegen`,
  `wirefmt`, …) is **not** modified. The tool only *consumes* it.
- Generic-type arguments beyond what §7.3 describes (`Foo[Int]` is supported;
  deeper constructs like method expressions or anonymous struct literals in
  comments are not).
- Multi-file output: one combined `binco.gen.go` per package (the default the
  request asks for).

---

## 2. Key decisions and rationale

### D1. The CLI lives in its own nested module (`./cmd`)

The library module has a hard rule: **no third-party dependencies**
(AGENTS.md §1.1). `cobra` and `zerolog` are third-party. Therefore the CLI gets
its own `go.mod` under `./cmd`, so the root module stays dependency-free and
`go build ./...`, `go test ./...`, `make portable`, `go vet ./...` from the repo
root are unaffected. Verified behaviour: Go silently excludes a nested module
from the parent's `./...` patterns (no error, no warning), so existing CI keeps
working unchanged.

- Root module: `github.com/malivvan/binco` (library, unchanged).
- CLI module: `github.com/malivvan/binco/cmd` (new).

### D2. Version pins (verified against the module proxy today)

| dependency | version |
|------------|---------|
| `github.com/spf13/cobra` | `v1.10.2` |
| `github.com/rs/zerolog` | `v1.35.1` |

Their transitive requirements (committed in `cmd/go.sum`):

- `github.com/spf13/pflag v1.0.9`
- `github.com/inconshreveable/mousetrap v1.1.0`
- `github.com/mattn/go-colorable v0.1.14`
- `github.com/mattn/go-isatty v0.0.20`
- `golang.org/x/sys v0.29.0`

### D3. The CLI requires the library through a `replace` directive

`cmd/go.mod` requires `github.com/malivvan/binco v1.0.0` and adds
`replace github.com/malivvan/binco => ../`. Rationale:

- Locally and in CI the `replace` makes the CLI build against the exact working
  tree (so `go test`/`go build` inside `cmd` use the in-repo library).
- For an end user running `go install github.com/malivvan/binco/cmd@v1.0.0`,
  `replace` directives are ignored and the real released `v1.0.0` is used.

**Release-checklist note:** whenever a new version `vX.Y.Z` is tagged, bump the
`require github.com/malivvan/binco vX.Y.Z` line in `cmd/go.mod` to match.

### D4. One combined file per package, `binco.gen.go`

The generated file name is `binco.gen.go` (the request's default), writable via
`--output`. It contains the *combined* code for all directed types in the
package — exactly what a single `codegen.Generator` run produces for one
`WithPath`.

### D5. The tool emits the *usual* generator program, then runs and deletes it

No new codegen codepath. For each package the tool writes a temporary
`package main` program (the shape documented in README §7.1/§7.5), runs it with
`go run`, reads the generated source from **stdout**, writes `binco.gen.go`, and
removes the temporary directory — unless `--debug` is set.

### D6. `--debug` keeps the generator source

With `--debug`: `zerolog` level = debug, and the temporary directory (containing
`main.go`) is left in place and its path is logged. The compiled binary is never
kept (only the source), matching "generator code not removed".

---

## 3. Repository changes overview

New files (`./cmd` is a nested module):

```
cmd/
├── go.mod                 # module github.com/malivvan/binco/cmd
├── go.sum
├── main.go                # package main: entry point; wires logging + root command
├── root.go                # cobra root command, flags, Args validation
├── run.go                 # runGenerate: the per-package pipeline
├── selector.go            # expandSelector: go list -json → []pkgInfo
├── scan.go                # scanPackage: parse .go files, collect directives
├── directive.go           # tokenize/parse a //binco: payload → []param
├── spec.go                # spec model: Package, Type, Field, GenConfig, enums
├── render.go              # spec → temporary generator program source (text/template)
├── program.go             # compile+run the temp program, capture stdout/stderr
├── log.go                 # zerolog setup + terminal detection
├── render_test.go         # table tests for render.go
├── directive_test.go      # table tests for the parser
├── scan_test.go           # tests for scan.go against temp packages
├── selector_test.go       # tests for selector expansion
└── e2e_test.go            # full generate→compile→run cycle (skipped by -short)
```

Modified files:

```
.github/workflows/ci.yml   # add test-cli + release-cli jobs; extend release needs
.gitignore                 # ignore cmd-built `binco` binary and `dist/`
Makefile                   # cli-build / cli-test / cli-vet targets
README.md                  # new subsection documenting the tool (§7)
AGENTS.md                  # commands, repo map, traps
CHANGELOG.md               # Unreleased entry
PLAN.md                    # this file
```

The root `go.mod` is **not** touched.

---

## 4. Module setup (`cmd/go.mod`, `cmd/go.sum`)

Create `cmd/go.mod` with exactly this content:

```
module github.com/malivvan/binco/cmd

go 1.27.3

require (
	github.com/malivvan/binco v1.0.0
	github.com/rs/zerolog v1.35.1
	github.com/spf13/cobra v1.10.2
)

require (
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/mattn/go-colorable v0.1.14 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/spf13/pflag v1.0.9 // indirect
	golang.org/x/sys v0.29.0 // indirect
)

replace github.com/malivvan/binco => ../
```

Generate `cmd/go.sum` by running, from inside `cmd/`:

```bash
cd cmd && go mod tidy && go build ./...
```

`go mod tidy` writes the `go.sum` entries listed in §2/D2. Commit both files.

---

## 5. The `//binco:` directive language

### 5.1 Lexical rules

- A **directive** is a Go line comment whose text, after the leading `//` and any
  immediately following spaces, begins with `binco:` (case-sensitive, no space
  between `binco` and `:`). Both `//binco:…` and `// binco:…` are accepted.
- The **payload** is everything after the `binco:` prefix, trimmed.
- The payload is a list of **parameters** separated by `;`. A trailing `;` is
  allowed and ignored. Empty parameters are ignored.
- A parameter is either:
  - a **flag** — a bare identifier (`stream`, `unsafe`, `ignore`, …), or
  - a **key/value** — `key=value` (split on the **first** `=`).
- Keys and flags are lowercase identifiers `[a-z][a-z0-9]*`.
- A value is the trimmed text up to the next `;`. It must contain **no
  whitespace** and no `;`. It may contain `,` (list separator), `:` (alias /
  qualified-ref separator), `/`, `.`, `[`, `]` and `_`.
- Comma-separated **lists**: keys that take lists split their value on `,`.
- Multiple consecutive `//binco:` lines in one comment group (e.g. one above a
  `type`) are concatenated with `;` before parsing.

### 5.2 Scopes

A directive attaches to the declaration below it:

| scope | attached to | AST location |
|-------|-------------|--------------|
| **package** | the `package X` clause | `*ast.File.Doc` (comment group before `package`) |
| **type** | a `type X …` declaration | `*ast.GenDecl.Doc` or the `*ast.TypeSpec.Doc` |
| **field** | a struct field | `*ast.Field.Doc` |

### 5.3 Enum value spellings (shared)

Numeric encoding (`num`, `numenc`, `lenenc`, `len`):

| value | constant |
|-------|----------|
| `varint` | `tpopts.NumEncodingVarint` |
| `varintpositive` | `tpopts.NumEncodingVarintPositive` |
| `raw` | `tpopts.NumEncodingRaw` |
| `undefined` | `tpopts.NumEncodingUndefined` |

Time unit (`time`, `underlyingtime`):

| value | constant |
|-------|----------|
| `sec` | `tpopts.TimeUnitSec` |
| `milli` | `tpopts.TimeUnitMilli` |
| `micro` | `tpopts.TimeUnitMicro` |
| `nano` | `tpopts.TimeUnitNano` |
| `secutc` | `tpopts.TimeUnitSecUTC` |
| `milliutc` | `tpopts.TimeUnitMilliUTC` |
| `microutc` | `tpopts.TimeUnitMicroUTC` |
| `nanoutc` | `tpopts.TimeUnitNanoUTC` |

### 5.4 Type references (`TypeRef`)

Used by `impls`, `definedimpls`, `versions`, `any`, `anydefined`, `serializer` is
not a TypeRef (it is a bare identifier). Grammar:

```
TypeRef    := ident [ '[' TypeRef { ',' TypeRef } ']' ]      # generic instantiation
Reference  := TypeRef                                        # local type
            | ImportPath '.' TypeRef                         # foreign type
```

Resolution rule: a `Reference` that contains a `/` **or** whose text before the
last `.` contains a `.` is a foreign type — split on the **last** `.`; the left
side is the import path, the right side is the (possibly generic) type name. A
bare identifier is a local type in the target package.

Examples: `Person` (local), `Foo[Int]` (local generic), `example.com/app/impl.Envelope`
(foreign), `example.com/app/pair.Pair[A,B]` (foreign generic).

### 5.5 Package-scope keys

| key | form | generated code |
|-----|------|----------------|
| `stream` | flag | `genopts.WithStream()` |
| `unsafe` | flag | `genopts.WithUnsafe()` |
| `notunsafe` | flag | `genopts.WithNotUnsafe()` |
| `path` | `path=<import path>` | `genopts.WithPath("…")` (overrides auto-detected) |
| `package` | `package=<name>` | `genopts.WithPackage("…")` |
| `import` | `import=<path>` | `genopts.WithImport("…")` |
| `import` | `import=<path>:<alias>` | `genopts.WithImportAlias("…", "…")` |
| `any` | `any=<TypeRef,…>` | `g.RegisterInterface(reflect.TypeFor[any](), intropts.WithStructImpl(…), …)` |
| `anydefined` | `anydefined=<TypeRef,…>` | same, but `intropts.WithDefinedTypeImpl(…)` |

`import`, `any`, `anydefined` may appear more than once (repeatable). `stream`/
`unsafe`/`notunsafe` are mutually exclusive: combining two is an error.

### 5.6 Type-scope keys

| key | form | generated code |
|-----|------|----------------|
| `stream` / `unsafe` / `notunsafe` | flag (hoisted) | same as package scope; applies package-wide |
| `interface` | flag | generate an interface dispatcher (see below) |
| `versioned` | flag | generate a versioned serializer (see below) |
| `typed` | flag | additionally `g.AddTyped(reflect.TypeFor[pkg.X]())` after the base call |
| `serializer` | `serializer=<name>` | `genopts.WithSerializer(reflect.TypeFor[pkg.X](), "name")` |
| `dtm` | `dtm=<positive int>` | `genopts.WithDTM(reflect.TypeFor[pkg.X](), N)` |
| `validator` | `validator=<name>` | struct/defined-type validator |
| `num` / `numenc` | `num=<enc>` | `tpopts.WithNumEncoding(…)` |
| `lenenc` / `len` | `lenenc=<enc>` | `tpopts.WithLenEncoding(…)` |
| `lenvalidator` / `lenval` | `=<name>` | `tpopts.WithLenValidator("…")` |
| `elemvalidator` / `elemval` | `=<name>` | `tpopts.WithElemValidator("…")` |
| `keyvalidator` / `keyval` | `=<name>` | `tpopts.WithKeyValidator("…")` |
| `time` | `time=<unit>` | `tpopts.WithTimeUnit(…)` |
| `underlyingtime` | flag | `stopts.WithUnderlyingTime()` |
| `underlyingtime` | `underlyingtime=<unit>` | `stopts.WithUnderlyingTime(stopts.WithUnderlyingTimeUnit(tpopts.TimeUnitX))` |
| `impls` | `impls=<TypeRef,…>` | interface dispatcher implementations |
| `register` | flag | use the `Register*` form instead of the `Add*` form |
| `marshaller` | flag | `intropts.WithMarshaller()` / `intropts.WithRegisterMarshaller()` |
| `versions` | `versions=<TypeRef[:migration],…>` | versioned versions |

Mode flags (`stream`/`unsafe`/`notunsafe`) are generator-wide: if they appear on
a type, they are hoisted to package scope; conflicting values across directives
in one package are an error.

### 5.7 Field-scope keys

| key | form | generated code (inside `stopts.WithField(…)`) |
|-----|------|-----------------------------------------------|
| `ignore` | flag | `fldopts.WithIgnore()` |
| `validator` | `=<name>` | `fldopts.WithType(tpopts.WithValidator("…"))` |
| `num` / `numenc` | `=<enc>` | `fldopts.WithType(tpopts.WithNumEncoding(…))` |
| `time` | `=<unit>` | `fldopts.WithType(tpopts.WithTimeUnit(…))` |
| `lenenc` / `len` | `=<enc>` | `fldopts.WithType(tpopts.WithLenEncoding(…))` |
| `lenvalidator` / `lenval` | `=<name>` | `fldopts.WithType(tpopts.WithLenValidator("…"))` |
| `elemvalidator` / `elemval` | `=<name>` | `fldopts.WithType(tpopts.WithElemValidator("…"))` |
| `keyvalidator` / `keyval` | `=<name>` | `fldopts.WithType(tpopts.WithKeyValidator("…"))` |

**Positional rule (critical, AGENTS.md §13).** `stopts.WithField` is positional:
the temp program must emit exactly one `stopts.WithField(...)` per struct field,
in declaration order — `stopts.WithField()` for undirected fields, the
configured form for directed ones. An ignored field does **not** shift the
positions.

### 5.8 Interface and versioned resolution

An interface declaration (`type X interface{ … }`) must carry either `interface`
or `versioned`; otherwise the scanner errors. Behaviour:

- `interface` **without** `register` and **with** `impls=A,B`:
  `g.AddInterface(reflect.TypeFor[pkg.X](), intropts.WithImpl(reflect.TypeFor[<A>]()), intropts.WithImpl(reflect.TypeFor[<B>]()))`.
  The implementations must be generated by their own directives in the package.
  Add `intropts.WithMarshaller()` when `marshaller` is set.
- `interface` **with** `register` and `impls=A,B` (all struct impls):
  `g.RegisterInterface(reflect.TypeFor[pkg.X](), intropts.WithStructImpl(reflect.TypeFor[<A>]()), …)`.
  `definedimpls=C,D` adds `intropts.WithDefinedTypeImpl(reflect.TypeFor[<C>]()), …`.
  `marshaller` → `intropts.WithRegisterMarshaller()`. The impls are auto-generated
  by `RegisterInterface`; they must **not** also carry their own directives.
- `versioned` **with** `versions=Old:toNew,Current` (exactly one entry without a
  `:migration` is the current version):
  `g.RegisterVersioned(reflect.TypeFor[pkg.X](), veropts.WithVersion(reflect.TypeFor[pkg.Old](), "toNew"), veropts.WithCurrentVersion(reflect.TypeFor[pkg.Current]()))`.
  The version types may be local or foreign.
- `versioned` **without** `versions=` → `g.AddVersioned(reflect.TypeFor[pkg.X]())`
  (versions registered elsewhere; rare, documented for completeness).

### 5.9 Concrete DSL examples

```go
// Package people declares the domain types.
//
//binco:stream;validator=validatePerson;time=milli
package people
```

```go
//binco:stream;dtm=3;typed;validator=validatePerson
type Person struct {
	//binco:ignore
	internalID uint64
	//binco:validator=validateBorn;time=secutc
	Born     time.Time
	Lastname string
	Surname  string
}
```

```go
//binco:interface;impls=Circle,Square;marshaller
type Shape interface { area() float64 }

//binco:typed
type Circle struct { R float64 }

//binco:typed
type Square struct { S float64 }
```

```go
//binco:any=Login,Count;anydefined=Count
// (note: Count is a defined type; Login a struct)
```

```go
//binco:versioned;versions=PersonV1:toV2,PersonV2
type Person = PersonV2

//binco:typed;dtm=1
type PersonV1 struct { Name string }

//binco:typed;dtm=2
type PersonV2 struct { First, Last string }
```

(These examples refine the request's sample: the original
`//binco:stream;key=val` above a struct becomes `//binco:stream;validator=…`,
where the bare `stream` flag selects streaming mode and key/value pairs carry
real option values.)

---

## 6. CLI surface

Command: `binco [flags] [selector]`

- `selector` (optional positional, `Args: cobra.MaximumNArgs(1)`): selects the
  packages to generate for, with exactly the same meaning as `go test`'s package
  argument. Defaults to `.` (the current directory) when omitted.
- `--debug` (bool, root persistent flag): verbose `zerolog` debug logging and
  keep the temporary generator source.
- `-o, --output` (string, default `"binco.gen.go"`): the generated file name,
  relative to each package directory.
- `--version`: provided by cobra (`cmd.Version`).

`selector` is handed verbatim to `go list` (§8), which reproduces `go test`
semantics for `.`, `./...`, `./pkg`, import paths, `...` wildcards and `all`.

---

## 7. Pipeline (`run.go`)

`runGenerate(ctx, selector, outName, debug)`:

1. **Expand** the selector with `go list -json <selector>` (cwd = the current
   working directory). Parse the JSON stream into `[]pkgInfo` (§8). On failure,
   wrap and surface `go list`'s stderr verbatim.
2. For each package **in the order `go list` returns**:
   1. `scanPackage(dir)` → `*spec.Package` (§9). If the package has **no**
      directives, log at debug level and skip it (do not write an empty file).
   2. Merge configuration: package-scope directives set the base; CLI flags
      (`--output` only affects the file name) and hoisted type-scope mode flags
      are applied, then validated (§9.6).
   3. `renderProgram(pkg)` → temporary generator source (§10).
   4. `runProgram(ctx, pkg, src, debug)` → generated source bytes (§11).
   5. Write the bytes to `<pkg.Dir>/<outName>` (create if absent, overwrite if
      present). Log the written path at info level.
3. Log a summary: packages scanned, packages generated, files written.

The pipeline returns a non-zero exit code if any package fails (first error is
reported with package context; processing continues across packages only when
`--debug` is set, to aid triage — otherwise stop at the first error).

---

## 8. Selector expansion (`selector.go`)

```go
type pkgInfo struct {
	Dir        string
	ImportPath string
	Name       string
	ModuleDir  string // Module.Dir, from go list
}
```

`expandSelector(ctx, selector string) ([]pkgInfo, error)` runs:

```bash
go list -json <selector>
```

and decodes the concatenated JSON objects (each begins with `{` at column 0;
decode with `json.NewDecoder` in a loop over `}`-terminated objects). Only the
fields `Dir`, `ImportPath`, `Name`, `Module.Dir` are needed.

Notes:

- `go list -json` lists a package even when it has no `//binco:` directives;
  the scanner decides whether to skip.
- `go list` excludes `vendor/` and the module's own test packages from `.`/`./...`
  patterns automatically, matching `go test`.

---

## 9. Scanning and the spec model

### 9.1 `scanPackage(dir)` (scan.go)

1. Read `dir` entries; keep files ending in `.go` that are **not** `_test.go`
   and whose first non-blank line is **not** `// Code generated … DO NOT EDIT.`
   (this excludes a previously generated `binco.gen.go` and any other generated
   file).
2. For each file, `go/parser.ParseFile(token.NewFileSet(), path, src, parser.ParseComments)`.
3. Walk the AST:
   - `f.Doc` → package-scope directive (take the last comment group before
     `package`; use `f.Doc`).
   - Each `*ast.GenDecl` with `Tok == token.TYPE` and `Doc != nil` → read the
     directive from `decl.Doc` (or the last `*ast.CommentGroup` that ends on the
     line immediately above `decl.Pos()`; see §9.4).
   - Each `*ast.TypeSpec` with `Doc != nil` (single-type decls) → same.
   - Each `*ast.StructType.Field` with `Doc != nil` → field directive.
4. Collect into `spec.Package` (§9.2), preserving **declaration order** of types
   and **declaration order** of fields.

### 9.2 `spec.Package` (spec.go)

```go
type Package struct {
	Dir        string
	ImportPath string
	Name       string
	ModuleDir  string
	Gen        GenConfig   // package-scope config (path/package/import/stream/.../any)
	Types      []*Type     // directed types, in source order
}

type GenConfig struct {
	Stream     bool
	Mode       Mode         // Safe / Unsafe / NotUnsafe
	Path       string       // "" means auto-detect from go list ImportPath
	Package    string       // "" means auto-detect
	Imports    []Import     // WithImport / WithImportAlias
	Any        []TypeRef    // struct impls of any
	AnyDefined []TypeRef    // defined-type impls of any
}

type Type struct {
	Name     string        // identifier, e.g. "Person"
	Kind     Kind          // Struct / Defined / Interface
	Ref      TypeRef       // the type reference (incl. generics) to render
	// generator options:
	Serializer string       // WithSerializer name ("" = none)
	DTM        int          // WithDTM id (0 = none)
	Typed      bool         // also AddTyped
	// type options (defined types and struct fields):
	TypeOpts   TypeOptions
	// struct-only:
	Validator  string
	Fields     []*Field     // ALL fields in order (nil = undirected)
	UnderlyingTime *TimeUnit // non-nil => WithUnderlyingTime
	// interface-only:
	Interface  bool
	Register   bool         // RegisterInterface instead of AddInterface
	Impls      []TypeRef    // WithImpl / WithStructImpl
	DefinedImpls []TypeRef  // WithDefinedTypeImpl (register form)
	Marshaller bool
	// versioned-only:
	Versioned  bool
	Versions   []Version    // {Type TypeRef; Migration string; Current bool}
}

type TypeOptions struct {
	NumEncoding  *NumEncoding
	TimeUnit     *TimeUnit
	Validator    string
	LenEnc       *NumEncoding
	LenValidator string
	ElemValidator string
	KeyValidator string
}

type Field struct {
	Name      string
	TypeOpts  TypeOptions
	Ignore    bool
	// directive present? (undirected fields still get stopts.WithField())
}

type Version struct {
	Type      TypeRef
	Migration string // "" => current version
}
```

`Kind` is `Struct`, `Defined`, or `Interface` — derived from the AST
(`*ast.StructType`, `*ast.InterfaceType`, or anything else), not from reflect.

### 9.3 `directive.go` — parser

```go
type param struct {
	Key   string // "" for a bare flag
	Flag  string // flag name when Key == ""
	Value string // raw value when Key != ""
}

func parseDirective(text string) ([]param, error)
```

Rules per §5.1. Unknown keys/flags return a descriptive error naming the key and
the scope. Duplicate single-value keys (e.g. two `validator=`) are an error;
repeatable keys (`import`, `any`, `anydefined`, `impls`, `versions`) accumulate.

### 9.4 Comment-attachment precision

Go only guarantees `Doc` pointers, not line adjacency, so the scanner checks
**proximity**: a directive comment applies to a declaration only if the comment
group's last line is the line immediately above the declaration's first token.
Implement this with `fset.Position(decl.Pos()).Line` vs
`fset.Position(commentGroup.End()).Line` (must differ by exactly 1). This
prevents a stray `//binco:` comment separated by a blank line from attaching.

### 9.5 TypeRef parsing

`parseTypeRef(s string) (TypeRef, error)` per §5.4. Generic argument lists are
parsed with a tiny recursive-descent parser handling `ident`, `.`, `[`, `]`, `,`.
Reject whitespace and unbalanced brackets.

### 9.6 Validation

After scanning, validate:

- At most one of `stream`/`unsafe`/`notunsafe` (package-wide, including hoisted).
- `dtm` is a positive integer.
- `serializer` is a valid Go identifier.
- Validators are Go expressions (non-empty; syntactic check optional but at
  least non-empty and identifier-like where required).
- Interface decls carry `interface` or `versioned`.
- `versions=` has exactly one current entry.
- `impls`/`definedimpls`/`any`/`anydefined` entries parse as TypeRef.
- Mode flags hoisted from a type do not conflict with package scope.

Any failure returns a wrapped error that names the package and declaration.

---

## 10. The temporary generator program (`render.go`)

`renderProgram(pkg *spec.Package) ([]byte, error)` renders a complete
`package main` program and returns `go/format.Source`-formatted bytes.

### 10.1 Template

Use a `text/template` (embedded via `//go:embed` or a Go raw-string constant).
The template data:

```go
type genProgram struct {
	PkgPath      string      // target import path, e.g. "example.com/app/pkg"
	GenOptLines  []string    // full option expressions for NewGenerator
	ForeignImports []genImport // {Alias, Path} for foreign packages referenced
	NeedStopts   bool
	NeedFldopts  bool
	NeedTpopts   bool
	NeedIntropts bool
	NeedVeropts  bool
	Calls        []string    // pre-rendered, one block per directed type
}
```

Full template text (keep verbatim):

```go
// Code generated by binco (temporary generator). DO NOT EDIT.
//
// This is the generator program the binco CLI compiles and runs to produce
// binco.gen.go. It is removed afterwards unless --debug is set.

package main

import (
	"log"
	"os"
	"reflect"

	"github.com/malivvan/binco/codegen"
	genopts "github.com/malivvan/binco/codegen/config/gen"
{{- if .NeedIntropts}}
	intropts "github.com/malivvan/binco/codegen/config/interface"
{{- end}}
{{- if .NeedStopts}}
	stopts "github.com/malivvan/binco/codegen/config/struct"
{{- end}}
{{- if .NeedTpopts}}
	tpopts "github.com/malivvan/binco/codegen/config/type"
{{- end}}
{{- if .NeedVeropts}}
	veropts "github.com/malivvan/binco/codegen/config/versioned"
{{- end}}
{{- if .NeedFldopts}}
	fldopts "github.com/malivvan/binco/codegen/config/field"
{{- end}}

	pkg {{printf "%q" .PkgPath}}
{{- range .ForeignImports}}
	{{.Alias}} {{printf "%q" .Path}}
{{- end}}
)

func main() {
	opts := []genopts.SetOption{
		genopts.WithPath({{printf "%q" .PkgPath}}),
{{- range .GenOptLines}}
		{{.}},
{{- end}}
	}
	g, err := codegen.NewGenerator(opts...)
	if err != nil {
		log.Fatal(err)
	}

{{- range .Calls}}
{{.}}
{{- end}}

	bs, err := g.Generate()
	if err != nil {
		if writeErr := os.WriteFile("binco.failed.gen.go", bs, 0o644); writeErr != nil {
			log.Fatal(writeErr)
		}
		log.Fatal(err)
	}
	if _, err := os.Stdout.Write(bs); err != nil {
		log.Fatal(err)
	}
}
```

Notes:

- `NeedStopts` is true iff any struct type exists (its call always uses
  `stopts.…`). `NeedFldopts` iff any field carries a directive. `NeedTpopts` iff
  any defined type has options or any field/underlying-time uses a `tpopts.…`.
  `NeedIntropts` iff any `interface`/`any` directive exists. `NeedVeropts` iff
  any `versioned` directive exists.
- `go/format.Source` is applied after rendering, so indentation is normalized.

### 10.2 Generator option lines (`GenOptLines`)

Built in this order:

1. `genopts.WithPath("<ImportPath>")` is the first entry of the `opts` slice
   (rendered literally in the template, not in `GenOptLines`).
2. If `Gen.Package != ""`: `genopts.WithPackage("<name>")`.
3. Mode: `genopts.WithStream()`, `genopts.WithUnsafe()` or
   `genopts.WithNotUnsafe()` (at most one).
4. Each `Gen.Imports`: `genopts.WithImport("<path>")` or
   `genopts.WithImportAlias("<path>", "<alias>")`.
5. Each type's `Serializer`: `genopts.WithSerializer(reflect.TypeFor[<type>](), "<name>")`.
6. Each type's `DTM` (id > 0): `genopts.WithDTM(reflect.TypeFor[<type>](), <id>)`.

### 10.3 Call rendering (the `Calls` slice)

**Ordering.** The `any` registration (if present) is rendered **first**, because
`AddStruct`/`AddDefinedType` reject types holding `any` until it exists
(AGENTS.md §13). All other directed types follow in source order.

**Struct type** (`Kind == Struct`):

```go
if err = g.AddStruct(reflect.TypeFor[pkg.Person](),
	stopts.WithValidator("validatePerson"),
	stopts.WithField(),
	stopts.WithField(fldopts.WithType(tpopts.WithTimeUnit(tpopts.TimeUnitSecUTC))),
	stopts.WithUnderlyingTime(stopts.WithUnderlyingTimeUnit(tpopts.TimeUnitMilli)),
); err != nil {
	log.Fatal(err)
}
```

- Emit `stopts.WithValidator("…")` only when `Type.Validator != ""`.
- Emit exactly `len(Fields)` `stopts.WithField(…)` entries in order: `()`
  for an undirected field; `(fldopts.WithIgnore())` for `ignore`;
  `(fldopts.WithType(tpopts.WithX(…)))` otherwise (one `WithType` call holding
  all the field's type options).
- Emit `stopts.WithUnderlyingTime(…)` only when `UnderlyingTime != nil`.

**Defined type** (`Kind == Defined`):

```go
if err = g.AddDefinedType(reflect.TypeFor[pkg.Count](),
	tpopts.WithNumEncoding(tpopts.NumEncodingVarint),
	tpopts.WithValidator("validateCount"),
); err != nil {
	log.Fatal(err)
}
```

**Interface — `AddInterface` form** (`Interface && !Register`):

```go
if err = g.AddInterface(reflect.TypeFor[pkg.Shape](),
	intropts.WithImpl(reflect.TypeFor[pkg.Circle]()),
	intropts.WithImpl(reflect.TypeFor[pkg.Square]()),
	intropts.WithMarshaller(),
); err != nil {
	log.Fatal(err)
}
```

**Interface — `RegisterInterface` form** (`Interface && Register`):

```go
if err = g.RegisterInterface(reflect.TypeFor[pkg.Shape](),
	intropts.WithStructImpl(reflect.TypeFor[pkg.Circle]()),
	intropts.WithStructImpl(reflect.TypeFor[pkg.Square]()),
	intropts.WithDefinedTypeImpl(reflect.TypeFor[pkg.Count]()),
	intropts.WithRegisterMarshaller(),
); err != nil {
	log.Fatal(err)
}
```

**Versioned** (`Versioned && len(Versions) > 0`):

```go
if err = g.RegisterVersioned(reflect.TypeFor[pkg.Person](),
	veropts.WithVersion(reflect.TypeFor[pkg.PersonV1](), "toV2"),
	veropts.WithCurrentVersion(reflect.TypeFor[pkg.PersonV2]()),
); err != nil {
	log.Fatal(err)
}
```

**`typed` flag**: after the base call, append a second block:

```go
if err = g.AddTyped(reflect.TypeFor[pkg.Circle]()); err != nil {
	log.Fatal(err)
}
```

**`any` registration** (rendered first, as one block):

```go
if err = g.RegisterInterface(reflect.TypeFor[any](),
	intropts.WithStructImpl(reflect.TypeFor[pkg.Login]()),
	intropts.WithDefinedTypeImpl(reflect.TypeFor[pkg.Count]()),
); err != nil {
	log.Fatal(err)
}
```

### 10.4 Type-reference rendering and foreign imports

`renderTypeRef(ref TypeRef) string` emits a Go type expression using `pkg` for
the target package and a generated alias (`implpkg1`, `implpkg2`, …) for each
distinct foreign import path. Local `Person` → `pkg.Person`; generic
`Foo[Int]` → `pkg.Foo[pkg.Int]`; foreign `example.com/app/impl.Envelope` →
`implpkg1.Envelope`. Each call is wrapped as `reflect.TypeFor[<expr>]()`.

Foreign imports are collected deterministically (sorted by path, alias
`implpkg1…N`). Add `genImport{Alias, Path}` entries to `ForeignImports`.

---

## 11. Compiling and running the temporary program (`program.go`)

```go
func runProgram(ctx context.Context, pkg *spec.Package, src []byte, debug bool) ([]byte, error)
```

1. Create a temp dir: `os.MkdirTemp("", "binco-gen-*")` and write `main.go`
   (the rendered source) into it. Do **not** create a `go.mod` there.
2. Log at debug level the temp dir and the full source.
3. Run, with `cmd.Dir` set to `pkg.Dir` (this is inside the target module, so
   `go run` finds the module's `go.mod`):

   ```bash
   go run <tempdir>/main.go
   ```

   Capture stdout (the generated source) and stderr (compilation/runtime
   errors). Pass the parent `ctx`. If `debug`, also pass `-x`-style tracing via
   logging the exact command line (not via `go run -x`, to keep output clean —
   log the command string instead).
4. On non-zero exit: return an error that includes the combined stderr, plus the
   temp dir path so the user can inspect it.
5. On success: return the stdout bytes.
6. Cleanup: unless `debug`, remove the temp dir with `os.RemoveAll`. With
   `debug`, leave it and log "kept generator at <dir>".

Why this works: `go run /abs/path/main.go` resolves the module from the **current
working directory** (`pkg.Dir`), so the temp program can import both the target
package and `github.com/malivvan/binco/codegen` through the user's `go.mod`.

### 11.1 `--debug` behaviour (exact)

- `zerolog.SetGlobalLevel(zerolog.DebugLevel)` (else `InfoLevel`).
- The rendered generator source is logged at debug level.
- The temp directory is not removed; its path is logged at info level.

---

## 12. Logging (`log.go`)

```go
func setupLogging(debug bool) {
	zerolog.TimeFieldFormat = time.RFC3339
	var w io.Writer = os.Stderr
	if isTerminal(os.Stderr) {
		w = zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339}
	}
	log.Logger = zerolog.New(w).With().Timestamp().Logger()
	zerolog.SetGlobalLevel(zerolog.InfoLevel)
	if debug {
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	}
}

func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}
```

- Interactive consoles get a human-readable `zerolog.ConsoleWriter`; pipes/CI
  get structured JSON on stderr. Detection uses the `os.ModeCharDevice` bit
  (stdlib only — no `golang.org/x/term`).
- All logs go to **stderr**; the generated source goes to **stdout** (from the
  temp program) and is captured by the tool, never mixed with logs.

---

## 13. `root.go` / `main.go`

```go
// root.go
var rootCmd = &cobra.Command{
	Use:     "binco [flags] [selector]",
	Short:   "Generate binco serializers from //binco: comments",
	Args:    cobra.MaximumNArgs(1),
	Version: version, // set via -ldflags at release time, default "devel"
	CompletionOptions: cobra.CompletionOptions{DisableDefaultCmd: true},
	RunE: func(cmd *cobra.Command, args []string) error {
		selector := "."
		if len(args) == 1 {
			selector = args[0]
		}
		return runGenerate(cmd.Context(), selector, outName, debug)
	},
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&debug, "debug", false,
		"verbose logging; keep the temporary generator program")
	rootCmd.Flags().StringVarP(&outName, "output", "o", "binco.gen.go",
		"generated file name, relative to each package directory")
}
```

```go
// main.go
func main() {
	setupLogging(debug)
	if err := rootCmd.Execute(); err != nil {
		log.Error().Err(err).Msg("binco failed")
		os.Exit(1)
	}
}
```

---

## 14. Tests

All tests live in `./cmd` (`package main`). `-short` skips the ones that shell
out to the real `go` tool (mirrors the library's convention).

| file | covers |
|------|--------|
| `directive_test.go` | tokenizer/parser: flags, key=value, lists, aliases (`import=p:a`), multiple params, trailing `;`, error cases (unknown key, duplicate single-value key, bad enum, bad TypeRef). |
| `render_test.go` | `renderProgram` output: assert exact emitted fragments for struct (with positional fields, underlying time), defined type, interface both forms, versioned, `any`, `typed`, `dtm`, `serializer`, imports tracking, and that `format.Source` succeeds. |
| `scan_test.go` | `scanPackage` over temp dirs: directive attachment (adjacent vs blank-line separated), package/type/field scope, generated-file and `_test.go` skipping, declaration order. |
| `selector_test.go` | `expandSelector` against a temp module (one package, `./...`, import path, empty result). |
| `e2e_test.go` | Full cycle: create a temp module with a `Person` type + directives, run the pipeline, assert `binco.gen.go` exists, contains `PersonBinco`, and that `go build ./...` in the temp module compiles; assert the temp dir is removed normally and kept under `--debug`. Uses `testing.Short()` to skip. |

The e2e test is the load-bearing guarantee that the emitted generator program is
the *usual* one and produces compiling output — the same role as the library's
`TestGeneratedCodeCompilesAndRuns`.

---

## 15. CI workflow changes (`ci.yml`)

### 15.1 New job `test-cli`

Runs in parallel with the existing jobs; builds, vets and tests the CLI module.

```yaml
  test-cli:
    name: Test CLI (cmd)
    runs-on: ubuntu-latest
    steps:
      - name: Check out the repository
        uses: actions/checkout@v7

      - name: Set up Go
        uses: actions/setup-go@v7
        with:
          go-version-file: cmd/go.mod
          cache: true
          cache-dependency-path: cmd/go.mod

      - name: Build
        working-directory: cmd
        run: go build ./...

      - name: Vet
        working-directory: cmd
        run: go vet ./...

      - name: Test
        working-directory: cmd
        run: go test ./...
```

### 15.2 Extend the existing `release` job

Add `test-cli` to its `needs` so publishing depends on the CLI tests too:

```yaml
    needs: [test, test-386, portability, lint, docs, test-cli]
```

### 15.3 New job `release-cli`

Builds the CLI for every supported target on tag push and attaches the archives
to the GitHub release. It runs **after** `release` (which creates the release
and already gates on the test jobs), and depends on the tests explicitly as
requested.

```yaml
  release-cli:
    name: Publish binco CLI
    if: startsWith(github.ref, 'refs/tags/v')
    needs: [test, test-386, portability, lint, docs, test-cli, release]
    runs-on: ubuntu-latest
    permissions:
      contents: write
    steps:
      - name: Check out the repository
        uses: actions/checkout@v7
        with:
          fetch-depth: 0

      - name: Set up Go
        uses: actions/setup-go@v7
        with:
          go-version-file: cmd/go.mod
          cache: true
          cache-dependency-path: cmd/go.mod

      - name: Build every supported target
        shell: bash
        run: |
          set -euo pipefail
          mkdir -p dist
          while read -r goos goarch; do
            [ -z "$goos" ] && continue
            ext=""
            [ "$goos" = "windows" ] && ext=".exe"
            name="binco_${goos}_${goarch}${ext}"
            (cd cmd && GOOS="$goos" GOARCH="$goarch" CGO_ENABLED=0 \
              go build -trimpath -ldflags='-s -w' -o "../dist/${name}" .)
            if [ "$goos" = "windows" ]; then
              (cd dist && zip -q "${name%.exe}.zip" "$name" && rm -f "$name")
            else
              (cd dist && tar czf "${name}.tar.gz" "$name" && rm -f "$name")
            fi
          done <<'TARGETS'
          linux amd64
          linux arm64
          linux 386
          linux arm
          linux loong64
          linux riscv64
          linux s390x
          darwin amd64
          darwin arm64
          windows amd64
          windows arm64
          windows 386
          freebsd amd64
          openbsd amd64
          TARGETS

      - name: Upload binaries to the release
        env:
          GH_TOKEN: ${{ github.token }}
        run: gh release upload "$GITHUB_REF_NAME" dist/* --clobber
```

Notes:

- `CGO_ENABLED=0` gives static, portable binaries for every target.
- `windows` builds are zipped, others tar-gzipped; archives are named
  `binco_<goos>_<goarch>.tar.gz` / `.zip`.
- The target list matches the representative cross-section the project already
  cares about (`scripts/portable.sh`), so the CLI is released for all supported
  compilation targets.
- `release-cli` `needs: [..., release]` guarantees the release exists before
  `gh release upload` runs.

### 15.4 Formatting coverage

The existing `gofmt -l .` step walks the whole tree and therefore also checks
`./cmd` files — no change needed there.

---

## 16. Makefile and `.gitignore`

`Makefile` — add to `.PHONY` and add these targets:

```make
.PHONY: … cli-build cli-test cli-vet

cli-build:
	cd cmd && $(GO) build -o ../binco .

cli-test:
	cd cmd && $(GO) test ./...

cli-vet:
	cd cmd && $(GO) vet ./...
```

`.gitignore` — append:

```
# The CLI binary built locally (make cli-build) and the release archives.
binco
dist/
```

---

## 17. Documentation updates

Part of the change (per AGENTS.md §1.5, §12):

1. **README.md** — new subsection under §7 (e.g. "7.11 The binco CLI"): the DSL
   grammar and the key tables from §5, the flags (`--debug`, `--output`), the
   selector, and one complete copyable example (types + comments + invocation +
   generated output).
2. **AGENTS.md** — §2 Commands (add `make cli-build/cli-test/cli-vet`), §3
   Repository map (add the `cmd/` tree and note it is a nested module), §13
   Traps (nested module excluded from root `./...`; `cmd/go.mod`'s `replace`
   directive; positional field options in comments; `go install` uses the
   released library version because `replace` is ignored for dependencies).
3. **CHANGELOG.md** — `Unreleased` entry: "Add the `binco` CLI (`./cmd`) that
   generates serializers from `//binco:` comments".
4. **`scripts/doccheck.py`** — if the README/AGENTS additions introduce new
   `package.Symbol` references or section numbers, ensure they stay valid; run
   `make doc-check` and fix any violations.

---

## 18. Definition of done / verification

All of these must pass from the repo root **and** from `cmd/`:

```bash
# library (unchanged, must stay green):
gofmt -l . && go vet ./... && go test ./... && go test -race ./... && GOARCH=386 go test ./...

# CLI module:
cd cmd && gofmt -l . && go vet ./... && go test ./... && cd ..

# CLI end-to-end smoke (creates a throwaway package and generates into it):
go run ./cmd --debug ./...        # or a focused selector

# docs:
make doc-check

# release cross-build (local sanity):
cd cmd && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o /tmp/binco.exe . && cd ..
```

---

## 19. Ordered implementation checklist

For the executing agent, in order:

1. Create `cmd/go.mod` (§4) and run `cd cmd && go mod tidy` to produce
   `cmd/go.sum`; verify `go build ./...` succeeds.
2. Implement `directive.go` (parser) + `directive_test.go`.
3. Implement `spec.go` (model, enums) and `TypeRef` parsing.
4. Implement `scan.go` (AST walk + proximity check) + `scan_test.go`.
5. Implement `render.go` (template + call rendering + foreign imports) +
   `render_test.go`.
6. Implement `program.go` (temp dir, `go run`, capture, cleanup, debug-keep).
7. Implement `selector.go` + `selector_test.go`.
8. Implement `run.go` (pipeline) + `log.go` (zerolog/console detection).
9. Implement `root.go` + `main.go` (cobra wiring).
10. Implement `e2e_test.go`; run `go test ./...` and `go test -short ./...`.
11. Run `gofmt -l .`, `go vet ./...` in `cmd/`; fix everything.
12. Update `ci.yml` (§15) — add `test-cli`, extend `release` `needs`, add
    `release-cli`.
13. Update `Makefile` and `.gitignore` (§16).
14. Update `README.md`, `AGENTS.md`, `CHANGELOG.md` (§17); run `make doc-check`.
15. From the repo root run the full matrix in §18 and confirm the library tests
    are untouched (no changes under `./` outside the files listed in §3).

---

## 20. Risks and traps

- **Nested module boundary.** Never run `go build ./...`/`go test ./...` from the
  repo root expecting them to include `cmd/` — they don't (by design). CI gets a
  dedicated `test-cli` job.
- **`replace` vs `go install`.** `replace` works in-repo and in CI; end users
  get the released library version. Keep `cmd/go.mod`'s `require` in sync with
  each tag (§2/D3).
- **Positional fields.** Missing a `stopts.WithField()` shifts every following
  option; the renderer must emit one per field, in order, including ignored ones.
- **`any` ordering.** Render `RegisterInterface(any, …)` before any type that
  holds `any`, or generation fails with `codegen.ErrNoAnySerializer`.
- **Comment adjacency.** A `//binco:` comment separated from its declaration by
  a blank line must not attach; enforce the one-line proximity check (§9.4).
- **Import paths use `/`.** Split/join import paths with `path`, never
  `path/filepath` (AGENTS.md §13) — the CLI cross-compiles to Windows.
- **No generated artifacts committed.** `binco.gen.go` outputs live in the
  *user's* package, not this repo; `binco` (binary) and `dist/` are gitignored.
