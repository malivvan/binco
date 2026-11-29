package scalar

import (
	"math"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/stream"
)

// Complex64 serializes a complex64 as its real and imaginary IEEE 754 parts.
var Complex64 = c64Codec{}

type c64Codec struct{}

func (s c64Codec) Marshal(v complex64, w stream.Writer) (n int, err error) {
	n, err = writeLE32(math.Float32bits(real(v)), w)
	if err != nil {
		return
	}
	var n1 int
	n1, err = writeLE32(math.Float32bits(imag(v)), w)
	return n + n1, err
}

func (s c64Codec) Unmarshal(r stream.Reader) (v complex64, n int, err error) {
	re, n, err := readLE32[uint32](r)
	if err != nil {
		return
	}
	im, n1, err := readLE32[uint32](r)
	n += n1
	if err != nil {
		return
	}
	return complex(math.Float32frombits(re), math.Float32frombits(im)), n, nil
}

func (s c64Codec) Size(v complex64) (size int) { return 2 * binco.Num32Size }

func (s c64Codec) Skip(r stream.Reader) (n int, err error) {
	if _, err = SkipInteger32(r); err != nil {
		return
	}
	n = binco.Num32Size
	var n1 int
	n1, err = SkipInteger32(r)
	return n + n1, err
}

// Complex128 serializes a complex128 as its real and imaginary IEEE 754 parts.
var Complex128 = c128Codec{}

type c128Codec struct{}

func (s c128Codec) Marshal(v complex128, w stream.Writer) (n int, err error) {
	n, err = writeLE64(math.Float64bits(real(v)), w)
	if err != nil {
		return
	}
	var n1 int
	n1, err = writeLE64(math.Float64bits(imag(v)), w)
	return n + n1, err
}

func (s c128Codec) Unmarshal(r stream.Reader) (v complex128, n int, err error) {
	re, n, err := readLE64[uint64](r)
	if err != nil {
		return
	}
	im, n1, err := readLE64[uint64](r)
	n += n1
	if err != nil {
		return
	}
	return complex(math.Float64frombits(re), math.Float64frombits(im)), n, nil
}

func (s c128Codec) Size(v complex128) (size int) { return 2 * binco.Num64Size }

func (s c128Codec) Skip(r stream.Reader) (n int, err error) {
	if _, err = SkipInteger64(r); err != nil {
		return
	}
	n = binco.Num64Size
	var n1 int
	n1, err = SkipInteger64(r)
	return n + n1, err
}
