# values

Containers, text and pointers for [binco](../README.md): bools, strings, byte
slices, slices, maps, arrays and pointer identity.

```go
import "github.com/malivvan/binco/pkg/values"
```

## Codecs

```go
values.Bool

values.String, values.StringView
values.ByteSlice, values.ByteSliceView

values.NewStringSerializer(conf *values.StringConfig)       // string
values.NewStringViewSerializer(conf *values.StringConfig)   // string, aliasing
values.NewByteSliceSerializer(conf *values.BytesConfig)     // []byte
values.NewByteSliceViewSerializer(conf *values.BytesConfig) // []byte, aliasing

values.NewPtrSerializer[T any](base binco.Serializer[T])              // *T by value
values.NewPointerSerializer[T any](ptrMap *binco.PointerMap,
	rev *binco.ReversePointerMap, base binco.Serializer[T])            // *T by identity
values.WrapPointer[T any](ptrMap *binco.PointerMap,
	rev *binco.ReversePointerMap, base binco.Serializer[T])            // resets the maps

values.NewSliceSerializer[T any](elem binco.Serializer[T], conf *values.SliceConfig[T])
values.NewMapSerializer[T comparable, V any](key binco.Serializer[T],
	val binco.Serializer[V], conf *values.MapConfig[T, V])
values.NewSortedMapSerializer[T comparable, V any](key binco.Serializer[T],
	val binco.Serializer[V], conf *values.MapConfig[T, V])
values.NewArraySerializer[T, V any](elem binco.Serializer[V], conf *values.ArrayConfig[V])
```

Lengths default to `varint.PositiveInt`. Every constructor takes a pointer to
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

`values.String` and `values.ByteSlice` copy the value while decoding. The view
variants emit the same bytes but return a value that aliases the input buffer:

```go
s, n, err := values.StringView.Unmarshal(bs)   // s aliases bs
b, n, err := values.ByteSliceView.Unmarshal(bs)
```

A decoded view is valid only while the buffer is, and the buffer must not be
modified. Copy it (`strings.Clone`, `bytes.Clone`, or the copying codec) when it
must outlive the payload. A small string keeps the whole buffer alive.

The stream tree has no view codec: a stream cannot hand out bytes it has not
read, so `pkg/stream/values` always copies.

## Arrays

`values.NewArraySerializer[T, V]` encodes an array as its length followed by its
elements, exactly like a slice:

```go
files := values.NewArraySerializer[[3]int, int](varint.Int, nil)
```

The declared length is checked before any element is read, so a payload of
another length is `binco.ErrWrongLength`. The constructor verifies with
reflection that the two type parameters describe an array of the element type and
panics with `binco.ErrWrongArrayType` if they do not.

## Maps

A map is a length followed by key/value pairs. Entry order is not deterministic
on encode; use `values.NewSortedMapSerializer` when the bytes must be
reproducible. A key must be comparable at run time as well as in the type: an
interface key that decodes to a non-comparable value (a struct holding a slice,
for example) panics in the map assignment. The generator rejects `map[any]T` for
this reason.

## Pointers and identity

`values.NewPtrSerializer` writes a pointer by value: two fields pointing at the
same value store it twice, and cycles cannot be represented.
`values.NewPointerSerializer` writes the pointed-to data once and refers to it by
id afterwards, so shared references and cycles survive the round trip:

```go
ptrMap, revPointerMap := binco.NewPointerMap(), binco.NewReversePointerMap()

ptrCodec := values.NewPointerSerializer(ptrMap, revPointerMap, baseCodec) // *Base
wrapped := values.WrapPointer(ptrMap, revPointerMap, anyCodec)            // per-call reset
```

Wiring rules:

1. Every pointer codec of one value shares the same pair of maps.
2. Wrap the outermost codec with `values.WrapPointer`, which clears both maps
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
values.MarshalString, values.SizeString, values.SkipString
values.MarshalByteSlice, values.SizeByteSlice, values.SkipByteSlice
values.MarshalSlice, values.UnmarshalSlice, values.SizeSlice, values.SkipSlice
values.UnmarshalSliceValidated
values.SkipBool
```

Containers grow as elements arrive instead of allocating the declared length up
front. A container of zero-byte elements is capped by
`binco.MaxZeroSizeElements` (`binco.ErrTooLargeLength`).

## Guides

The byte layout is described in the stream format guide:
[strings and byte slices](../stream/README.md#strings-and-byte-slices),
[slices and arrays](../stream/README.md#slices-and-arrays),
[maps](../stream/README.md#maps) and
[pointers](../stream/README.md#pointers). A first end-to-end example is in the
main README's [quick start](../../README.md#5-getting-started).

## Stream twin

`github.com/malivvan/binco/pkg/stream/values` mirrors these codecs for
`io.Reader`/`io.Writer` and copies strings and byte slices. See
[its README](../stream/values/README.md).
