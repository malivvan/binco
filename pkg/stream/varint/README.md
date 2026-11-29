# stream/varint

The stream form of [`pkg/varint`](../varint/README.md). It reads from
`stream.Reader`, writes to `stream.Writer` and emits the same LEB128/ZigZag
bytes as the buffer codecs.

```go
import (
	"github.com/malivvan/binco/pkg/stream"
	svarint "github.com/malivvan/binco/pkg/stream/varint"
)

if _, err := stream.Encode(svarint.PositiveInt, conn, 42); err != nil {
	return err
}
n, err := svarint.Int.Skip(conn)
```

Every buffer codec has a stream twin: `Byte`, the `Uint*`/`Int*` families, the
`PositiveInt*` length family and the two floats. The rules are unchanged:
canonical encodings only, `Int`/`Uint` are 64-bit on every host, and truncation
inside a value is `io.ErrUnexpectedEOF` rather than `io.EOF`.

See [the stream guide](../stream/README.md) for the reader/writer adapters and
the bounded read helpers.
