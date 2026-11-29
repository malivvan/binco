# AGENTS.md

Working notes for anyone - human or coding agent - changing `binco`.

`README.md` is the user manual: how to encode data, what the bytes mean, and how
to use each package. This file is the other half: how the repository is built,
what it promises, where a change belongs, and how to verify it.

The project is preparing its **1.0.0** release: 1.0.0 is the first stable
release, and the wire format described in README §13 is frozen from it. Until the
tag is pushed no API is frozen, so renames and simpler designs are welcome when
they make the library easier to use - but a change is only done when its
documentation, tests and generated files are updated with it.

## Start here

| If you want to… | Read |
|-----------------|------|
| understand the layout | §3 Repository map |
| understand how a codec works | §4 Architecture |
| add or change a codec | §8 Adding to the library |
| touch the generator or templates | §7 The code generator |
| change the bytes on the wire | §6 Wire format and compatibility |
| run the checks before finishing | §2 Commands, §9 Testing |
| prepare a release | §12 CI and release |

## 1. Ground rules

1. **No third-party dependencies in the library.** `go.mod` requires nothing;
   there is no `go.sum` and no `vendor/` directory. The CLI is a nested module
   (`cmd/go.mod`) and has no third-party dependencies either. The few
   helpers the generator used to take from `golang.org/x/{mod,tools}` live in
   `internal/`. `GOPROXY=off go build ./...` and `go test ./...` must pass.
2. **Matching buffer and stream codecs, one format.** When a codec family has
   both implementations, they must emit and accept the same bytes; a change to
   one requires checking the other. Zero-copy buffer codecs may have no stream
   twin when a stream cannot preserve their semantics.
3. **Every target Go supports must build.** The wire format is little-endian on
   every host and no codec may depend on the host's byte order or word size.
   `make portable` compiles every target in `go tool dist list` and compiles the
   test files on a representative cross-section; a change that only builds on
   amd64 is not done. Android and iOS link main packages through cgo only, so
   there the script builds the library packages and says so.
4. **Stream decoding is bounded by the bytes that arrive.** A length read from a
   stream never becomes an upfront allocation, a codec never reads past the value
   it decodes, and a reader that stops making progress fails with
   `io.ErrNoProgress` instead of blocking. `stream/safety_test.go` enforces this
   for every codec family.
5. **Every exported package-level identifier has a doc comment**, and every
   exported behaviour has a section in the README or this file. Codec method sets
   (`Marshal`, `Unmarshal`, `Size`, `Skip`) are covered by their type's comment
   instead of four separate ones. Documentation is part of the change, not a
   follow-up.
6. **Errors for malformed data.** A short output buffer makes `Marshal` panic
   with `binco.ErrBufferTooSmall`; documented constructors may panic on invalid
   programming-time configuration. Malformed input must return an error.
7. **Tests must be deterministic.** No sleeps, no wall-clock assumptions, no
   network, no ordering that depends on Go's map iteration. The generated-code
   test runs the real `go` tool in a temporary module and is skipped by
   `go test -short`.
8. **No generated files are committed.** The generator is exercised by
   `TestGeneratedCodeCompilesAndRuns`, which writes its output into a temporary
   module and compiles it; the README's code-generation guides are the
   reference. Never add generated code to the repository by hand.

## 2. Commands

```bash
make build test vet race fmt lint cover doc-check examples portable-quick
GOARCH=386 go test ./...
make portable                 # full cross-target build; run before a release
make cli-build cli-test cli-vet cli-race cli-lint cli-portable
make deps-check offline       # dependency-free builds and tests
make bench

go test -short ./...           # skips the generated-code compilation test
go test -tags=fuzz -run='^$' ./...  # compile fuzz targets
go test -tags=fuzz -run='^$' -fuzz=FuzzString -fuzztime=30s ./values
```

`make fmt` lists files that need formatting; it does not rewrite them.
`make cover` writes the ignored `coverage.out`. Root `go test ./...` and other
root-module commands do not include the nested `cmd/` module; use the `cli-*`
targets for it. `make lint` runs `golangci-lint` with the `fuzz` build tag.

## 3. Repository map

```
.
├── binco.go, codec.go, errors.go, length.go, numbers.go
├── budget.go, schema.go, pointer.go
├── varint/, scalar/, values/, direct/, pointer/, typeid/
├── config/{array,bytes,map,slice,string}/
├── stream/              streaming counterparts and stream helpers
├── emitter/             generator API, specs, templates and scanner
├── internal/            shared implementation and test fixtures
├── cmd/                 CLI in a nested Go module
├── main.go              build-ignored docs/example tooling
├── Makefile              build, test and release entry points
└── .github/workflows/    CI
```

`cmd/` is a dependency-free nested module and uses
`replace github.com/malivvan/binco => ..` for in-repository builds. Root `./...`
commands do not include it. Build or install the CLI from a checkout with
`make cli-build` or `cd cmd && go install .`; the replace directive prevents
`go install pkg@version`.

### The two trees

| Buffer | Stream | Wire bytes |
|--------|--------|------------|
| `binco` | `binco/stream` | identical |
| `binco/varint` | `binco/stream/varint` | identical |
| `binco/scalar` | `binco/stream/scalar` | identical |
| `binco/values` | `binco/stream/values` | identical |
| `binco/direct` | `binco/stream/direct` | identical |
| `binco/pointer` | `binco/stream/pointer` | identical |
| `binco/typeid` | `binco/stream/typeid` | identical |
| `binco/config/*` | `binco/stream/config/*` | n/a (options) |

The stream tree is a separate implementation, not a wrapper: a buffer codec knows
the whole input, a stream codec must cope with what has arrived. That costs
duplication, which `stream/golden_test.go` guards: it encodes with one side and
decodes with the other, both ways, and compares the bytes. When you change a
codec family, add its value to that table.

Streaming-only rules (the buffer side has no counterpart):

* A stream that ends before the first byte of a value returns `io.EOF`; a value
  that starts and does not finish returns `io.ErrUnexpectedEOF`.
* `stream.Decode` never buffers ahead, because it cannot know whether the caller
  still needs the bytes of the next message. `stream.NewDecoder` owns one
  `bufio.Reader` and is the fast path for a stream the codec consumes.
* Lengths are never turned into an upfront allocation; blobs grow with the bytes
  that arrive (`internal`).

## 4. Architecture

### 4.1 The contract

```go
type Serializer[T any] interface {
    Marshal(t T, bs []byte) (n int)                  // panics with ErrBufferTooSmall
    Unmarshal(bs []byte) (t T, n int, err error)     // returns ErrTruncated on short input
    Size(t T) (size int)                             // exactly what Marshal writes
    Skip(bs []byte) (n int, err error)               // exactly what Unmarshal consumes
}
```

Streaming codecs mirror it with `(n int, err error)` on `Marshal` and
`Reader`/`Writer` instead of `[]byte`.

Four invariants hold for every codec, including generated ones:

1. `Size(v) == len(Marshal(v, buf))` for a large enough `buf`.
2. `Unmarshal` consumes exactly `Size` bytes of the value it returns.
3. `Skip` advances exactly as far as `Unmarshal` would, and applies the same range
   checks (a value `Unmarshal` rejects is not silently skipped).
4. Decoding never reads past the value and never panics on malformed input.

`binco.Encode`/`Decode` are the convenience wrappers; `DecodeExact` adds
`ErrTrailingBytes` for one-value-per-message protocols; `AppendEncode` and
`AppendMarshal*` grow a caller-owned buffer and verify the codec's size contract
(`ErrWrongSize`).

### 4.2 Layering

```
emitter ──► templates ──► internal
   │
   ├─► spec ◄── spec/builder ◄── scanner, classifier, typename
   └─► spec/converter
user code ──► pointer, typeid ──► values, direct ──► varint, scalar ──► binco
                                    │
                              config/* options
```

* `binco` knows nothing about the codec packages. It defines the contract, the
  error values and the safety helpers.
* `varint`/`scalar`/`values`/`direct` depend only on `binco`, `config/*` and
  each other where a container needs an element codec.
* `pointer` and `typeid` combine codecs; they do not add wire types of their own.
* `stream/*` mirrors the same layering for streams.
* `emitter` consumes the library and never the reverse.

### 4.3 Codec families

| Package | Role | Notes |
|---------|------|-------|
| `varint` | LEB128, ZigZag, positive lengths | canonical encodings only; `PositiveInt*` range-check |
| `scalar` | fixed width, little-endian | implements `binco.FixedWidth` for the bulk slice path |
| `values` | length-prefixed containers and pointers | per-element interface dispatch |
| `direct` | aliasing strings/blobs, arrays | scalars converted with `encoding/binary`; arrays validated at construction |
| `pointer` | pointer identity, cycles | typed ids, per-value depth limit, `Wrap` clears the maps |
| `typeid` | Type dispatch | positive ids only; typed serializer embeds the id |

A codec family must agree byte for byte with its siblings:
`varint`/`scalar`/`direct` on numbers, `values`/`direct` on strings and
blobs, buffer and stream everywhere.

An `any` (empty interface) field has no runtime codec: the generator emits a Type
dispatcher over the implementations registered with
`RegisterInterface(reflect.TypeFor[any](), ...)`, reusing the named-interface
templates, with the reserved identifier `0` for nil. That is why `AddStruct`
needs the union before it can render a type that holds `any`.

### 4.4 Options

`config/{array,bytes,map,slice,string}` hold the option structs. The plain
`New*` constructors honour every validator, so there is no second constructor
family: validators are options. Constructors return `binco.Serializer[T]` (a
stream constructor returns `stream.Serializer[T]`), which is all a caller needs.

The generated code names the option packages through the aliases `arropts`,
`bslopts`, `mapopts`, `slopts` and `stropts`, and the streaming libraries as
`wvalues`, `wscalar`, ... in hand-written code; keep those spellings.

### 4.5 Limits and safety

| Mechanism | Where | Behaviour |
|-----------|-------|-----------|
| `binco.CheckLength` / `CheckLengthElem` | every length-prefixed codec | compares against the remaining bytes without adding, so a hostile length is `ErrTruncated`, not a panic |
| `binco.AllocHint` | slice/map/blob decoding | caps the initial allocation by the input, so five bytes cannot ask for gigabytes |
| `binco.MaxZeroSizeElements` | containers of zero-byte elements | `ErrTooLargeLength` above the cap |
| `binco.Depth` / `MaxDepth` | `pointer` | nesting per decoded value |
| `binco.Budget` / `DecodeBudget` | nested library containers and generated structs | opt-in total byte/element budget, `ErrBudgetExceeded` |
| `binco.MaxPointerDepth` | plain pointer codec | one atomic counter per serializer |
| canonical varints | `varint` | `ErrNonCanonical` for a non-shortest encoding |
| typed pointer ids | `binco.PointerMap` / `ReversePointerMap` | keyed by `(address, reflect.Type)`, mismatch is `ErrWrongType` |

Call `binco.CheckWrite` before writing, or panic with `binco.ErrBufferTooSmall`
directly where a length is already known; never index the slice and let the
runtime panic.

### 4.6 `internal/`

Nothing under `internal/` is public API, and nothing outside this module may
import it.

| Package | Responsibility | Shared by |
|---------|----------------|-----------|
| `internal` | little-endian byte and stream coding, the bulk-copy decision, bounded stream reads, generated-import pruning and module-path validation | the codecs and `emitter` |
| `internal/test` | fixture types used by the generator and codec tests | `emitter` tests |

## 5. Errors and panics

| Error | Meaning |
|-------|---------|
| `binco.ErrTruncated` | the input ends inside a value |
| `binco.ErrBufferTooSmall` | `Marshal` would write past the buffer (panic) |
| `binco.ErrWrongSize` | a codec wrote a different number of bytes than `Size` reported |
| `binco.ErrOverflow` | a varint exceeds its type, or a value does not fit the host |
| `binco.ErrNonCanonical` | a non-shortest varint |
| `binco.ErrNegativeLength`, `ErrTooLargeLength`, `ErrWrongLength` | length rules |
| `binco.ErrWrongFormat` | an invalid flag byte or shape |
| `binco.ErrTooDeep` | nesting beyond `MaxDepth`/`MaxPointerDepth` |
| `binco.ErrWrongType` | a pointer id defined by another type |
| `binco.ErrSchemaMismatch` | `NewSchemaSerializer` saw a different fingerprint |
| `binco.ErrBudgetExceeded` | a decode exceeded its byte/element budget |
| `binco.ErrTrailingBytes` | `DecodeExact` found data after the value |
| `binco.ErrWrongArrayType` | `NewArraySerializer` got mismatched type parameters (panic) |
| `binco.ErrDuplicateType` | the generator assigned one id twice |
| `emitter.ErrCodeGenFailed`, `emitter.ErrNameCollision` | generator failures; `Generate` wraps the cause, including a name collision, with `%w` |
| `emitter.ErrNoAnySerializer` | a struct or defined type holds `any` before `RegisterInterface(reflect.TypeFor[any](), ...)` registered its implementations |

`binco.ErrSchemaMismatch` is raised by `NewSchemaSerializer` when the 64-byte
fingerprint prefix does not match. `ErrNilInterface`, `ErrUnsupportedArch` and
`ErrUnsupportedIntSize` are reserved: no code path raises them, but the names are
stable and documented for callers that switch on them.

Rules:

* Wrap with `%w` (or use `errors.Is`-compatible sentinels); never compare error
  strings.
* A decoder returns the exact error it got from a nested codec; do not replace it.
* Streaming codecs pass I/O errors through unchanged, except the
  `io.EOF`/`io.ErrUnexpectedEOF` mapping described in §3.

## 6. Wire format and compatibility

The format is specified in README §13 (The wire format). Repository-side rules:

* **The bytes are the contract.** `golden_test.go` (root) and
  `stream/golden_test.go` pin the primitive encodings and the cross-tree parity.
  Changing them is a deliberate format change: update the vectors and README,
  and describe it in the GitHub release notes.
* **`int`/`uint` are 64-bit on every host.** A 32-bit build reports
  `ErrOverflow` for values it cannot hold; tests must not assume the host width.
* **The wire bytes are little-endian on every host.** Every multi-byte value goes
  through `encoding/binary`'s explicit `LittleEndian` (or shifts); no codec
  reinterprets host memory. The only raw-memory path is the fixed-width slice
  copy, gated by `internal.Of` on `binco.HostLittleEndian`, which
  comes from `binary.NativeEndian` - never from a pointer probe.
  `endianness_test.go` pins the golden bytes on any host;
  `TestBigEndianHost` in `endianness_test.go` skips on little-endian hosts and
  asserts that the fast path is disabled on ppc64, s390x, mips and mips64.
* **Times decode to UTC.** Nothing in the codebase may return `time.Local`.
* **Lengths default to `varint.PositiveInt`.** Changing a length codec changes the
  format.
* **Maps are unordered** unless `NewSortedMapSerializer` is used; do not make a
  test depend on map order.
* **Pointer ids start at zero per value** and are reset by `pointer.Wrap`.
* **Type ids must be pinned** (`genopts.WithType`) for anything that outlives a
  build; `Generator.TypeRegistry` returns the mapping for a golden file.
* **Every generated struct carries a `SchemaFingerprint`** constant (SHA-256 of
  field names and types in declaration order). Changing field order changes it;
  that is the early warning the README promises.
* **An interface payload writes the concrete type's Type followed by its payload**,
  and nil is the reserved identifier `0`. The identifier is read through
  `typeid.OptionalTypeSerializer`, which accepts zero; `typeid.TypeSerializer` keeps
  rejecting it. `any` adds no bytes of its own, and no new wire type.

## 7. The code generator

### Pipeline

```
Add*/Register*  ──► spec/builder ──► spec.* ──► text/template ──► internal ──► Generate
      │                  ▲
      │                  └── scanner + typename + classifier + spec/converter
      └── records queued work, foreign types, anonymous serializers, Type groups
```

| File / package | Responsibility |
|----------------|----------------|
| `generator.go` | public API, queue, Type resolution, rendering, `Generate` |
| `names.go` | naming (`FooBinco`, `FooTypedBinco`, `FooType`, schema constant), type→codec mapping (`Of`), name-collision detection |
| `templates.go` | template helper functions: signatures, last-argument spelling, patterns |
| `modes.go` | Go type → codec package per generator mode |
| `templates/*.tmpl` | the emitted source |
| `spec` | the data the templates render |
| `spec/builder` | reflect type → `spec`, validation of the registration |
| `spec/converter` | complete name ⇄ full name ⇄ relative name; records referenced packages for imports |
| `scanner` | decomposes type-name strings; does not use reflect |
| `typename` | name types and their parsing |
| `classifier` | type predicates (defined, struct, interface, primitive, ...) |
| `emitter/config/*` | the public option types |

### Import handling

The import block is built from two sources: the fixed superset in
`templates/imports.tmpl` (the codec packages, `fmt`, `reflect`) and the packages
the converter resolved while building types (`TypeNameConverter.Imports`).
`internal.Process` then removes unused entries, deduplicates by path (keeping
an explicit alias) and formats the file.

Consequence: a package that appears **only inside a validator or migration
expression** has no type to derive it from and must be named with
`genopts.WithImport`/`WithImportAlias`. The generator does not guess import paths.

### Adding a generator feature

1. Add the option in `emitter/config/...` (with a doc comment and a test).
2. Carry it through `spec` and `spec/builder`; validate expressions with
   `builder.ValidateExpr`/`ValidateIdent` where user text is pasted into source.
3. Teach the relevant template(s), both `Stream` and non-`Stream` branches.
4. Add a generator test that asserts the emitted fragment and, where the change
   is substantial, that the output compiles (`TestGeneratedCodeCompilesAndRuns`).

### Adding a type kind

`scanner.Kind` → `spec/builder` (parse and validate) → `spec` (fields) →
`SerializerFns.Of` (codec choice) → templates (marshal/unmarshal/size/skip) →
tests for every mode (safe, unsafe, stream) and for the foreign/local cases.

`scanner.KindAny` is the exception that proves the rule: it has no anonymous
serializer and no runtime codec. `SerializerFns.Of` returns the generated union
(`anyBinco`) for it, and `AddStruct`/`AddDefinedType` require that union to exist
first (`emitter.ErrNoAnySerializer`).

## 8. Adding to the library

### A new codec

1. Buffer flavour: implement `binco.Serializer[T]`, use `binco.CheckLength` for
   anything length-prefixed and `binco.CheckWrite` before writing.
2. Stream flavour in the matching `stream/…` package, with the same bytes and
   the EOF mapping.
3. `Size` must be exact; if the codec writes a fixed-width raw little-endian
   value, implement `FixedWidth()` so slices take the bulk path.
4. Tests: round trip, boundaries, truncation (`ErrTruncated`), short output
   (`ErrBufferTooSmall`), `Skip` agreement, and a golden vector. Add the value to
   `stream/golden_test.go` when it belongs to a family that crosses trees.
5. Docs: package guide entry in the README, and a sentence here if it introduces
   a new mechanism.

### A new validator or option

Options live in `emitter/config` for the generator and in `config/…` for the
runtime. A runtime option is a field on the option struct plus a `With…`
function; the constructor reads it in one place and the streaming twin does the
same. Never silently ignore an option: either honour it or reject it.

### New internal helper

Only put something in `internal/` when at least two packages need it or when it
replaces a dependency. Document what it is *not* responsible for.

## 9. Testing

The suite is table-driven and lives next to the code. What it covers:

* every codec's round trip, boundaries (`0`, width edges, empty containers, nil),
  truncation and `Skip` agreement;
* buffer/stream byte parity (`stream/golden_test.go`);
* pointer identity, cycles and depth limits;
* Type dispatch, version migration and pinned-id stability;
* validators, allocation caps and zero-size containers;
* the generator: emitted fragments, ignored fields, field-option alignment,
  name collisions, Type duplicates, schema fingerprints, and a full
  generate → compile → run cycle in a temporary module;
* the empty interface: registration order, missing registration, map keys, nil
  identifiers, and both trees.

### Fuzz targets (build tag `fuzz`)

| Package | Targets |
|---------|---------|
| `values` | `FuzzString`, `FuzzBytes`, `FuzzSlice`, `FuzzMap`, `FuzzPtr` |
| `direct` | `FuzzString`, `FuzzBytes`, `FuzzArray`, `FuzzScalars` |
| `scalar` | `FuzzFixedWidth`, `FuzzTime` |
| `pointer` | `FuzzPointer`, `FuzzPointerSlice` |
| `typeid` | `FuzzType`, `FuzzTyped` |
| `varint` | `FuzzUnmarshal` |
| `stream` | `FuzzStreamDecode` (one value per streaming family: no panic, no over-read, `Skip` agreement) |
| `stream/varint` | `FuzzUnmarshal`, `FuzzSkip` |
| `stream/values` | `FuzzString`, `FuzzBytes`, `FuzzSlice`, `FuzzMap` |
| `stream/scalar` | `FuzzFixedWidth`, `FuzzTime` |
| `stream/direct` | `FuzzString`, `FuzzArray`, `FuzzScalars` |
| `stream/pointer` | `FuzzPointer`, `FuzzPointerSlice` |
| `stream/typeid` | `FuzzType`, `FuzzTyped` |
| `emitter/scanner` | `FuzzParseDefinedType`, `FuzzParseContainerType`, `FuzzParsePrimitive`, `FuzzScan` |

Every target asserts the same properties: arbitrary bytes never panic, the
consumed count stays inside the input, `Skip` matches `Unmarshal`, and a decoded
value round-trips with an exact `Size`. The buffer container targets and the
`direct` targets run under a memory limit so an allocation regression fails
instead of killing the runner. Crashers
are written to `<package>/testdata/fuzz/<target>`; commit them as seeds (one is
already committed under `varint/testdata/fuzz`).

### Portability

* `make portable` (and `make portable-quick`) cross-compiles every target in
  `go tool dist list` (`go build ./...`), then compiles the test files on a
  representative cross-section with `go test -exec=/bin/true`: both byte
  orders (ppc64, s390x, mips, mips64), 32-bit hosts, Windows, the BSDs and both
  wasm environments. The `Build` CI job runs it on every push.
* `endianness_test.go` pins the byte order and the fast-path guard (see §6);
  `TestBigEndianHost` skips unless the host is big-endian. `TestSliceBulkPathMatchesTheElementLoop` checks
  that the bulk copy and the per-element loop produce identical bytes on any
  host.
* A test that only works on one platform belongs behind a build tag and must
  still compile in the matrix.

### Stream safety

`stream/safety_test.go` is the contract for decoding untrusted streams. For one
representative value of every codec family it checks that:

* a nine-byte payload declaring a `MaxInt64` length fails immediately and
  allocates less than 8 MiB;
* a reader that keeps returning `(0, nil)` fails with `io.ErrNoProgress` instead
  of blocking (`internal.CopyN` bounds the empty reads, and the fixed-width reads go through it);
* an I/O error in the middle of a value reaches the caller unchanged;
* every truncation of every value fails cleanly and never reads past the input;
* `Skip` reports the same outcome as `Unmarshal` for every prefix;
* decoding leaves the next byte intact, through the one-byte adapter and through
  `bufio` alike.

`FuzzStreamDecode` (build tag `fuzz`) fuzzes the same properties. Add a table
row when you add a codec family.

### Documentation

`make examples` compiles and runs every complete `package main` program in
README §3/§6 (and any other section), compares the output when the README states
it, and skips the blocks that are one file of a multi-file example or a snippet
via an explicit allowlist in `main.go`.

`make doc-check` (the build-ignored `main.go`; the `Docs` CI job and the normal
test suite) verifies that the two documents match the code:

* every internal link in README.md resolves to a heading;
* every `package.Symbol` mentioned in README.md or AGENTS.md is exported by that
  package (looked up with `go doc`);
* README.md numbers its sections and subsections sequentially, and the table of
  contents lists exactly those headings in order;
* every `README §N` reference in AGENTS.md names an existing section;
* none of the retired names listed in `RETIRED` (in the script) survives.

A new documentation rule belongs in the script, not in a reviewer's memory.

### Coverage

Coverage is measured, not enforced. `make cover` runs the suite with a profile
over `go list ./...` and prints the module total; the CI job uploads the same
profile to Codecov. There is no statement-coverage gate and no exception list:
write the test that pins the behaviour you changed, not the test that moves a
number. A branch that cannot be reached is a reason to delete or restructure the
branch, not to add a coverage exception.

### Platform coverage

* `-race` on every run;
* `GOARCH=386` to exercise the 32-bit range checks (`ErrOverflow`) and the
  host-independent wire width;
* `golangci-lint` with the `fuzz` tag so the targets are type-checked too.

## 10. Examples

Every task guide in README §6 is a complete, copyable program: the full source
(types, codecs and a `main` that prints its values and the encoded bytes) sits
next to the explanation, with its expected output below it. The generator guides
in §7 include the type, the generator program, the generated file and the code
that uses it.

There is no examples directory to keep in sync: an example that is not in the
README does not exist, so it cannot drift.

## 11. Style

* **Doc comments** start with the identifier's name and say what the thing is
  *for*, not how it works.
* **Errors** are values from `errors.go` or `fmt.Errorf("...: %w", err)`; the
  message is lower case and has no punctuation.
* **No hidden state.** A codec is a value; the only stateful types are
  `PointerMap`, `ReversePointerMap` (per-value, documented) and the generator (per run).
* **Aliases** in imports: `genopts` (generator), `tpopts`, `stopts`, `fldopts`,
  `veropts`, `intropts`, `arropts`, `bslopts`, `mapopts`, `slopts`, `stropts`,
  and `w…` for the streaming packages in hand-written code (`wvalues`,
  `wdirect`, `wscalar`, `wvarint`, `wpointer`, `wtypeid`).
* **File names** describe a concern, not a Go type: `blobs.go`, `list.go`,
  `dict.go`, `time.go`, `pointer.go`, `memory.go`. Each package has a file named
  after it with the package doc.
* **Keep the README honest.** If a sentence becomes wrong, fix it in the same
  change; docs drift is a bug.

## 12. CI and release

| Job | What it does |
|-----|--------------|
| `Test` | gofmt check, `go vet`, `go test -race -covermode=atomic -coverprofile=coverage.out ./...`, `go build ./...`, Codecov upload on pushes |
| `Test (GOARCH=386)` | `GOARCH=386 go test ./...` on 32-bit |
| `Build` | `make portable`: build every Go target, test-compile the cross-section |
| `Docs` | `make doc-check`: links, documented symbols, numbering, retired names; `make examples` runs the README programs |
| `Offline` | `make deps-check` and `make offline`: no third-party module, no `go.sum`/`vendor/`, builds and tests with `GOPROXY=off`; gates releases |
| `Lint` | `make lint` and `make cli-lint`: `golangci-lint` over the library and the CLI |
| `Fuzz <target>` | one matrix entry per target: 15 s on a push, 5 min on the nightly schedule |
| `Test CLI (cmd)` | `make cli-build cli-vet cli-test cli-race` for the nested `cmd` module |
| `Publish release` | on a `v*` tag: verifies the CLI pins that version, runs `go test -bench`, and updates a styled benchmark table in the draft release notes |
| `Publish binco CLI` | on a `v*` tag: builds every target in `cmd/targets.txt`, writes `checksums.txt`, uploads the archives and publishes the draft release |
| `CLI portability` | `make cli-portable`: builds exactly the `cmd/targets.txt` matrix |

### Definition of done

A change is ready when all of these hold:

1. `gofmt -l .` prints nothing and `go vet ./...` passes.
2. `go test ./...`, `go test -race ./...` and `GOARCH=386 go test ./...` pass.
3. `make cli-vet cli-test` passes when the change touches the CLI.
4. `make cover` runs, and the tests for the behaviour you changed are present.
5. `make portable-quick` passes; before a release, run `make portable`.
6. `golangci-lint run --build-tags=fuzz` reports no issues.
7. `make doc-check` passes, and README and this file describe the new behaviour.
8. User-visible behavior and wire-format changes are documented in the README
   and, for a release, in the GitHub release notes.

Release checklist:

1. Update the `require` version in `cmd/go.mod` and document user-visible
   changes in the README and release notes.
2. Run `make fmt vet test race doc-check lint cli-vet cli-test cli-race cli-lint`,
   `GOARCH=386 go test ./...`, `make offline deps-check`, and `make portable`.
3. Tag `vX.Y.Z` and push it. CI runs benchmarks, builds every target in
   `cmd/targets.txt`, uploads archives and checksums, and publishes the draft.
4. Verify the release contains every archive and that
   `sha256sum -c checksums.txt` succeeds.

## 13. Easy-to-miss details

* Register the `any` union before adding a struct or defined type that contains
  `any`; `map[any]T` is rejected because decoded interface keys may not be
  comparable. Pin Type ids for data that must survive builds.
* Struct field options are positional: `stopts.WithField` has one entry for
  every field, including ignored fields. CLI field directives belong on the
  field line; package and type directives must immediately precede declarations.
* CLI `-dry-run` and `-scan` are read-only, including with `-debug`. Preserve
  this when changing the generator pipeline.
* Import paths use slash-separated `path` operations, not `filepath`; the latter
  produces Windows separators. A package used only by an expression must be
  declared with `genopts.WithImport` or `WithImportAlias`.
* Commit fuzz crashers as seeds. Do not commit generated output or test/coverage
  artifacts.
