# wire/codec

Wire codecs that read from a `wire.Reader` and write to a `wire.Writer`. The
tree mirrors the byte codecs and emits identical bytes, split into three
packages:

```go
import (
	wscalar "github.com/malivvan/binco/pkg/wire/codec/scalar"
	wvalues "github.com/malivvan/binco/pkg/wire/codec/values"
	wvarint "github.com/malivvan/binco/pkg/wire/codec/varint"
)
```

## Varint

The wire form of [`pkg/byte`](../../byte/README.md). It reads from
`wire.Reader`, writes to `wire.Writer` and emits the same LEB128/ZigZag
bytes as the buffer codecs.

```go
import (
	"github.com/malivvan/binco/pkg/wire"
	wvarint "github.com/malivvan/binco/pkg/wire/codec/varint"
)

if _, err := wire.Encode(wvarint.PositiveInt, conn, 42); err != nil {
	return err
}
n, err := wvarint.Int.Skip(conn)
```

Every buffer codec has a wire twin: `Byte`, the `Uint*`/`Int*` families, the
`PositiveInt*` length family and the two floats. The rules are unchanged:
canonical encodings only, `Int`/`Uint` are 64-bit on every host, and truncation
inside a value is `io.ErrUnexpectedEOF` rather than `io.EOF`.

See [the wire guide](../README.md) for the reader/writer adapters and
the bounded read helpers.

## Scalar

The wire form of [`pkg/byte`](../../byte/README.md). It reads from
`wire.Reader`, writes to `wire.Writer` and emits the same fixed-width
little-endian bytes as the buffer codecs.

```go
import (
	"github.com/malivvan/binco/pkg/wire"
	wscalar "github.com/malivvan/binco/pkg/wire/codec/scalar"
)

if _, err := wire.Encode(wscalar.Uint32, conn, 7); err != nil {
	return err
}
if _, err := wscalar.SkipInteger32(conn); err != nil {
	return err
}
```

The integer, float, complex and timestamp codecs all have a wire twin.
Timestamps keep the same unit and UTC semantics; fixed-width values are always
the width of their Go type.

See [the wire guide](../README.md) for the reader/writer adapters and
the bounded read helpers.

## Values

The wire form of [`pkg/byte`](../../byte/README.md): bools, strings, byte
slices, slices, maps, arrays and pointers over an `io.Reader`/`io.Writer`.

```go
import (
	"github.com/malivvan/binco/pkg/wire"
	wvalues "github.com/malivvan/binco/pkg/wire/codec/values"
)

if _, err := wire.Encode(wvalues.String, conn, "hello"); err != nil {
	return err
}
v, n, err := wire.Decode(wvalues.String, conn)
```

The bytes are identical to the buffer codecs. The one deliberate difference is
zero-copy: a wire cannot hand out a view of bytes it has not read yet, so
`wvalues.String` and `wvalues.ByteSlice` always copy. There is no wire
`StringView`/`ByteSliceView`.

The constructors take the same config structs as the buffer package, and the
pointer codecs use the same `binco.PointerMap`/`ReversePointerMap` wiring. See
[the values guide](README.md) and
[the wire guide](../README.md).
