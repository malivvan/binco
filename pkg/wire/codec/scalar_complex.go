package codec

import (
	"math"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/wire"
)

// scalarComplex64 serializes a complex64 as its real and imaginary IEEE 754 parts.
var scalarComplex64 = scalarC64Codec{}

type scalarC64Codec struct{}

func (s scalarC64Codec) Marshal(v complex64, w wire.Writer) (n int, err error) {
	n, err = writeLE32(math.Float32bits(real(v)), w)
	if err != nil {
		return
	}
	var n1 int
	n1, err = writeLE32(math.Float32bits(imag(v)), w)
	return n + n1, err
}

func (s scalarC64Codec) Unmarshal(r wire.Reader) (v complex64, n int, err error) {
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

func (s scalarC64Codec) Size(v complex64) (size int) { return 2 * binco.Num32Size }

func (s scalarC64Codec) Skip(r wire.Reader) (n int, err error) {
	if _, err = SkipInteger32(r); err != nil {
		return
	}
	n = binco.Num32Size
	var n1 int
	n1, err = SkipInteger32(r)
	return n + n1, err
}

// scalarComplex128 serializes a complex128 as its real and imaginary IEEE 754 parts.
var scalarComplex128 = scalarC128Codec{}

type scalarC128Codec struct{}

func (s scalarC128Codec) Marshal(v complex128, w wire.Writer) (n int, err error) {
	n, err = writeLE64(math.Float64bits(real(v)), w)
	if err != nil {
		return
	}
	var n1 int
	n1, err = writeLE64(math.Float64bits(imag(v)), w)
	return n + n1, err
}

func (s scalarC128Codec) Unmarshal(r wire.Reader) (v complex128, n int, err error) {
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

func (s scalarC128Codec) Size(v complex128) (size int) { return 2 * binco.Num64Size }

func (s scalarC128Codec) Skip(r wire.Reader) (n int, err error) {
	if _, err = SkipInteger64(r); err != nil {
		return
	}
	n = binco.Num64Size
	var n1 int
	n1, err = SkipInteger64(r)
	return n + n1, err
}
