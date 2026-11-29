# AGENTS.md

Working notes for anyone - human or coding agent - changing `binco`.

`README.md` is the user manual: how to encode data, what the bytes mean, how to
use each package. This file is the other half: how the repository is built, what
it promises, where a change belongs, and how to verify it.

The repository is on the v1 series (`v1.0.4` at the time of the deterministic
type-identifier change). That change is a breaking API and stream-format change:
type identifiers are now byte-slice digests, generated identifiers are variables,
and an explicit identifier uses `//binco:type=<hex>` while `typehash=` selects
the digest width. Treat the stream format in README §13 as frozen per major
series, and move documentation, tests and generated files with any change.

## Start here

| If you want to… | Read |
|-----------------|------|
| understand the layout | §3 Repository map |
| understand how a codec works | §4 Architecture |
| add or change a codec | §8 Adding to the library |
| touch the generator or templates | §7 The code generator |
| change the bytes on the stream | §6 Stream format and compatibility |
| run the checks before finishing | §2 Commands, §9 Testing |
| prepare a release | §12 CI and release |

## 1. Ground rules

1. **One third-party dependency.** `go.mod` requires
   `github.com/malivvan/xxhash v1.2.1`, used only by `gen` to derive
   deterministic type identifiers. There is no `vendor/`, and `go.sum` is
   committed. The runtime packages (`binco`, `varint`, `scalar`, `values`,
   `stream`) must stay stdlib-only; `make deps-check` enforces that. The CLI is
   the main package `./cmd` in that same module, so one build covers both. The
   import pruning and path validation the generator once took from
   `golang.org/x/{mod,tools}` live in `gen/imports.go` and `gen/path.go`.
   `GOPROXY=off go build ./...` and `go test ./...` must pass once the module
   cache is populated (`go mod download`).
2. **One format, two implementations.** A codec family with a buffer and a stream
   flavour must emit and accept the same bytes; changing one means checking the
   other. A zero-copy buffer codec may have no stream twin when a stream cannot
   preserve its semantics.
3. **Every Go target builds.** The stream format is little-endian on every host and
   no codec may depend on the host's byte order or word size. `make cross`
   builds every target in `go tool dist list` and test-compiles a cross-section
   with `go test -exec=/bin/true`: both byte orders (ppc64, s390x, mips, mips64),
   32-bit hosts, Windows, the BSDs, both wasm environments. Run it before a
   release; the per-push `Build` job compiles every package for the shipped CLI
   matrix instead, and `make cross-quick` is the fast local subset. Android and
   iOS link main packages through cgo only, so there the script builds the
   library packages and says so.
4. **Stream decoding is bounded by what arrives.** A length read from a stream
   never becomes an upfront allocation, a codec never reads past the value it
   decodes, and a reader that stops making progress fails with `io.ErrNoProgress`
   instead of blocking. `stream/safety_test.go` enforces this per codec family.
5. **Documentation is part of the change.** Every exported package-level
   identifier has a doc comment and every exported behaviour has a section in the
   README or this file. One method set (`Marshal`, `Unmarshal`, `Size`, `Skip`) is
   covered by its type's comment, not by four separate ones.
6. **Errors for malformed data.** A short output buffer makes `Marshal` panic with
   `binco.ErrBufferTooSmall`; documented constructors may panic on invalid
   programming-time configuration. Malformed input must return an error.
7. **Tests are deterministic.** No sleeps, no wall-clock assumptions, no network,
   no ordering that depends on map iteration. The generated-code test runs the
   real `go` tool in a temporary module and is skipped by `go test -short`.
8. **No generated files are committed.** `TestGeneratedCodeCompilesAndRuns`
   writes the generator's output into a temporary module and compiles it; the
   README guides are the reference. Never add generated code by hand.

## 2. Commands

```bash
make build test vet race fmt lint cover doc-check examples cross-quick
GOARCH=386 go test ./...               # 32-bit range checks
make cross                             # every target; before a release
make cli-build cli-test cli-vet cli-race cli-lint cli-cross
make deps-check offline                # dependency/vendor checks and offline builds
make bench

go test -short ./...                   # skips the generated-code compile test
go test -tags=fuzz -run='^$' ./...     # type-check the fuzz targets
go test -tags=fuzz -run='^$' -fuzz=FuzzString -fuzztime=30s ./values
```

`make fmt` only lists files that need formatting; it does not rewrite them. `make
cover` writes the ignored `coverage.out`. `make lint` runs `golangci-lint` with
the `fuzz` build tag. Root `go test ./...` and the other root-module commands
include `./cmd`; the `cli-*` targets scope one command to the CLI, and
`make cli-cross` cross-builds the CLI release matrix, and `make cli-targets`
prints it.

## 3. Repository map

```
.
├── binco.go, codec.go, length.go, numbers.go
├── schema.go, pointer.go
├── varint/, scalar/, values/
├── stream/              stream counterparts and stream helpers
├── gen/                 generator API, options, pipeline stages, templates, fixtures
├── cmd/                 CLI main package
├── main.go              build-ignored docs/example tooling
├── Makefile             build, test and release entry points
└── .github/workflows/   CI
```

`cmd/` is a main package of this module: install it with
`go install github.com/malivvan/binco/cmd@latest`, or build the working tree with
`make cli-build`. The CLI release matrix is declared twice - as `CLI_TARGETS` in
the Makefile and as `CLI_TARGETS` in `.github/workflows/ci.yml` - because the
publish job reads the workflow, not the Makefile. `make cli-targets` prints it,
and the `CLI matrix` job fails when the two lists differ.

### The two trees

Every codec package has a stream twin that emits and accepts identical bytes:
`binco` ↔ `stream`, and `varint`, `scalar` and `values` ↔ the same name under
`stream/`. The stream tree is a separate implementation, not a wrapper: a
buffer codec knows the whole input, a stream codec must cope with what has
arrived. The one deliberate exception is the zero-copy half of `values`: a stream
cannot hand out a view of bytes it has not read yet, so `values.StringView` and
`values.ByteSliceView` have no stream twin - `stream/values` copies. `stream/golden_test.go` guards that duplication - it encodes
with one side and decodes with the other, both ways, and compares the bytes. Add a
value to that table when you change a codec family.

Stream-only rules (the buffer side has no counterpart):

* A stream that ends before the first byte of a value returns `io.EOF`; a value
  that starts and does not finish returns `io.ErrUnexpectedEOF`.
* `stream.Decode` never buffers ahead, because it cannot know whether the caller
  still needs the bytes of the next message. `stream.NewDecoder` owns one
  `bufio.Reader` and is the fast path for a stream the codec consumes.
* Lengths never become an upfront allocation; blobs grow with the bytes that
  arrive (`stream.ReadFixed`, `stream.DiscardFixed`).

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

Stream codecs mirror it: `Marshal` returns `(n int, err error)`, and
`Reader`/`Writer` replace `[]byte`.

Four invariants hold for every codec, including generated ones:

1. `Size(v) == len(Marshal(v, buf))` for a large enough `buf`.
2. `Unmarshal` consumes exactly `Size` bytes of the value it returns.
3. `Skip` advances exactly as far as `Unmarshal` would and applies the same range
   checks - a value `Unmarshal` rejects is not silently skipped.
4. Decoding never reads past the value and never panics on malformed input.

`binco.Encode`/`Decode` are the convenience wrappers; `DecodeExact` adds
`ErrTrailingBytes` for one-value-per-message protocols; `AppendEncode` and
`AppendMarshal*` grow a caller-owned buffer and verify the codec's size contract
(`ErrWrongSize`).

### 4.2 Layering

```
user code ──► gen ──► res/*.tmpl ──► generated source
                 │
                 ├─► scanner, classifier, type names
                 ├─► builder (reflect type → Specification)
                 ├─► converter (complete ⇄ full ⇄ relative name)
                 └─► imports + path validation
user code ──► values ──► varint, scalar ──► binco
                 │
                 └─► stream ──► stream/values, stream/scalar ──► binco
```

`gen` is one package: the stages the generator runs are files in it, not
imports, because each stage reads the same option types the public API takes.

The config of a container (`SliceConfig`, `MapConfig`, `BytesConfig`,
`StringConfig`, `ArrayConfig`) lives in `values` next to the codec that reads
it.

`binco` knows nothing about the codec packages: it defines the contract, the error
values and the safety helpers, including `binco.FixedWidthOf`, which the slice
codecs use to decide whether they can copy a whole slice. `varint`/`scalar`/
`values` depend only on `binco` and each other where a container needs an element
codec; each one writes its own little-endian bytes (`encoding/binary`), and the
stream tree reads its fixed-size values through `stream.ReadFull`.
Pointer identity is a codec inside `values` that combines other codecs and adds
no stream type of its own. `stream/*` mirrors the same layering, and `gen` consumes the library and never
the reverse.

### 4.3 Codec families

| Package | Role | Notes |
|---------|------|-------|
| `varint` | LEB128, ZigZag, positive lengths | canonical encodings only; `PositiveInt*` range-check |
| `scalar` | fixed width, little-endian | implements `binco.FixedWidth` for the bulk slice path |
| `values` | bools, length-prefixed containers, pointers and arrays | per-element dispatch; `StringView`/`ByteSliceView` alias the buffer, the plain codecs copy; `NewPointerSerializer` keeps pointer identity |

Siblings must agree byte for byte: `varint`/`scalar` on numbers, `values` on
strings and blobs, buffer and stream everywhere.

An `any` (empty interface) field has no runtime codec. The generator emits a
type-identifier dispatcher over the implementations registered with
`RegisterInterface(reflect.TypeFor[any](), ...)`, reusing the named-interface
templates, with the zero-length identifier for nil. That is why `AddStruct` needs
the union before it can render a type that holds `any`.

### 4.4 Config

`values` holds the config structs of its container codecs - `SliceConfig`,
`ArrayConfig`, `BytesConfig`, `MapConfig` and `StringConfig`. A constructor takes
a pointer to the one config of its own kind; a nil conf selects every default and
a nil field keeps the default, so there is no second constructor family. The
constructors return `binco.Serializer[T]` (stream: `stream.Serializer[T]`), which
is all a caller needs.

Generated code spells them `&values.SliceConfig{LenValidator: ...}` and so on; it
never names an option package of its own. Hand-written code aliases the stream
libraries `svalues`, `sscalar`, ... Keep those spellings.

### 4.5 Limits and safety

| Mechanism | Where | Behaviour |
|-----------|-------|-----------|
| `binco.CheckLength` / `CheckLengthElem` | every length-prefixed codec | compares against the remaining bytes without adding, so a hostile length is `ErrTruncated`, not a panic |
| `binco.AllocHint` | slice/map/blob decoding | caps the initial allocation by the input, so five bytes cannot ask for gigabytes |
| `binco.MaxZeroSizeElements` | containers of zero-byte elements | `ErrTooLargeLength` above the cap |
| `binco.Depth` / `MaxDepth` | `values.NewPointerSerializer` | nesting per decoded value |
| `binco.Budget` / `DecodeBudget` | nested containers and generated structs | opt-in byte/element budget, `ErrBudgetExceeded` |
| `binco.MaxPointerDepth` | plain pointer codec | one atomic counter per serializer |
| canonical varints | `varint` | `ErrNonCanonical` for a non-shortest encoding |
| typed pointer ids | `binco.PointerMap` / `ReversePointerMap` | keyed by `(address, reflect.Type)`, mismatch is `ErrPointerTypeMismatch` |
| `binco.MaxTypeSize` | `values.Type`, `stream/values.Type`, `gen` | type identifiers are length-prefixed digests of 1..32 bytes; above the cap is `ErrTooLargeLength` |

Call `binco.CheckWrite` before writing, or panic with `binco.ErrBufferTooSmall`
where a length is already known; never index the slice and let the runtime panic.

### 4.6 Shared helpers

There is no `internal/` package: each helper lives in the package that needs it,
and only what two packages share is exported.

| Helper | Where | Used by |
|--------|-------|---------|
| little-endian byte coding (`putLE*`, `readLE*`, `SkipInteger*`, word helpers) | `scalar/integer.go` | the `scalar` codecs |
| little-endian stream coding (`writeLE*`, `readLE*`, `SkipInteger*`, word helpers) | `stream/scalar/memory.go` | the `stream/scalar` codecs |
| bounded stream reads (`CopyN`, `ReadFull`, `ReadFixed`, `DiscardFixed`) | `stream/io.go` | `stream`, `stream/scalar`, `stream/values` |
| fixed-width bulk decision (`binco.FixedWidthOf`) | `numbers.go` | `values`, `stream/values` |
| import pruning (`processImports`) and path validation (`checkModulePath`, `checkImportPath`) | `gen/imports.go`, `gen/path.go` | `gen` |

`gen/test` holds the fixture types the generator tests reflect over; it is a
normal (importable) package, so the generated-code test can name its types from
the temporary module it builds.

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
| `binco.ErrPointerTypeMismatch` | a pointer id defined by another type |
| `binco.ErrSchemaMismatch` | `NewSchemaSerializer` saw a different fingerprint |
| `binco.ErrBudgetExceeded` | a decode exceeded its byte/element budget |
| `binco.ErrTrailingBytes` | `DecodeExact` found data after the value |
| `binco.ErrWrongArrayType` | `NewArraySerializer` got mismatched type parameters (panic) |
| `binco.ErrDuplicateType` | two types resolve to the same identifier, or two generated names collide |
| `gen.ErrCodeGenFailed`, `gen.ErrNameCollision` | generator failures; `Generate` wraps the cause with `%w` |
| `gen.ErrNoSerializer` | a field type has no codec; add it or name one in `gen.GeneratorConfig.SerializerNames` |
| `gen.ErrNoAnySerializer` | a struct or defined type holds `any` before `RegisterInterface(reflect.TypeFor[any](), ...)` registered its implementations |

`NewSchemaSerializer` raises `binco.ErrSchemaMismatch` when the 64-byte fingerprint
prefix differs. `ErrNilInterface` is reserved for hand-written codecs: no code
path in the module raises it, but a custom dispatcher may return it.

Rules:

* Wrap with `%w` (or use `errors.Is`-compatible sentinels); never compare error
  strings.
* A decoder returns the exact error it got from a nested codec; do not replace it.
* Stream codecs pass I/O errors through unchanged, except the
  `io.EOF`/`io.ErrUnexpectedEOF` mapping in §3.

## 6. Stream format and compatibility

The format is specified in README §13. Repository-side rules:

* **The bytes are the contract.** `codec_test.go` (`TestGoldenVectors`) and
  `stream/golden_test.go` pin the primitive encodings and the cross-tree parity.
  Changing them is a deliberate format change: update the vectors and the README,
  and describe it in the GitHub release notes.
* **`int`/`uint` are 64-bit on every host.** A 32-bit build reports `ErrOverflow`
  for values it cannot hold; tests must not assume the host width.
* **The stream bytes are little-endian on every host.** Every multi-byte value goes
  through `encoding/binary`'s explicit `LittleEndian` (or shifts); no codec
  reinterprets host memory. The only raw-memory path is the fixed-width slice
  copy, gated by `binco.FixedWidthOf` on `binco.HostLittleEndian`, which comes from
  `binary.NativeEndian` - never from a pointer probe. `codec_test.go` pins the
  golden bytes on any host (`TestStreamBytesAreLittleEndianOnEveryHost`) and checks
  the fast-path guard (`TestHostEndiannessMatchesStdlib`); `TestBigEndianHost`
  skips on little-endian hosts and asserts the fast path is disabled on ppc64,
  s390x, mips and mips64.
* **Times decode to UTC.** Nothing may return `time.Local`.
* **Lengths default to `varint.PositiveInt`.** Changing a length codec changes the
  format.
* **Maps are unordered** unless `NewSortedMapSerializer` is used; do not make a
  test depend on map order.
* **Pointer ids start at zero per value** and are reset by `values.WrapPointer`.
* **Type identifiers are deterministic.** Each is the digest of
  `PkgPath + "." + Name` under `gen.GeneratorConfig.TypeHash` (64-bit default).
  `gen.GeneratorConfig.Types` is an optional override map;
  `Generator.TypeRegistry` returns the mapping for a golden file. Two types that
  resolve to the same identifier fail generation with `binco.ErrDuplicateType`.
  Changing the package path, type name, hash width or hash algorithm is a
  stream-format change.
* **Every generated struct carries a `SchemaFingerprint`** constant (SHA-256 of
  field names and types in declaration order). Changing field order changes it -
  the early warning the README promises.
* **An interface payload writes the concrete type's identifier then its payload**,
  and nil is the zero-length identifier (`0x00`). The identifier is read through
  `values.OptionalType`, which accepts the empty marker; `values.Type` keeps
  rejecting it. `any` adds no bytes of its own and no new stream type.

## 7. The code generator

### Pipeline

```
Add*/Register*  ──► build.go ──► Specification ──► text/template ──► processImports ──► Generate
      │                ▲
      │                └── scan.go + type.go + classify.go + convert.go
      └── records queued work, foreign types, anonymous serializers, id groups
```

| File / package | Responsibility |
|----------------|----------------|
| `gen.go` | package doc, public API, queue, identifier resolution, rendering, `Generate` |
| `names.go` | naming (`FooBinco`, `FooTypedBinco`, `FooType`, schema constant), type→codec mapping (`SerializerOf`), name-collision detection |
| `typehash.go` | canonical identity (`TypeIdentity`), hash widths (`TypeHash`), `TypeFor`, `ParseTypeHash` |
| `templates.go` | template helpers: signatures, last-argument spelling, patterns |
| `modes.go` | Go type → codec package per generator mode |
| `res/*.tmpl` | the emitted source, one template per declaration: `<subject>_serializer` for a whole serializer, `<subject>_<method>` for one method of one, and `package`, `imports`, `types`, `anon_serializers` for the parts of the file itself |
| `config.go` | the six config groups and the types they set (`GeneratorConfig`, `TypeConfig`, ...) |
| `spec.go` | the specifications the templates render |
| `build.go` | reflect type → specification, registration errors, validators, anonymous collections, keyword encoding |
| `convert.go` | complete name ⇄ full name ⇄ relative name; records referenced packages |
| `scan.go` | decomposes type-name strings; does not use reflect |
| `type.go` | name types and their parsing |
| `classify.go` | type predicates (is it defined, a struct, an interface, a primitive, ...) |
| `test/` | fixture types the generator tests reflect over |

### Import handling

The import block has two sources: the fixed superset in `res/imports.tmpl`
(the codec packages, `fmt`, `reflect`) and the packages the converter resolved
while building types (`TypeNameConverter.Imports`). `processImports` then removes
unused entries, deduplicates by path (keeping an explicit alias) and formats the
file.

So a package that appears **only inside a validator or migration expression** has
no type to derive it from and must be listed in
`gen.GeneratorConfig.Imports`. The generator does not guess import paths.

### Adding a generator feature

1. Add the field to its config in `config.go`, with a doc comment and a test in
   the matching `_test.go` file.
2. Carry it through the specification and the builder; validate expressions with
   `ValidateExpr`/`ValidateIdent` wherever user text is pasted into source.
3. Teach the relevant template(s), both the `Stream` and non-`Stream` branches.
4. Add a generator test that asserts the emitted fragment and, where the change is
   substantial, that the output compiles (`TestGeneratedCodeCompilesAndRuns`).

### Adding a type kind

`Kind` (scan) → the builder (parse and validate) → the specification (fields) →
`SerializerFns.SerializerOf` (codec choice) → templates (marshal/unmarshal/size/skip) → tests
for every mode (safe, unsafe, stream) and for the foreign and local cases.

`KindAny` is the exception that proves the rule: it has no anonymous
serializer and no runtime codec. `SerializerFns.SerializerOf` returns the generated union
(`anyBinco`) for it, and `AddStruct`/`AddDefinedType` require that union to exist
first (`gen.ErrNoAnySerializer`).

## 8. Adding to the library

### A new codec

1. Buffer flavour: implement `binco.Serializer[T]`, use `binco.CheckLength` for
   anything length-prefixed and `binco.CheckWrite` before writing.
2. Stream flavour in the matching `stream/…` package, with the same bytes and the
   EOF mapping.
3. `Size` must be exact; if the codec writes a fixed-width raw little-endian value,
   implement `FixedWidth()` so slices take the bulk path.
4. Tests: round trip, boundaries, truncation (`ErrTruncated`), short output
   (`ErrBufferTooSmall`), `Skip` agreement, and a golden vector. Add the value to
   `stream/golden_test.go` when it belongs to a family that crosses trees.
5. Docs: a package guide entry in the README, and a sentence here if it introduces
   a new mechanism.

### A new validator or config

The generator configuration lives in `gen` as one config per call
(`GeneratorConfig`, `TypeConfig`, `FieldConfig`, `StructConfig`,
`InterfaceConfig`, `InterfaceRegisterConfig`, `VersionConfig`); the runtime
configuration of a container codec lives in `values` as the matching `…Config`
struct. A constructor takes its config by pointer - `nil` selects every default -
and reads it in one place, and the stream twin does the same. Never silently
ignore a field: honour it or reject it.

### New shared helper

A helper lives in the package that needs it. Promote it to a second package only
when that package needs it too, and then export it with a doc comment that says
what it is *not* responsible for; there is no `internal/` package to hide it in.

## 9. Testing

The suite is table-driven and lives next to the code. It covers:

* every codec's round trip, boundaries (`0`, width edges, empty containers, nil),
  truncation and `Skip` agreement;
* buffer/stream byte parity (`stream/golden_test.go`);
* pointer identity, cycles and depth limits (both pointer codecs);
* type-identifier dispatch, version migration and deterministic-id stability;
* validators, allocation caps and zero-size containers;
* the generator: emitted fragments, ignored fields, field-option alignment, name
  collisions, duplicate identifiers, schema fingerprints, and a full generate →
  compile → run cycle in a temporary module;
* the empty interface: registration order, missing registration, map keys, nil
  identifiers, and both trees.

### Fuzz targets (build tag `fuzz`)

| Package | Targets |
|---------|---------|
| `values` | `FuzzString`, `FuzzBytes`, `FuzzSlice`, `FuzzMap`, `FuzzPtr`, `FuzzType`, `FuzzTyped`, `FuzzStringView`, `FuzzBytesView`, `FuzzArray`, `FuzzPointer`, `FuzzPointerSlice` |
| `scalar` | `FuzzFixedWidth`, `FuzzTime` |
| `varint` | `FuzzUnmarshal` |
| `stream` | `FuzzStreamDecode` (one value per stream family: no panic, no over-read, `Skip` agreement) |
| `stream/varint` | `FuzzUnmarshal`, `FuzzSkip` |
| `stream/values` | `FuzzString`, `FuzzBytes`, `FuzzSlice`, `FuzzMap`, `FuzzType`, `FuzzTyped`, `FuzzArray`, `FuzzPointer`, `FuzzPointerSlice` |
| `stream/scalar` | `FuzzFixedWidth`, `FuzzTime` |
| `gen` | `FuzzParseDefinedType`, `FuzzParseContainerType`, `FuzzParsePrimitive`, `FuzzScan` |

Every target asserts the same properties: arbitrary bytes never panic, the consumed
count stays inside the input, `Skip` matches `Unmarshal`, and a decoded value
round-trips with an exact `Size`. The container targets and the zero-copy
`values` targets run under a memory limit, so an allocation regression fails
instead of killing the runner. The fuzzer writes a crasher to
`<package>/testdata/fuzz/<target>`; commit it as a seed. The sample crasher kept in
`varint/test/fuzz` predates that layout, so its bytes are also a seed in
`FuzzUnmarshal` - Go only loads the corpus from `testdata/fuzz`.

### Cross-compilation

* `codec_test.go` pins the byte order and the fast-path guard (see §6);
  `TestBigEndianHost` skips unless the host is big-endian, and
  `TestSliceBulkPathMatchesTheElementLoop` checks that the bulk copy and the
  per-element loop produce identical bytes on any host.
* A test that only works on one platform belongs behind a build tag and must still
  compile in the matrix.

### Stream safety

`stream/safety_test.go` is the contract for decoding untrusted streams. For one
representative value of every codec family it checks that:

* a nine-byte payload declaring a `MaxInt64` length fails immediately and
  allocates less than 8 MiB;
* a reader that keeps returning `(0, nil)` fails with `io.ErrNoProgress` instead of
  blocking (`stream.CopyN` bounds the empty reads, and the fixed-width reads go
  through `stream.ReadFull`);
* an I/O error in the middle of a value reaches the caller unchanged;
* every truncation of every value fails cleanly and never reads past the input;
* `Skip` reports the same outcome as `Unmarshal` for every prefix;
* decoding leaves the next byte intact, through the one-byte adapter and through
  `bufio` alike.

`FuzzStreamDecode` (build tag `fuzz`) fuzzes the same properties. Add a table row
when you add a codec family.

### Documentation

`make examples` compiles and runs every complete `package main` program in the
README, compares the output where the README states it, and skips - through an
explicit allowlist in `main.go` - the blocks that are one file of a multi-file
example or a snippet.

`make doc-check` (the build-ignored `main.go`; the `Docs` CI job and the normal
test suite) verifies that the two documents match the code:

* every internal link in README.md resolves to a heading;
* every `package.Symbol` mentioned in README.md or AGENTS.md is exported by that
  package (looked up with `go doc`);
* README.md numbers its sections and subsections sequentially, and its table of
  contents lists exactly those headings in order;
* every `README §N` reference in AGENTS.md names an existing section;
* none of the retired names pinned in `main.go` survives.

A new documentation rule belongs in the script, not in a reviewer's memory.

### Coverage

Coverage is measured, not enforced. `make cover` runs the suite with a profile over
`go list ./...` and prints the module total; CI uploads the same profile to
Codecov. There is no statement-coverage gate and no exception list: write the test
that pins the behaviour you changed, not the test that moves a number. A branch
that cannot be reached is a reason to delete or restructure it, not to add a
coverage exception.

### Platform coverage

* `-race` on every run;
* `GOARCH=386` to exercise the 32-bit range checks (`ErrOverflow`) and the
  host-independent stream width;
* `golangci-lint` with the `fuzz` tag, so the targets are type-checked too.

## 10. Examples

Every task guide in README §6 is a complete, copyable program - the full source,
the bytes it prints and its expected output - and the generator guides in §7 add
the generator program and the generated file. There is no examples directory to
keep in sync: an example that is not in the README does not exist, so it cannot
drift.

## 11. Style

* **Doc comments** start with the identifier's name and say what the thing is
  *for*, not how it works.
* **Errors** are values from `binco.go` or `fmt.Errorf("...: %w", err)`; the
  message is lower case and has no punctuation.
* **No hidden state.** A codec is a value; the only stateful types are
  `PointerMap`, `ReversePointerMap` (per-value, documented) and the generator (per
  run).
* **Aliases** in imports: `w…` for the stream packages in hand-written code
  (`svalues`, `sscalar`, `svarint`). The generator needs no alias: every option it
  takes is a name in `gen`.
* **File names** describe a concern, not a Go type: `blobs.go`, `list.go`,
  `dict.go`, `time.go`, `pointer.go`, `memory.go`. Each package has a file named
  after it that carries the package doc.
* **Keep the README honest.** If a sentence becomes wrong, fix it in the same
  change; docs drift is a bug.

## 12. CI and release

| Job | What it does |
|-----|--------------|
| `Test` | gofmt check, `make vet`, `make test`, `go test -race -covermode=atomic -coverprofile=coverage.out ./...`, `make build`, Codecov upload on pushes |
| `Test (386)` | `GOARCH=386 go test ./...` on 32-bit |
| `CLI matrix` | compares the workflow `CLI_TARGETS` with `make -s cli-targets` and renders it as the `Build` matrix |
| `Build (<target>)` | one matrix entry per shipped CLI target: `GOOS`/`GOARCH` `go build ./...` |
| `Docs` | `make doc-check` and `make examples` |
| `Lint` | `make lint` and `make cli-lint`: `golangci-lint` over the library and the CLI |
| `<target>` (fuzz) | one matrix entry per fuzz target, named after it: 15 s on a push, 5 min on the nightly schedule |
| `Test CLI` | `make cli-build cli-vet cli-test cli-race` |
| `Release` | on a `v*` tag, after every test job and `Build CLI`: verifies the tag names the module version, runs `go test -bench`, updates a styled benchmark table in the draft notes |
| `Release CLI` | on a `v*` tag: builds every target in `CLI_TARGETS`, writes `checksums.txt`, uploads the raw binaries and publishes the draft |
| `Build CLI` | `make cli-cross`: builds the command for exactly the `CLI_TARGETS` matrix |

### Definition of done

1. `gofmt -l .` prints nothing and `go vet ./...` passes.
2. `go test ./...`, `go test -race ./...` and `GOARCH=386 go test ./...` pass.
3. `make cli-vet cli-test` passes when the change touches the CLI.
4. `make cover` runs, and the tests for the behaviour you changed are present.
5. `make cross-quick` passes; before a release, run `make cross`.
6. `golangci-lint run --build-tags=fuzz` reports no issues.
7. `make doc-check` passes, and the README and this file describe the new
   behaviour.
8. User-visible behaviour and stream-format changes are documented in the README
   and, for a release, in the GitHub release notes.

### Release checklist

1. Document user-visible changes in the README and the release notes, and check
   that `CLI_TARGETS` still lists every CLI target the release ships, in the
   Makefile and in the workflow.
2. Run `make fmt vet test race doc-check lint cli-vet cli-test cli-race cli-lint`,
   `GOARCH=386 go test ./...`, `make offline deps-check`, and `make cross`.
3. Tag `vX.Y.Z` and push it. CI runs benchmarks, builds every target in
   `CLI_TARGETS`, uploads the binaries and their checksums, and publishes the
   draft.
4. Verify the release contains one raw binary per `CLI_TARGETS` entry (Windows
   with `.exe`, nothing compressed) and that `sha256sum -c checksums.txt`
   succeeds.

## 13. Easy-to-miss details

* Register the `any` union before adding a struct or defined type that contains
  `any`; `map[any]T` is rejected because decoded interface keys may not be
  comparable. Type identifiers are deterministic; override one only when a payload must keep an older id.
* Struct field options are positional: `gen.StructConfig.Fields` has one entry
  for every field, including ignored fields. CLI field directives belong on the field line;
  package and type directives must immediately precede declarations.
* CLI `-dry-run`, `-check` and `-scan` are read-only, including with `-debug`.
  Preserve this when changing the generator pipeline. Read-only generation runs
  the temporary generator with `-mod=readonly`, so the target module needs
  `github.com/malivvan/xxhash` in `go.sum`; the CLI prints a `go mod tidy` hint
  when it is missing.
* Type ids are deterministic: package-scope `typehash=32|64|128|256` selects the
  digest, type-scope `type=<hex>` overrides one. The old numeric `type=<int>`
  form is gone; `type` now takes hexadecimal identifier bytes. Generated
  `<Type>Type` declarations are `var`, not `const`, and dispatchers use
  `switch string(typ)` with `case ""` for nil.
* Import paths use slash-separated `path` operations, not `filepath`, which
  produces Windows separators. A package used only by an expression must be
  declared in `gen.GeneratorConfig.Imports`.
* Commit fuzz crashers as seeds. Do not commit generated output or test/coverage
  artifacts.
