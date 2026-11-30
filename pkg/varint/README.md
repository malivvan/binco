# varint

Variable-length numbers for [binco](../../README.md): LEB128, ZigZag for signed
values and a positive-only family for lengths and counts.

```go
import "github.com/malivvan/binco/pkg/varint"
```

## Codecs

```go
varint.Byte

varint.Uint8, varint.Uint16, varint.Uint32, varint.Uint64, varint.Uint
varint.Int8,  varint.Int16,  varint.Int32,  varint.Int64,  varint.Int

varint.PositiveInt8, varint.PositiveInt16, varint.PositiveInt32,
varint.PositiveInt64, varint.PositiveInt

varint.Float32, varint.Float64

varint.EncodeZigZag[T binco.Signed](t T) T
varint.DecodeZigZag[T binco.Unsigned](t T) T
```

* `Uint*` and `Int*` are the general-purpose numbers. Signed values use ZigZag
  first, so `-1` becomes 1 and small negatives stay short.
* `PositiveInt*` writes a plain unsigned LEB128 value and rejects negatives. It is
  the default length codec of every container.
* `Int` and `Uint` use a 64-bit encoding on every host. A value the host cannot
  hold decodes to `binco.ErrOverflow`, and tests must not assume the host width.
* `Float32` and `Float64` are the variable-length floats; use `pkg/scalar` when
  a fixed size is preferable.

Only canonical (shortest) encodings are accepted: a longer form decodes to
`binco.ErrNonCanonical`. A value that ends inside the varint returns
`binco.ErrTruncated`, and `Skip` applies the same checks as `Unmarshal`.

## Example

```go
bs := make([]byte, varint.Int.Size(100))
n := varint.Int.Marshal(100, bs) // 2 bytes
v, n, err := varint.Int.Unmarshal(bs)
```

`Size` is exact, `Marshal` writes into a caller-owned buffer and panics with
`binco.ErrBufferTooSmall` when the buffer is short.

## Choosing

* `varint` for ids, counters, lengths and most small numbers.
* `pkg/scalar` for fixed-size records, random access and speed.
* Both emit the same bytes within their own family; switching between a varint
  and a scalar codec for the same field changes the format.

The byte layout is specified in
[Varint](../stream/README.md#varint) in the stream format guide. A first
end-to-end example is in the main README's
[quick start](../../README.md#12-a-number).

## Stream twin

`github.com/malivvan/binco/pkg/stream/varint` mirrors every codec for
`io.Reader`/`io.Writer` and produces identical bytes. See
[its README](../stream/varint/README.md).
