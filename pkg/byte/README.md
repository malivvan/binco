# byte

Codecs for the byte-slice format: `Varint`, `Scalar` and `Values` are groups
inside one package, alongside the container and pointer constructors. Import it
under an alias because the package name is the predeclared `byte` type:

```go
import pkgbyte "github.com/malivvan/binco/pkg/byte"
```

The wire twin in `pkg/wire/codec` emits the same bytes one at a time.

## Varint

Variable-length numbers for [binco](../../README.md): LEB128, ZigZag for signed
values and a positive-only family for lengths and counts.

```go
import pkgbyte "github.com/malivvan/binco/pkg/byte"
```

## Codecs

```go
pkgbyte.Varint.Byte

pkgbyte.Varint.Uint8, pkgbyte.Varint.Uint16, pkgbyte.Varint.Uint32, pkgbyte.Varint.Uint64, pkgbyte.Varint.Uint
pkgbyte.Varint.Int8,  pkgbyte.Varint.Int16,  pkgbyte.Varint.Int32,  pkgbyte.Varint.Int64,  pkgbyte.Varint.Int

pkgbyte.Varint.PositiveInt8, pkgbyte.Varint.PositiveInt16, pkgbyte.Varint.PositiveInt32,
pkgbyte.Varint.PositiveInt64, pkgbyte.Varint.PositiveInt

pkgbyte.Varint.Float32, pkgbyte.Varint.Float64

pkgbyte.EncodeZigZag[T binco.Signed](t T) T
pkgbyte.DecodeZigZag[T binco.Unsigned](t T) T
```

* `Uint*` and `Int*` are the general-purpose numbers. Signed values use ZigZag
  first, so `-1` becomes 1 and small negatives stay short.
* `PositiveInt*` writes a plain unsigned LEB128 value and rejects negatives. It is
  the default length codec of every container.
* `Int` and `Uint` use a 64-bit encoding on every host. A value the host cannot
  hold decodes to `binco.ErrOverflow`, and tests must not assume the host width.
* `Float32` and `Float64` are the variable-length floats; use `pkg/byte` when
  a fixed size is preferable.

Only canonical (shortest) encodings are accepted: a longer form decodes to
`binco.ErrNonCanonical`. A value that ends inside the varint returns
`binco.ErrTruncated`, and `Skip` applies the same checks as `Unmarshal`.

## Example

```go
bs := make([]byte, pkgbyte.Varint.Int.Size(100))
n := pkgbyte.Varint.Int.Marshal(100, bs) // 2 bytes
v, n, err := pkgbyte.Varint.Int.Unmarshal(bs)
```

`Size` is exact, `Marshal` writes into a caller-owned buffer and panics with
`binco.ErrBufferTooSmall` when the buffer is short.

## Choosing

* `varint` for ids, counters, lengths and most small numbers.
* `pkg/byte` for fixed-size records, random access and speed.
* Both emit the same bytes within their own family; switching between a varint
  and a scalar codec for the same field changes the format.

The byte layout is specified in
[Varint](../wire/README.md#varint) in the wire format guide. A first
end-to-end example is in the main README's
[quick start](../../README.md#12-a-number).

## Wire twin

`github.com/malivvan/binco/pkg/wire/codec` mirrors every codec for
`io.Reader`/`io.Writer` and produces identical bytes. See
[its README](../wire/codec/README.md).

## Scalar

Fixed-width numbers and timestamps for [binco](../../README.md), written
little-endian on every host.

```go
import pkgbyte "github.com/malivvan/binco/pkg/byte"
```

## Codecs

```go
pkgbyte.Scalar.Byte

pkgbyte.Scalar.Uint8, pkgbyte.Scalar.Uint16, pkgbyte.Scalar.Uint32, pkgbyte.Scalar.Uint64, pkgbyte.Scalar.Uint
pkgbyte.Scalar.Int8,  pkgbyte.Scalar.Int16,  pkgbyte.Scalar.Int32,  pkgbyte.Scalar.Int64,  pkgbyte.Scalar.Int
pkgbyte.Scalar.Float32, pkgbyte.Scalar.Float64
pkgbyte.Scalar.Complex64, pkgbyte.Scalar.Complex128

pkgbyte.Scalar.TimeUnix, pkgbyte.Scalar.TimeUnixMilli, pkgbyte.Scalar.TimeUnixMicro, pkgbyte.Scalar.TimeUnixNano
pkgbyte.Scalar.TimeUnixUTC, pkgbyte.Scalar.TimeUnixMilliUTC, pkgbyte.Scalar.TimeUnixMicroUTC, pkgbyte.Scalar.TimeUnixNanoUTC

pkgbyte.SkipInteger8, pkgbyte.SkipInteger16, pkgbyte.SkipInteger32, pkgbyte.SkipInteger64
```

Every value occupies the width of its Go type: one byte for the 8-bit types,
two for the 16-bit types, four for the 32-bit types and eight for the 64-bit
types. `int` and `uint` are always eight bytes, whatever the host word size is,
so a payload written on one architecture reads back on another.

Fixed-width decoding needs no bit assembly and no length prefix, which makes it
the faster choice when payload size is not the bottleneck. It also lets the
slice codecs copy a whole `[]T` in one step: the codecs implement
`binco.FixedWidth`, and `binco.FixedWidthOf` decides whether the bulk path is
safe on the current host.

## Time

Times are Unix timestamps in the selected unit. The `UTC` variants decode to
`time.UTC`; the other variants use `time.Unix`, which returns local time when
`time.Local` is not UTC. Prefer a `UTC` codec for wire data unless the local
zone is the contract.

| Codec | Unit |
|-------|------|
| `TimeUnix`, `TimeUnixUTC` | seconds |
| `TimeUnixMilli`, `TimeUnixMilliUTC` | milliseconds |
| `TimeUnixMicro`, `TimeUnixMicroUTC` | microseconds |
| `TimeUnixNano`, `TimeUnixNanoUTC` | nanoseconds |

## Choosing

* `scalar` for fixed-layout records, random access and large numbers.
* `pkg/byte` for small or medium values and compact lengths.
* Both write little-endian bytes; changing the family of a field changes the
  format.

The byte layout is specified in
[Fixed width](../wire/README.md#fixed-width) and
[Time](../wire/README.md#time) in the wire format guide.

## Wire twin

`github.com/malivvan/binco/pkg/wire/codec` mirrors every codec for
`io.Reader`/`io.Writer`, including the `SkipInteger*` helpers. See
[its README](../wire/codec/README.md).

## Values

Containers, text and pointers for [binco](../../README.md): bools, strings, byte
slices, slices, maps, arrays and pointer identity.

```go
import pkgbyte "github.com/malivvan/binco/pkg/byte"
```

## Codecs

```go
pkgbyte.Values.Bool

pkgbyte.Values.String, pkgbyte.Values.StringView
pkgbyte.Values.ByteSlice, pkgbyte.Values.ByteSliceView

pkgbyte.NewStringSerializer(conf *pkgbyte.StringConfig)       // string
pkgbyte.NewStringViewSerializer(conf *pkgbyte.StringConfig)   // string, aliasing
pkgbyte.NewByteSliceSerializer(conf *pkgbyte.BytesConfig)     // []byte
pkgbyte.NewByteSliceViewSerializer(conf *pkgbyte.BytesConfig) // []byte, aliasing

pkgbyte.NewPtrSerializer[T any](base binco.Serializer[T])              // *T by value
pkgbyte.NewPointerSerializer[T any](ptrMap *binco.PointerMap,
	rev *binco.ReversePointerMap, base binco.Serializer[T])            // *T by identity
pkgbyte.WrapPointer[T any](ptrMap *binco.PointerMap,
	rev *binco.ReversePointerMap, base binco.Serializer[T])            // resets the maps

pkgbyte.NewSliceSerializer[T any](elem binco.Serializer[T], conf *pkgbyte.SliceConfig[T])
pkgbyte.NewMapSerializer[T comparable, V any](key binco.Serializer[T],
	val binco.Serializer[V], conf *pkgbyte.MapConfig[T, V])
pkgbyte.NewSortedMapSerializer[T comparable, V any](key binco.Serializer[T],
	val binco.Serializer[V], conf *pkgbyte.MapConfig[T, V])
pkgbyte.NewArraySerializer[T, V any](elem binco.Serializer[V], conf *pkgbyte.ArrayConfig[V])
```

Lengths default to `pkgbyte.Varint.PositiveInt`. Every constructor takes a pointer to
the one config written for it; a nil config selects every default and a nil
field keeps the default, so there is one way to build a codec.

| Config | Fields |
|--------|--------|
| `StringConfig` | `LenSerializer`, `LenValidator` |
| `BytesConfig` | `LenSerializer`, `LenValidator` |
| `SliceConfig[T]` | `LenSerializer`, `LenValidator`, `ElemValidator` |
| `ArrayConfig[T]` | `LenSerializer`, `ElemValidator` |
| `MapConfig[T, V]` | `LenSerializer`, `LenValidator`, `KeyValidator`, `ValueValidator` |

Validators run on the reader as soon as the length, key or element they describe
has been decoded, so a hostile length is rejected before it drives an allocation.
`Skip` never calls a validator.

## Strings and byte slices

`pkgbyte.Values.String` and `pkgbyte.Values.ByteSlice` copy the value while decoding. The view
variants emit the same bytes but return a value that aliases the input buffer:

```go
s, n, err := pkgbyte.Values.StringView.Unmarshal(bs)   // s aliases bs
b, n, err := pkgbyte.Values.ByteSliceView.Unmarshal(bs)
```

A decoded view is valid only while the buffer is, and the buffer must not be
modified. Copy it (`strings.Clone`, `bytes.Clone`, or the copying codec) when it
must outlive the payload. A small string keeps the whole buffer alive.

The wire tree has no view codec: a wire cannot hand out bytes it has not
read, so `pkg/wire/codec` always copies.

## Arrays

`pkgbyte.NewArraySerializer[T, V]` encodes an array as its length followed by its
elements, exactly like a slice:

```go
files := pkgbyte.NewArraySerializer[[3]int, int](pkgbyte.Varint.Int, nil)
```

The declared length is checked before any element is read, so a payload of
another length is `binco.ErrWrongLength`. The constructor verifies with
reflection that the two type parameters describe an array of the element type and
panics with `binco.ErrWrongArrayType` if they do not.

## Maps

A map is a length followed by key/value pairs. Entry order is not deterministic
on encode; use `pkgbyte.NewSortedMapSerializer` when the bytes must be
reproducible. A key must be comparable at run time as well as in the type: an
interface key that decodes to a non-comparable value (a struct holding a slice,
for example) panics in the map assignment. The generator rejects `map[any]T` for
this reason.

## Pointers and identity

`pkgbyte.NewPtrSerializer` writes a pointer by value: two fields pointing at the
same value store it twice, and cycles cannot be represented.
`pkgbyte.NewPointerSerializer` writes the pointed-to data once and refers to it by
id afterwards, so shared references and cycles survive the round trip:

```go
ptrMap, revPointerMap := binco.NewPointerMap(), binco.NewReversePointerMap()

ptrCodec := pkgbyte.NewPointerSerializer(ptrMap, revPointerMap, baseCodec) // *Base
wrapped := pkgbyte.WrapPointer(ptrMap, revPointerMap, anyCodec)            // per-call reset
```

Wiring rules:

1. Every pointer codec of one value shares the same pair of maps.
2. Wrap the outermost codec with `pkgbyte.WrapPointer`, which clears both maps
   around every operation, including `Size` (which assigns ids). Calling `Size`
   or `Marshal` on an inner codec directly leaves ids behind and breaks the
   size contract.
3. A wrapped codec is stateful and not safe for concurrent use; give each
   goroutine its own maps.

An id is stored with the type it was decoded as, and the encoder keys its table
by `(address, type)`. Two pointers that share an address (a struct and its first
field, or zero-size values) therefore get different ids, and a reference read as
a different type fails with `binco.ErrPointerTypeMismatch`. Recursive references
stop at `binco.MaxDepth` with `binco.ErrTooDeep`.

## Building blocks

Hand-written codecs can use the same steps:

```go
pkgbyte.MarshalString, pkgbyte.SizeString, pkgbyte.SkipString
pkgbyte.MarshalByteSlice, pkgbyte.SizeByteSlice, pkgbyte.SkipByteSlice
pkgbyte.MarshalSlice, pkgbyte.UnmarshalSlice, pkgbyte.SizeSlice, pkgbyte.SkipSlice
pkgbyte.UnmarshalSliceValidated
pkgbyte.SkipBool
```

Containers grow as elements arrive instead of allocating the declared length up
front. A container of zero-byte elements is capped by
`binco.MaxZeroSizeElements` (`binco.ErrTooLargeLength`).

## Guides

The byte layout is described in the wire format guide:
[strings and byte slices](../wire/README.md#strings-and-byte-slices),
[slices and arrays](../wire/README.md#slices-and-arrays),
[maps](../wire/README.md#maps) and
[pointers](../wire/README.md#pointers). A first end-to-end example is in the
main README's [quick start](../../README.md#12-a-number).

## Wire twin

`github.com/malivvan/binco/pkg/wire/codec` mirrors these codecs for
`io.Reader`/`io.Writer` and copies strings and byte slices. See
[its README](../wire/codec/README.md).
