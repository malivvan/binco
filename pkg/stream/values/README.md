# stream/values

The stream form of [`pkg/values`](../values/README.md): bools, strings, byte
slices, slices, maps, arrays and pointers over an `io.Reader`/`io.Writer`.

```go
import (
	"github.com/malivvan/binco/pkg/stream"
	svalues "github.com/malivvan/binco/pkg/stream/values"
)

if _, err := stream.Encode(svalues.String, conn, "hello"); err != nil {
	return err
}
v, n, err := stream.Decode(svalues.String, conn)
```

The bytes are identical to the buffer codecs. The one deliberate difference is
zero-copy: a stream cannot hand out a view of bytes it has not read yet, so
`svalues.String` and `svalues.ByteSlice` always copy. There is no stream
`StringView`/`ByteSliceView`.

The constructors take the same config structs as the buffer package, and the
pointer codecs use the same `binco.PointerMap`/`ReversePointerMap` wiring. See
[the values guide](../values/README.md) and
[the stream guide](../stream/README.md).
