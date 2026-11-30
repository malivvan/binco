package codec

import (
	"time"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/wire"
)

// scalarTimeUnix serializes a time.Time as whole Unix seconds.
var scalarTimeUnix = scalarUnixCodec{}

type scalarUnixCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarUnixCodec) FixedWidth() int { return binco.Num64Size }

func (s scalarUnixCodec) Marshal(v time.Time, w wire.Writer) (n int, err error) {
	return scalarInt64.Marshal(v.Unix(), w)
}

func (s scalarUnixCodec) Unmarshal(r wire.Reader) (v time.Time, n int, err error) {
	sec, n, err := scalarInt64.Unmarshal(r)
	if err != nil {
		return
	}
	v = time.Unix(sec, 0).UTC()
	return
}

func (s scalarUnixCodec) Size(v time.Time) (size int) {
	return binco.Num64Size
}

func (s scalarUnixCodec) Skip(r wire.Reader) (n int, err error) {
	return scalarInt64.Skip(r)
}

// scalarTimeUnixMilli serializes a time.Time as Unix milliseconds.
var scalarTimeUnixMilli = scalarMilliCodec{}

type scalarMilliCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarMilliCodec) FixedWidth() int { return binco.Num64Size }

func (s scalarMilliCodec) Marshal(v time.Time, w wire.Writer) (n int,
	err error,
) {
	return scalarInt64.Marshal(v.UnixMilli(), w)
}

func (s scalarMilliCodec) Unmarshal(r wire.Reader) (v time.Time, n int,
	err error,
) {
	milli, n, err := scalarInt64.Unmarshal(r)
	if err != nil {
		return
	}
	v = time.UnixMilli(milli).UTC()
	return
}

func (s scalarMilliCodec) Size(v time.Time) (size int) {
	return binco.Num64Size
}

func (s scalarMilliCodec) Skip(r wire.Reader) (n int, err error) {
	return scalarInt64.Skip(r)
}

// scalarTimeUnixMicro serializes a time.Time as Unix microseconds.
var scalarTimeUnixMicro = scalarMicroCodec{}

type scalarMicroCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarMicroCodec) FixedWidth() int { return binco.Num64Size }

func (s scalarMicroCodec) Marshal(v time.Time, w wire.Writer) (n int,
	err error,
) {
	return scalarInt64.Marshal(v.UnixMicro(), w)
}

func (s scalarMicroCodec) Unmarshal(r wire.Reader) (v time.Time, n int,
	err error,
) {
	micro, n, err := scalarInt64.Unmarshal(r)
	if err != nil {
		return
	}
	v = time.UnixMicro(micro).UTC()
	return
}

func (s scalarMicroCodec) Size(v time.Time) (size int) {
	return binco.Num64Size
}

func (s scalarMicroCodec) Skip(r wire.Reader) (n int, err error) {
	return scalarInt64.Skip(r)
}

// scalarTimeUnixNano serializes a time.Time as Unix nanoseconds.
var scalarTimeUnixNano = scalarNanoCodec{}

type scalarNanoCodec struct{}

// FixedWidth reports the encoded size of one value, which is the width of
// the little-endian value itself.
func (s scalarNanoCodec) FixedWidth() int { return binco.Num64Size }

func (s scalarNanoCodec) Marshal(v time.Time, w wire.Writer) (n int, err error) {
	return scalarInt64.Marshal(v.UnixNano(), w)
}

func (s scalarNanoCodec) Unmarshal(r wire.Reader) (v time.Time, n int, err error) {
	nano, n, err := scalarInt64.Unmarshal(r)
	if err != nil {
		return
	}
	v = time.Unix(0, nano).UTC()
	return
}

func (s scalarNanoCodec) Size(v time.Time) (size int) {
	return binco.Num64Size
}

func (s scalarNanoCodec) Skip(r wire.Reader) (n int, err error) {
	return scalarInt64.Skip(r)
}

// scalarTimeUnixUTC is scalarTimeUnix, but the decoded time is always in UTC.
var scalarTimeUnixUTC = scalarUnixUTCCodec{}

type scalarUnixUTCCodec struct {
	scalarUnixCodec
}

func (s scalarUnixUTCCodec) Unmarshal(r wire.Reader) (v time.Time, n int, err error) {
	v, n, err = s.scalarUnixCodec.Unmarshal(r)
	if err == nil {
		v = v.UTC()
	}
	return
}

// scalarTimeUnixMilliUTC is scalarTimeUnixMilli, but the decoded time is always in UTC.
var scalarTimeUnixMilliUTC = scalarMilliUTCCodec{}

type scalarMilliUTCCodec struct {
	scalarMilliCodec
}

func (s scalarMilliUTCCodec) Unmarshal(r wire.Reader) (v time.Time, n int, err error) {
	v, n, err = s.scalarMilliCodec.Unmarshal(r)
	if err == nil {
		v = v.UTC()
	}
	return
}

// scalarTimeUnixMicroUTC is scalarTimeUnixMicro, but the decoded time is always in UTC.
var scalarTimeUnixMicroUTC = scalarMicroUTCCodec{}

type scalarMicroUTCCodec struct {
	scalarMicroCodec
}

func (s scalarMicroUTCCodec) Unmarshal(r wire.Reader) (v time.Time, n int, err error) {
	v, n, err = s.scalarMicroCodec.Unmarshal(r)
	if err == nil {
		v = v.UTC()
	}
	return
}

// scalarTimeUnixNanoUTC is scalarTimeUnixNano, but the decoded time is always in UTC.
var scalarTimeUnixNanoUTC = scalarNanoUTCCodec{}

type scalarNanoUTCCodec struct {
	scalarNanoCodec
}

func (s scalarNanoUTCCodec) Unmarshal(r wire.Reader) (v time.Time, n int, err error) {
	v, n, err = s.scalarNanoCodec.Unmarshal(r)
	if err == nil {
		v = v.UTC()
	}
	return
}
