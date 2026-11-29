# binco [![Go Reference](https://pkg.go.dev/badge/github.com/malivvan/binco.svg)](https://pkg.go.dev/github.com/malivvan/binco) [![Release](https://img.shields.io/github/v/release/malivvan/binco.svg?sort=semver)](https://github.com/malivvan/binco/releases/latest) [![CI](https://github.com/malivvan/binco/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/malivvan/binco/actions/workflows/ci.yml) [![codecov](https://codecov.io/gh/malivvan/binco/branch/master/graph/badge.svg)](https://codecov.io/gh/malivvan/binco) [![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

`binco` is a binary serialization toolkit for Go: codecs for every built-in
type, a zero-copy fast path, pointer identity for graphs, a stream API, and a
generator that writes serializers for your own types.

The format is schema-driven. Sender and receiver share the same Go types, so a
payload carries values only - no field names, no type tags, no alignment
padding:

```go
type Foo struct {
	A int
	B bool
	C string
}

Foo{A: 300, B: true, C: "hi"}    ->    [216 4 1 2 104 105]
```

Three usage paths are documented in this order: the [CLI](#2-cli), the
[code generator](#3-code-generation), and the [packages](#4-packages). Each
large package has its own guide next to its code; this README is the overview
and the entry point.

## Contents

* [Install](#1-install)
* [CLI](#2-cli)
  * [Install and run](#21-install-and-run)
  * [Directives and flags](#22-directives-and-flags)
  * [Read-only modes](#23-read-only-modes)
* [Code generation](#3-code-generation)
  * [Generator setup](#31-generator-setup)
  * [Generated code](#32-generated-code)
  * [Modes and options](#33-modes-and-options)
* [Packages](#4-packages)
  * [binco](#41-binco)
  * [varint](#42-varint)
  * [scalar](#43-scalar)
  * [values](#44-values)
  * [stream](#45-stream)
  * [rpc](#46-rpc)
* [Getting started](#5-getting-started)
  * [A number](#51-a-number)
  * [Where to go next](#52-where-to-go-next)
* [Errors and limits](#6-errors-and-limits)
* [FAQ](#7-faq)
* [Working on binco](#8-working-on-binco)

## 1. Install

```bash
go get github.com/malivvan/binco@latest
```

* Go 1.27.3 or newer.
* **No third-party dependencies.** `go.mod` requires nothing, there is no
  `vendor/`, and the CLI is the main package `./cmd` of the same module.
  `make deps-check` and `GOPROXY=off go build ./...` enforce it.

The library lives at the module root and under `pkg/`:

```go
import (
	"github.com/malivvan/binco"              // contract, errors, helpers
	"github.com/malivvan/binco/pkg/varint"   // variable-length numbers
	"github.com/malivvan/binco/pkg/scalar"   // fixed-width numbers and time
	"github.com/malivvan/binco/pkg/values"   // bool, text, containers, pointers
	"github.com/malivvan/binco/pkg/stream"   // stream API
)

import "github.com/malivvan/binco/rpc"       // bidirectional RPC
```

The stream format is frozen per major series. Release notes are on
[GitHub](https://github.com/malivvan/binco/releases).

## 2. CLI

### 2.1 Install and run

```bash
go install github.com/malivvan/binco/cmd@latest

binco .              # current directory (the default)
binco ./...          # every package in the module
binco ./pkg/people   # one package
```

Every release publishes an uncompressed binary per CLI target next to
`checksums.txt`. From a checkout, `make cli-build` builds `./binco` instead.
The full command reference is in [cmd/README.md](cmd/README.md).

The CLI reads `//binco:` comments, renders a small generator program, runs it,
and writes `binco.gen.go` next to each package. It is the fastest path for a
project that already uses directives; a manual generator program is covered in
[Code generation](#3-code-generation).

### 2.2 Directives and flags

A directive is a line comment starting with `binco:`; both `//binco:` and
`// binco:` work. Its payload is a `;`-separated list of bare flags and
`key=value` settings, and consecutive directive lines in one comment group are
joined. A package or type directive applies to the declaration immediately
below it; a field directive is a trailing comment on the field line.

| Flag | Meaning |
|------|---------|
| `-o`, `-output` | output file name per package (default `binco.gen.go`) |
| `-verbose` | show debug events |
| `-debug` | keep the temporary generator program and continue after failures |
| `-dry-run` | scan, render and validate, but write nothing |
| `-check` | fail when a generated file is stale or missing |
| `-scan` | audit packages for encodings binco could replace |
| `-version`, `-h` | version and usage |

The flags also accept the GNU double-dash spelling. The accepted package,
type and field keys, their values and the directive examples are documented in
[cmd/README.md](cmd/README.md#command-reference).

### 2.3 Read-only modes

`-dry-run`, `-check` and `-scan` never modify a package: they write no generated
file, no failure diagnostic and no kept generator, even with `-debug`. They
resolve packages with `-mod=readonly`, so `go.mod` stays untouched.

`binco -scan ./...` reports imports and selector uses of JSON, gob, XML, CSV,
ASN.1, YAML, MessagePack, CBOR, protobuf, Thrift, Avro and BSON. A finding is
evidence to review, not an automatic rewrite: JSON and similar formats usually
stay at external interfaces, while binco fits internal payloads.

## 3. Code generation

### 3.1 Generator setup

Add the directive to the file that declares the types:

```go
//go:generate go run ./gen
```

and write a generator program that names the types explicitly:

```go
g, err := gen.NewGenerator(&gen.GeneratorConfig{PkgPath: "example.com/app/pkg"})
if err != nil {
	log.Fatal(err)
}
if err := g.AddDefinedType(reflect.TypeFor[pkg.Int](), gen.TypeConfig{}); err != nil {
	log.Fatal(err)
}
if err := g.AddStruct(reflect.TypeFor[pkg.Foo[pkg.Int]](), gen.StructConfig{}); err != nil {
	log.Fatal(err)
}
src, err := g.Generate()
if err != nil {
	log.Fatal(err)
}
if err := os.WriteFile("pkg/binco.gen.go", src, 0o644); err != nil {
	log.Fatal(err)
}
```

`gen` supports structs, defined types, containers, pointers, generics,
interfaces and versioned types. The complete setup, including the multi-file
layout and the generated code, is in
[gen/README.md](gen/README.md#getting-started).

### 3.2 Generated code

For a type `Person`, the generator writes `PersonBinco`, a
`binco.Serializer[Person]` with `Marshal`, `Unmarshal`, `Size` and `Skip`, plus
the `MarshalBinco`/`SizeBinco` methods that make the value self-marshalling. A
`SchemaFingerprint` constant captures the field names and types in declaration
order.

The generated file is ordinary Go source with no reflection and no run-time
type lookups. `go generate` is the normal way to refresh it; `binco -check` is
the CI-friendly way to detect a stale file.

### 3.3 Modes and options

| Mode | Numbers | Strings / byte slices |
|------|---------|-----------------------|
| safe (default) | `varint` for `int`/`int16`+, `scalar` for `int8`/`uint8` | copying codecs |
| `ModeUnsafe` | `scalar` | zero-copy views |
| `ModeHybrid` | `scalar` | `[]byte` views, strings copy |

`GeneratorConfig.Stream` emits the stream twin instead of the buffer codecs.
Per-type and per-field options select numeric encodings, length codecs, time
units, validators and serializer names. The full option reference, interfaces,
versioned types, multi-package generation and troubleshooting live in
[gen/README.md](gen/README.md).

## 4. Packages

The root package holds the contract and the shared helpers. The codec packages
live under `pkg/`, and the RPC framework is the separate `rpc` package. Each one
has its own guide:

| Package | Guide | Role |
|---------|-------|------|
| `binco` | this section | contract, errors, validators, pointer maps |
| `pkg/varint` | [README](pkg/varint/README.md) | LEB128 / ZigZag numbers and lengths |
| `pkg/scalar` | [README](pkg/scalar/README.md) | fixed-width numbers and timestamps |
| `pkg/values` | [README](pkg/values/README.md) | bools, text, containers, pointers |
| `pkg/stream` | [README](pkg/stream/README.md) | the stream form of every codec |
| `rpc` | [README](rpc/README.md) | bidirectional RPC on binco streams |

### 4.1 binco

The root package defines the contract every codec implements:

```go
type Serializer[T any] interface {
	Marshal(t T, bs []byte) (n int)
	Unmarshal(bs []byte) (t T, n int, err error)
	Size(t T) (size int)
	Skip(bs []byte) (n int, err error)
}
```

`Marshal` writes into a caller-owned buffer and panics with
`binco.ErrBufferTooSmall` when it is short. `Unmarshal` consumes exactly the
value's bytes; `Size` is exact; `Skip` applies the same checks as `Unmarshal`
without building the value. `binco.Encode` and `binco.Decode` are the
allocating convenience wrappers, and `binco.DecodeExact` rejects trailing
bytes.

The root package also provides:

* `binco.Marshaller` (`MarshalBinco`/`SizeBinco`) for self-marshalling types;
* `binco.Validator[T]` and `binco.ValidatorFn[T]` for length and element checks;
* `binco.FixedWidthOf` for the bulk slice fast path;
* `binco.PointerMap` and `binco.ReversePointerMap` for pointer identity;
* `binco.NewSchemaSerializer` for an opt-in schema fingerprint envelope;
* the error values listed in [Error reference](#6-errors-and-limits).

### 4.2 varint

Variable-length numbers: LEB128, ZigZag for signed values and the positive-only
length family. Use it for ids, counters, lengths and most small numbers.

```go
bs := make([]byte, varint.Int.Size(100))
n := varint.Int.Marshal(100, bs)
v, n, err := varint.Int.Unmarshal(bs)
```

`Int`/`Uint` are 64-bit on every host; `PositiveInt` is the default container
length codec. The full codec list, canonical-encoding rules and the choice
between varint and fixed width are in
[pkg/varint/README.md](pkg/varint/README.md).

### 4.3 scalar

Fixed-width little-endian numbers and timestamps. It is the faster choice when
payload size is not the bottleneck, and it enables the bulk slice copy through
`binco.FixedWidth`.

```go
bs := make([]byte, scalar.Uint32.Size(7))
scalar.Uint32.Marshal(7, bs)
```

Timestamps have second, millisecond, microsecond and nanosecond units; the
`UTC` variants decode to `time.UTC`. See
[pkg/scalar/README.md](pkg/scalar/README.md).

### 4.4 values

`values` encodes bools, strings, byte slices, slices, maps, arrays and pointers,
and holds the config structs for the containers:

```go
type Payload struct {
	Name string
	Tags []string
}

serializer := values.NewSliceSerializer(values.String, &values.SliceConfig[string]{
	LenValidator: binco.ValidatorFn[int](func(n int) error {
		if n > 100 {
			return errors.New("too many tags")
		}
		return nil
	}),
})
```

Every constructor takes one config by pointer; nil selects the defaults.
`values.StringView` and `values.ByteSliceView` are the zero-copy variants:
their decoded value aliases the input buffer. `values.NewPointerSerializer`
with `values.WrapPointer` preserves shared pointers and cycles.

The API list, config fields, view rules, pointer wiring and validation rules
are in [pkg/values/README.md](pkg/values/README.md).

### 4.5 stream

The stream tree mirrors the buffer codecs for `io.Reader`/`io.Writer` with
identical bytes:

```go
type Serializer[T any] interface {
	Marshal(t T, w stream.Writer) (n int, err error)
	Unmarshal(r stream.Reader) (t T, n int, err error)
	Size(t T) (size int)
	Skip(r stream.Reader) (n int, err error)
}
```

`stream.Encode`/`Decode` are the convenience wrappers; `stream.NewEncoder` and
`stream.NewDecoder` own one buffer each for long-lived streams. Truncation is
`io.ErrUnexpectedEOF`, while a stream that ends before a value is `io.EOF`.

`pkg/stream/varint`, `pkg/stream/scalar` and `pkg/stream/values` are the
per-family twins. The stream values codecs copy strings and byte slices: a
stream cannot hand out a view of bytes it has not read. See
[pkg/stream/README.md](pkg/stream/README.md).

### 4.6 rpc

`rpc` is a bidirectional RPC framework whose request and response bodies are
binco stream values. Both sides can call, notify and stream; calls can be
synchronous, asynchronous or de-duplicated, and the writer can batch or use
`writev`.

```go
server := rpc.NewServer()
server.Handler.Handle("Echo", func(ctx *rpc.Request) {
	var v string
	if err := ctx.Bind(&v); err != nil {
		ctx.Error(err)
		return
	}
	ctx.Write("echo: " + v)
})
```

Bodies are raw `[]byte`/`string`/`error`, scalars and `time.Time`, or values
that implement `stream.Marshaller` and `rpc.Unmarshaler`. Generated serializers
are adapted with `rpc.NewMarshaler` and `rpc.NewUnmarshaler`. There is no
pluggable codec and no JSON or gob fallback.

Clients, servers, requests, streams, dedupe, client pools, logging, pooling and
the error table are documented in [rpc/README.md](rpc/README.md).

## 5. Getting started

### 5.1 A number

```go
package main

import (
	"fmt"

	"github.com/malivvan/binco/pkg/varint"
)

func main() {
	bs := make([]byte, varint.Int.Size(100))
	n := varint.Int.Marshal(100, bs)
	fmt.Println(n, bs) // 2 [200 1]

	v, n, err := varint.Int.Unmarshal(bs)
	if err != nil {
		panic(err)
	}
	fmt.Println(v, n) // 100 2

	n, err = varint.Int.Skip(bs)
	fmt.Println(n, err) // 2 <nil>
}
```

Output:

```text
2 [200 1]
100 2
2 <nil>
```

### 5.2 Where to go next

| Task | Guide |
|------|-------|
| Encode strings, byte slices, slices, maps or pointers | [pkg/values](pkg/values/README.md) |
| Choose a number encoding | [pkg/varint](pkg/varint/README.md), [pkg/scalar](pkg/scalar/README.md) |
| Stream values over a connection | [pkg/stream](pkg/stream/README.md) |
| Generate serializers for your types | [gen/README.md](gen/README.md) |
| Apply the generator with directives | [cmd/README.md](cmd/README.md) |
| Call a service over RPC | [rpc/README.md](rpc/README.md) |
| Look up the byte layout | [pkg/stream](pkg/stream/README.md#anatomy-of-a-payload) |
| Understand the limits of untrusted input | [Errors and limits](#6-errors-and-limits), [AGENTS.md](AGENTS.md) |

The package guides are the reference for their APIs; the RPC and CLI guides
cover the two larger applications of the format.

## 6. Errors and limits

| Error | Meaning |
|-------|---------|
| `binco.ErrTruncated` | the input ends inside a value |
| `binco.ErrBufferTooSmall` | `Marshal` would write past the buffer (panic) |
| `binco.ErrWrongSize` | a codec wrote fewer or more bytes than `Size` reported |
| `binco.ErrOverflow` | a varint exceeds its type or the host width |
| `binco.ErrNonCanonical` | a varint is not in its shortest form |
| `binco.ErrNegativeLength`, `binco.ErrTooLargeLength`, `binco.ErrWrongLength` | length rules |
| `binco.ErrWrongFormat` | an invalid flag byte or shape |
| `binco.ErrTooDeep` | nesting beyond `MaxDepth` or `MaxPointerDepth` |
| `binco.ErrPointerTypeMismatch` | an id defined by another type |
| `binco.ErrSchemaMismatch` | a schema fingerprint differs |
| `binco.ErrTrailingBytes` | `DecodeExact` found data after the value |
| `binco.ErrWrongArrayType` | `NewArraySerializer` got mismatched type parameters |
| `gen.ErrCodeGenFailed`, `gen.ErrNameCollision`, `gen.ErrNoSerializer` | generator failures |

Wrap errors with `%w`; never compare error strings. A decoder returns the error
from the nested codec unchanged. Stream codecs pass I/O errors through, except
the `io.EOF`/`io.ErrUnexpectedEOF` distinction.

Decoding untrusted input is bounded by what arrived:

* `binco.CheckLength`/`CheckLengthElem` reject a length larger than the
  remaining bytes before allocating.
* `binco.AllocHint` caps the initial allocation by the input size.
* `binco.MaxZeroSizeElements` caps containers of zero-byte elements.
* `binco.MaxDepth`/`MaxPointerDepth` bound recursion with `binco.ErrTooDeep`.
* `Skip` applies the same range checks as `Unmarshal`.
* Stream reads use `ReadFull`/`CopyN`/`ReadFixed`/`DiscardFixed`, which fail
  with `io.ErrNoProgress` instead of blocking forever.

`pkg/stream/safety_test.go` pins these rules. `make race`, `GOARCH=386 go test
./...` and the cross-compilation matrix cover the host-independence guarantees.

## 7. FAQ

**Does binco replace JSON everywhere?** No. It is a schema-driven binary format
for typed internal payloads. JSON, YAML and XML usually stay at external
boundaries; `binco -scan` reports candidates.

**Why is there no framing?** A payload is values only. A protocol that sends
several values decides its own length prefix or delimiter;
[pkg/stream](pkg/stream/README.md#framing) shows the usual length-prefixed
frame and the RPC package is a complete example.

**Are maps deterministic?** Not by default, because Go map order is not.
`values.NewSortedMapSerializer` sorts entries by encoded key bytes.

**Can an old reader ignore new fields?** Yes, if the new fields are appended and
the old reader simply stops before them. The schema fingerprint is the early
warning for every other change.

**Which API should I use, buffer or stream?** Use buffers for a value you hold
(message, file, cache entry) and streams for a flow you consume as it arrives
(connection, pipe, large file). The bytes are identical.

## 8. Working on binco

`AGENTS.md` is the maintainer guide: repository layout, commands, architecture,
generator pipeline, testing, style, CI and the release checklist.

Before finishing a change, run:

```bash
gofmt -l .
go vet ./...
go test ./...
go test -race ./...
GOARCH=386 go test ./...
golangci-lint run --build-tags=fuzz
make doc-check examples cross-quick deps-check
```

## License

MIT. See [LICENSE](LICENSE). The RPC framework is derived from
[arpc](https://github.com/lesismal/arpc) by lesismal.
