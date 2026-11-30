# scalar

Fixed-width numbers and timestamps for [binco](../../README.md), written
little-endian on every host.

```go
import "github.com/malivvan/binco/pkg/scalar"
```

## Codecs

```go
scalar.Byte

scalar.Uint8, scalar.Uint16, scalar.Uint32, scalar.Uint64, scalar.Uint
scalar.Int8,  scalar.Int16,  scalar.Int32,  scalar.Int64,  scalar.Int
scalar.Float32, scalar.Float64
scalar.Complex64, scalar.Complex128

scalar.TimeUnix, scalar.TimeUnixMilli, scalar.TimeUnixMicro, scalar.TimeUnixNano
scalar.TimeUnixUTC, scalar.TimeUnixMilliUTC, scalar.TimeUnixMicroUTC, scalar.TimeUnixNanoUTC

scalar.SkipInteger8, scalar.SkipInteger16, scalar.SkipInteger32, scalar.SkipInteger64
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
* `pkg/varint` for small or medium values and compact lengths.
* Both write little-endian bytes; changing the family of a field changes the
  format.

The byte layout is specified in
[Fixed width](../stream/README.md#fixed-width) and
[Time](../stream/README.md#time) in the stream format guide.

## Stream twin

`github.com/malivvan/binco/pkg/stream/scalar` mirrors every codec for
`io.Reader`/`io.Writer`, including the `SkipInteger*` helpers. See
[its README](../stream/scalar/README.md).
