# binco [![Go Reference](https://pkg.go.dev/badge/github.com/malivvan/binco.svg)](https://pkg.go.dev/github.com/malivvan/binco) [![Release](https://img.shields.io/github/v/release/malivvan/binco.svg?sort=semver)](https://github.com/malivvan/binco/releases/latest) [![CI](https://github.com/malivvan/binco/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/malivvan/binco/actions/workflows/ci.yml) [![codecov](https://codecov.io/gh/malivvan/binco/branch/master/graph/badge.svg)](https://codecov.io/gh/malivvan/binco) [![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

`binco` is a binary serialization toolkit for Go: codecs for every built-in
type, a zero-copy fast path, pointer identity for graphs, a wire API, and a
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

The guide starts with the core package and a first example, then the
[command](#2-command), the [generator](#3-generate), the
[codec packages](#4-packages) and the [RPC framework](#5-rpc). Each large
package has its own guide next to its code; this README is the overview and the
entry point.

## Contents

* [1. General](#1-general)
  * [1.1 The codec contract](#11-the-codec-contract)
  * [1.2 A number](#12-a-number)
  * [1.3 Where to go next](#13-where-to-go-next)
* [2. Command](#2-command)
  * [2.1 Install and run](#21-install-and-run)
  * [2.2 Directives and flags](#22-directives-and-flags)
  * [2.3 Read-only modes](#23-read-only-modes)
* [3. Generate](#3-generate)
  * [3.1 Generator setup](#31-generator-setup)
  * [3.2 Generated code](#32-generated-code)
  * [3.3 Modes and options](#33-modes-and-options)
* [4. Packages](#4-packages)
  * [4.1 Varint](#41-varint)
  * [4.2 Scalar](#42-scalar)
  * [4.3 Values](#43-values)
  * [4.4 wire](#44-wire)
* [5. RPC](#5-rpc)
* [6. Errors](#6-errors)

## 1. General

`binco` is a binary serialization toolkit for Go. The `binco` package at the
module root defines the contract every codec implements and the helpers they
share, the packages under `pkg/` implement it, and the generator writes the
same contract for your own types. It needs Go 1.27.3 or newer and no other
module: `go.mod` names no dependency, there is no `vendor/`, and
`GOPROXY=off go build ./...` succeeds - `make deps-check` enforces it.

```bash
go get github.com/malivvan/binco@latest
```

```go
import (
	"github.com/malivvan/binco"                       // contract, errors, helpers
	bscalar "github.com/malivvan/binco/pkg/byte/scalar" // fixed-width numbers and time
	bvalues "github.com/malivvan/binco/pkg/byte/values" // bools, text, containers, pointers
	bvarint "github.com/malivvan/binco/pkg/byte/varint" // variable-length numbers
	"github.com/malivvan/binco/pkg/wire"              // wire API
)

import "github.com/malivvan/binco/rpc"       // bidirectional RPC
```

The wire format is frozen per major series. Release notes are on
[GitHub](https://github.com/malivvan/binco/releases).

### 1.1 The codec contract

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
* `binco.NewSchemaSerializer` for an opt-in schema hash envelope;
* the error values listed in [Errors](#6-errors).

### 1.2 A number

```go
package main

import (
	"fmt"

	bvarint "github.com/malivvan/binco/pkg/byte/varint"
)

func main() {
	bs := make([]byte, bvarint.Int.Size(100))
	n := bvarint.Int.Marshal(100, bs)
	fmt.Println(n, bs) // 2 [200 1]

	v, n, err := bvarint.Int.Unmarshal(bs)
	if err != nil {
		panic(err)
	}
	fmt.Println(v, n) // 100 2

	n, err = bvarint.Int.Skip(bs)
	fmt.Println(n, err) // 2 <nil>
}
```

Output:

```text
2 [200 1]
100 2
2 <nil>
```

### 1.3 Where to go next

| Task | Guide |
|------|-------|
| Encode strings, byte slices, slices, maps or pointers | [pkg/byte](pkg/byte/README.md) |
| Choose a number encoding | [pkg/byte](pkg/byte/README.md) |
| Wire values over a connection | [pkg/wire](pkg/wire/README.md) |
| Generate serializers for your types | [gen/README.md](gen/README.md) |
| Apply the generator with directives | [cmd/README.md](cmd/README.md) |
| Call a service over RPC | [rpc/README.md](rpc/README.md) |
| Look up the byte layout | [pkg/wire](pkg/wire/README.md#anatomy-of-a-payload) |
| Understand the limits of untrusted input | [Errors](#6-errors), [AGENTS.md](AGENTS.md) |

The package guides are the reference for their APIs; the RPC and CLI guides
cover the two larger applications of the format.

## 2. Command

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
[Generate](#3-generate).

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

## 3. Generate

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

`gen` supports structs, defined types, containers, pointers and generics. The complete setup, including the multi-file
layout and the generated code, is in
[gen/README.md](gen/README.md#getting-started).

### 3.2 Generated code

For a type `Person`, `//binco:byte` writes `PersonByteCodec` and `//binco:wire`
writes `PersonWireCodec`, each a serializer with `Marshal`, `Unmarshal`, `Size`
and `Skip`. The flags are independent, so a type may carry both. `//binco:hash`
adds the `PersonHash` constant, which captures the field names and types in
declaration order. `//binco:string` adds a `String() string` method that prints
a struct as `Type{Field: value, ...}` and a defined type as `Type(value)`.

The generated codecs are ordinary Go source with no reflection and no run-time
type lookups; the optional `String` method formats the value with `fmt`.
`go generate` is the normal way to refresh it; `binco -check` is the
CI-friendly way to detect a stale file.

### 3.3 Modes and options

| Mode | Numbers | Strings / byte slices |
|------|---------|-----------------------|
| safe (default) | `varint` for `int`/`int16`+, `scalar` for `int8`/`uint8` | copying codecs |
| `ModeUnsafe` | `scalar` | zero-copy views |
| `ModeHybrid` | `scalar` | `[]byte` views, strings copy |

`GeneratorConfig.Byte` and `GeneratorConfig.Wire` select the byte and wire
codecs; setting both emits both, `GeneratorConfig.Hash` adds the schema
constant, and `GeneratorConfig.String` adds the `String() string` method.
`ModeUnsafe` and `ModeHybrid` apply to the byte codecs. Per-type and
per-field options select numeric encodings, length codecs, time units,
validators and serializer names. The full option reference, generics, multi-package generation and
troubleshooting live in
[gen/README.md](gen/README.md).

## 4. Packages

The codec packages live under `pkg/`, and each one has its own guide:

| Package | Guide | Role |
|---------|-------|------|
| `pkg/byte/varint` | [README](pkg/byte/README.md) | LEB128 / ZigZag numbers and lengths |
| `pkg/byte/scalar` | [README](pkg/byte/README.md) | fixed-width numbers and timestamps |
| `pkg/byte/values` | [README](pkg/byte/README.md) | bools, text, containers, pointers |
| `pkg/wire` | [README](pkg/wire/README.md) | the wire API and helpers |
| `pkg/wire/codec` | [README](pkg/wire/codec/README.md) | the wire form of every codec |

### 4.1 Varint

The `pkg/byte/varint` package holds the variable-length numbers: LEB128, ZigZag for signed
values and the positive-only length family. Use it for ids, counters, lengths
and most small numbers.

```go
bs := make([]byte, bvarint.Int.Size(100))
n := bvarint.Int.Marshal(100, bs)
v, n, err := bvarint.Int.Unmarshal(bs)
```

`Int`/`Uint` are 64-bit on every host; `PositiveInt` is the default container
length codec. The full codec list, canonical-encoding rules and the choice
between varint and fixed width are in
[pkg/byte/README.md](pkg/byte/README.md).

### 4.2 Scalar

The `pkg/byte/scalar` package holds fixed-width little-endian numbers and timestamps. It is the faster choice when
payload size is not the bottleneck, and it enables the bulk slice copy through
`binco.FixedWidth`.

```go
bs := make([]byte, bscalar.Uint32.Size(7))
bscalar.Uint32.Marshal(7, bs)
```

Timestamps have second, millisecond, microsecond and nanosecond units; the
`UTC` variants decode to `time.UTC`. See
[pkg/byte/README.md](pkg/byte/README.md).

### 4.3 Values

The `pkg/byte/values` package encodes bools, strings and byte slices; its
constructors handle slices, maps, arrays and pointers, and hold their config
structs:

```go
type Payload struct {
	Name string
	Tags []string
}

serializer := bvalues.NewSliceSerializer(bvalues.String, &bvalues.SliceConfig[string]{
	LenValidator: binco.ValidatorFn[int](func(n int) error {
		if n > 100 {
			return errors.New("too many tags")
		}
		return nil
	}),
})
```

Every constructor takes one config by pointer; nil selects the defaults.
`bvalues.StringView` and `bvalues.ByteSliceView` are the zero-copy variants:
their decoded value aliases the input buffer. `bvalues.NewPointerSerializer`
with `bvalues.WrapPointer` preserves shared pointers and cycles.

The API list, config fields, view rules, pointer wiring and validation rules
are in [pkg/byte/README.md](pkg/byte/README.md).

### 4.4 wire

The wire tree mirrors the buffer codecs for `io.Reader`/`io.Writer` with
identical bytes:

```go
type Serializer[T any] interface {
	Marshal(t T, w wire.Writer) (n int, err error)
	Unmarshal(r wire.Reader) (t T, n int, err error)
	Size(t T) (size int)
	Skip(r wire.Reader) (n int, err error)
}
```

`wire.Encode`/`Decode` are the convenience wrappers; `wire.NewEncoder` and
`wire.NewDecoder` own one buffer each for long-lived wires. Truncation is
`io.ErrUnexpectedEOF`, while a wire that ends before a value is `io.EOF`.

`pkg/wire/codec` is the wire twin of the byte tree, with the same `varint`,
`scalar` and `values` subpackages. The wire values codecs copy strings and byte slices: a
wire cannot hand out a view of bytes it has not read. See
[pkg/wire/README.md](pkg/wire/README.md).

## 5. RPC

`rpc` is a bidirectional RPC framework whose request and response bodies are
binco wire values. Both sides can call, notify and wire; calls can be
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
that implement `wire.Marshaller` and `rpc.Unmarshaler`. Generated serializers
are adapted with `rpc.NewMarshaler` and `rpc.NewUnmarshaler`. There is no
pluggable codec and no JSON or gob fallback.

Clients, servers, requests, wires, dedupe, client pools, logging, pooling and
the error table are documented in [rpc/README.md](rpc/README.md).

## 6. Errors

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
| `binco.ErrSchemaMismatch` | a schema hash differs |
| `binco.ErrTrailingBytes` | `DecodeExact` found data after the value |
| `binco.ErrWrongArrayType` | `NewArraySerializer` got mismatched type parameters |
| `gen.ErrCodeGenFailed`, `gen.ErrNameCollision`, `gen.ErrNoSerializer` | generator failures |

Wrap errors with `%w`; never compare error strings. A decoder returns the error
from the nested codec unchanged. Wire codecs pass I/O errors through, except
the `io.EOF`/`io.ErrUnexpectedEOF` distinction.

Decoding untrusted input is bounded by what arrived:

* `binco.CheckLength`/`CheckLengthElem` reject a length larger than the
  remaining bytes before allocating.
* `binco.AllocHint` caps the initial allocation by the input size.
* `binco.MaxZeroSizeElements` caps containers of zero-byte elements.
* `binco.MaxDepth`/`MaxPointerDepth` bound recursion with `binco.ErrTooDeep`.
* `Skip` applies the same range checks as `Unmarshal`.
* Wire reads use `ReadFull`/`CopyN`/`ReadFixed`/`DiscardFixed`, which fail
  with `io.ErrNoProgress` instead of blocking forever.

`pkg/wire/safety_test.go` pins these rules. `make race`, `GOARCH=386 go test
./...` and the cross-compilation matrix cover the host-independence guarantees.

## License

MIT. See [LICENSE](LICENSE). The RPC framework is derived from
[arpc](https://github.com/lesismal/arpc) by lesismal.
