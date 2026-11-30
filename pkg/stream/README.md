# stream

The stream form of every [binco](../../README.md) codec, and the reference for
the bytes both APIs write. A stream codec reads from an `io.Reader` and writes
to an `io.Writer`, so a value never has to be held in memory as a whole. The
bytes are identical to the buffer API.

```go
import "github.com/malivvan/binco/pkg/stream"
```

## Interfaces

```go
type Writer interface { io.ByteWriter; io.Writer; io.StringWriter }
type Reader interface { io.ByteReader; io.Reader }

type Serializer[T any] interface {
	Marshal(t T, w Writer) (n int, err error)
	Unmarshal(r Reader) (t T, n int, err error)
	Size(t T) (size int)
	Skip(r Reader) (n int, err error)
}
```

`*bufio.Writer`, `*bytes.Buffer` and `*strings.Builder` satisfy `Writer`;
`*bufio.Reader` and `*bytes.Reader` satisfy `Reader`. For any other stream use
the adapters:

```go
w := stream.NewWriter(conn) // one byte at a time through Write
r := stream.NewReader(conn) // never reads past the bytes it was asked for
```

The adapters are correct but slow; prefer `bufio` at the call site.

## Encoding and decoding

```go
n, err := stream.Encode(svalues.String, w, "hello")
v, n, err := stream.Decode(svalues.String, r)
```

`Encode` buffers through a pooled `bufio.Writer` when the destination cannot
write bytes directly. `Decode` never buffers a reader it cannot read one byte
from, because it cannot know whether the caller still needs the bytes it would
read ahead.

For a long-lived stream, keep one buffer:

```go
enc := stream.NewEncoder(w)
dec := stream.NewDecoder(r)

n, err = stream.EncodeTo(enc, svalues.String, "hello")
v, n, err = stream.DecodeFrom(dec, svalues.String)
```

`NewEncoder`/`NewDecoder` own one `bufio.Writer`/`bufio.Reader` each and are the
fast path when the codec is the only consumer of the stream.

`stream.Marshal` writes a value that implements `Marshaller`:

```go
type Marshaller interface {
	MarshalBinco(w Writer) (n int, err error)
	SizeBinco() (size int)
}
```

## EOF and truncation

A stream that ends before the first byte of a value returns `io.EOF`; a value
that starts and does not finish returns `io.ErrUnexpectedEOF`. The two are
distinguishable, so a clean shutdown is not mistaken for corrupt input.

The bounded reads every stream codec uses preserve that distinction:

| Helper | Reads |
|--------|-------|
| `stream.ReadFull` | exactly `len(buf)` bytes |
| `stream.CopyN` | exactly `n` bytes into a writer |
| `stream.ReadFixed` | a length-prefixed body |
| `stream.DiscardFixed` | skips one length-prefixed body |

All four fail with `io.ErrNoProgress` when a reader keeps returning `(0, nil)`,
so a stuck reader cannot block a decoder forever. Lengths never become an
upfront allocation: blobs grow with the bytes that arrive.

## Schema envelope

```go
typed := stream.NewSchemaSerializer(OrderSchemaFingerprint, OrderStreamBinco)
```

It writes the 64-character hexadecimal fingerprint before the payload and returns
`binco.ErrSchemaMismatch` when a decode sees a different one. The buffer twin is
`binco.NewSchemaSerializer`; both add no bytes to a codec without the envelope.

## Slice writer

`stream.NewSliceWriter(bs)` adapts a `[]byte` to a `Writer`. The result reports
`binco.ErrBufferTooSmall` when the backing slice is too short, which is useful
for testing a stream codec without a connection.

## Anatomy of a payload

The format is schema-driven: a payload carries values only. There are no field
names, type tags, alignment padding or overall header. A struct is its fields in
declaration order; a container is a length followed by its elements. The
receiver's code supplies the schema.

The buffer and stream trees emit the same bytes. A buffer codec knows the whole
input and can size the output in advance; a stream codec works with what has
arrived. Neither adds framing of its own.

## Varint

Unsigned values use LEB128: seven bits per byte, with the high bit set on every
byte except the last. Signed values are ZigZag-mapped first, so `0, -1, 1, -2, 2`
become `0, 1, 2, 3, 4`. The positive family writes a plain unsigned LEB128 and
rejects negative values; it is the default codec for every length.

`Int` and `Uint` are encoded as 64-bit values on every host, so a payload
written on a 32-bit machine reads back unchanged. A value that does not fit the
target type returns `binco.ErrOverflow`.

Only the shortest encoding is accepted: an overlong varint returns
`binco.ErrNonCanonical`. A value that ends in the middle of a varint returns
`binco.ErrTruncated` on the buffer side and `io.ErrUnexpectedEOF` on the stream
side. `Skip` applies the same checks as `Unmarshal`.

The full codec list and the choice between varint and fixed width are in
[pkg/varint](../varint/README.md).

## Fixed width

Fixed-width values are little-endian and occupy exactly the width of their Go
type: one byte for `int8`/`uint8`/`byte`, two for the 16-bit types, four for the
32-bit types and eight for the 64-bit types. `int` and `uint` are always eight
bytes, whatever the host word size is. Floats use the IEEE-754 bit pattern; a
complex value is its real and imaginary parts.

The fixed-width codecs implement `binco.FixedWidth`, which lets the slice codecs
copy a whole `[]T` when the host is little-endian and the widths agree. This is
the bulk path; it produces exactly the same bytes as the element loop.

Time values are described in [Time](#time); the codec list is in
[pkg/scalar](../scalar/README.md).

## Strings and byte slices

A string or byte slice is a positive length followed by that many bytes. `nil`
and empty values encode identically and decode to an empty value. The copying
codecs and the zero-copy view codecs emit the same bytes; only decoding differs:

* `values.String` and `values.ByteSlice` copy;
* `values.StringView` and `values.ByteSliceView` alias the input buffer.

A decoded view is valid only while the buffer is, and the buffer must not be
modified. There is no view codec in the stream tree: a stream cannot hand out a
view of bytes it has not read, so `pkg/stream/values` always copies. See
[pkg/values](../values/README.md).

## Slices and arrays

A slice is a length followed by its elements. The length defaults to
`varint.PositiveInt`; a config may replace it with a fixed-width length codec.
An array uses the same layout, but its type fixes the element count: a payload
with another count is `binco.ErrWrongLength`, never a reinterpretation.

Containers grow as their elements arrive instead of allocating the declared
length up front. A container of zero-byte elements is capped by
`binco.MaxZeroSizeElements`; going over it is `binco.ErrTooLargeLength`.

`values.NewArraySerializer` checks with reflection that its type parameters
describe an array of the element type and panics with `binco.ErrWrongArrayType`
otherwise. A slice of fixed-width scalars takes the bulk path described in
[Fixed width](#fixed-width).

## Maps

A map is a length followed by key/value pairs. Map iteration order is not
deterministic on encode, so two encodings of the same Go map may differ.
`values.NewSortedMapSerializer` sorts entries by their encoded key bytes when
reproducible output is required (signatures, content addressing, golden files).

A key must be comparable at run time as well as in the type. An interface key
that decodes to a non-comparable value (a struct holding a slice, for example)
panics in the map assignment; the generator rejects `map[any]T` for this reason.

## Pointers

The plain pointer codec writes a flag that distinguishes `nil` from a value,
then the value itself. Two fields pointing at the same object therefore store it
twice, and a cycle cannot be represented.

The identity codec writes the pointed-to data once and uses a flag plus an id
for every later occurrence. The id table is keyed by `(address, type)`, so a
struct and its first field do not alias, and a reference read as another type is
`binco.ErrPointerTypeMismatch` instead of an unsafe reinterpretation. Recursive
references stop at `binco.MaxDepth` with `binco.ErrTooDeep`.

Every identity codec of one value must share the same `binco.PointerMap` and
`ReversePointerMap`, and the outermost codec is wrapped with
`values.WrapPointer`, which clears both maps around every operation (including
`Size`, which assigns ids). A wrapped codec is stateful; give each goroutine its
own maps. See [pkg/values](../values/README.md).

## Time

`time.Time` is stored as a Unix timestamp in the unit of its codec: seconds,
milliseconds, microseconds or nanoseconds. The `UTC` variants decode to
`time.UTC`; the others use `time.Unix` and therefore `time.Local`. Prefer a
`UTC` codec for wire data unless local time is the contract.

The codecs are listed in [pkg/scalar](../scalar/README.md).

## Compatibility rules

* **Field order is the format.** Reordering struct fields changes the payload.
* **A field's codec is part of the format.** Reading a `varint` field with a
  fixed-width parser produces garbage, not an error.
* **Appending is usually safe.** An older reader that knows fewer fields can
  stop before the trailing ones.
* **Everything else is a format change.** Changing a length codec, a numeric
  codec or a field order changes the schema; use a version field when readers
  must support both layouts.
* **Maps are unordered.** Do not compare two encodings of a map unless the
  sorted map codec is used.
* **Pointer ids start at zero per value** and are reset by
  `values.WrapPointer`.
* **The bytes are little-endian on every host.** No codec reinterprets host
  memory.
* **Generated structs carry a `SchemaFingerprint`**: SHA-256 of the field names
  and types in declaration order. Comparing it with the producer's fingerprint
  turns a silent field-order mismatch into an explicit error.

## Framing

A binco payload has no overall length prefix or delimiter. A protocol that
sends several values decides its own framing. A length-prefixed frame is the
usual choice:

```go
payload := binco.Encode(OrderBinco, order)
if _, err := stream.Encode(svarint.PositiveInt, conn, len(payload)); err != nil {
	return err
}
if _, err := conn.Write(payload); err != nil {
	return err
}
```

The receiver reads the size, allocates once, and calls `io.ReadFull`. Treat
`io.EOF` between frames as a clean shutdown and `io.ErrUnexpectedEOF` inside a
frame as truncated input. The `rpc` package is a complete example of a framed
protocol.

## Subpackages

| Package | Mirrors |
|---------|---------|
| `pkg/stream/varint` | [`pkg/varint`](../varint/README.md) |
| `pkg/stream/scalar` | [`pkg/scalar`](../scalar/README.md) |
| `pkg/stream/values` | [`pkg/values`](../values/README.md) |

Each subpackage README covers its family; the byte rules above apply to all of
them.
