# stream/scalar

The stream form of [`pkg/scalar`](../scalar/README.md). It reads from
`stream.Reader`, writes to `stream.Writer` and emits the same fixed-width
little-endian bytes as the buffer codecs.

```go
import (
	"github.com/malivvan/binco/pkg/stream"
	sscalar "github.com/malivvan/binco/pkg/stream/scalar"
)

if _, err := stream.Encode(sscalar.Uint32, conn, 7); err != nil {
	return err
}
if _, err := sscalar.SkipInteger32(conn); err != nil {
	return err
}
```

The integer, float, complex and timestamp codecs all have a stream twin.
Timestamps keep the same unit and UTC semantics; fixed-width values are always
the width of their Go type.

See [the stream guide](../stream/README.md) for the reader/writer adapters and
the bounded read helpers.
