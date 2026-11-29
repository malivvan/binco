// Package typeid prefixes streamed payloads with a type identifier.
//
// Reading the identifier first tells the receiver which serializer comes next,
// which is what makes a single connection able to carry messages of different
// types. Use UnmarshalData and SkipData once the identifier has been read.

package typeid

import (
	"math"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream"
	"github.com/malivvan/binco/stream/varint"
)

// TypeSerializer reads and writes type identifiers.
//
// Identifiers are positive: Marshal returns binco.ErrOverflow for a zero or
// zero value, which would otherwise be written as a huge unsigned number.
var TypeSerializer = metaCodec{}

type metaCodec struct{}

func (s metaCodec) Marshal(typ binco.Type, w stream.Writer) (n int, err error) {
	if typ == 0 {
		return 0, binco.ErrOverflow
	}
	return varint.PositiveInt64.Marshal(int64(typ), w)
}

func (s metaCodec) Unmarshal(r stream.Reader) (typ binco.Type, n int, err error) {
	num, n, err := varint.PositiveInt64.Unmarshal(r)
	if err != nil {
		return
	}
	if num <= 0 || int64(binco.Type(num)) != num {
		return 0, n, binco.ErrOverflow
	}
	typ = binco.Type(num)
	return
}

func (s metaCodec) Size(typ binco.Type) (size int) {
	if typ == 0 {
		panic(binco.ErrOverflow)
	}
	return varint.PositiveInt64.Size(int64(typ))
}

func (s metaCodec) Skip(r stream.Reader) (n int, err error) {
	// The identifier is read through Unmarshal so that Skip applies the same
	// range checks: a value Unmarshal rejects is not silently skipped.
	_, n, err = s.Unmarshal(r)
	return
}

// OptionalTypeSerializer reads and writes the identifier an interface payload
// carries.
//
// It is TypeSerializer with one difference: identifier zero is reserved for a nil
// interface value, so it is written and decoded instead of being rejected. Every
// non-zero identifier behaves exactly like TypeSerializer and produces the same
// bytes.
var OptionalTypeSerializer = optionalMetaCodec{}

type optionalMetaCodec struct{}

func (optionalMetaCodec) Marshal(typ binco.Type, w stream.Writer) (n int, err error) {
	return varint.PositiveInt64.Marshal(int64(typ), w)
}

func (optionalMetaCodec) Unmarshal(r stream.Reader) (typ binco.Type, n int, err error) {
	num, n, err := varint.Uint64.Unmarshal(r)
	if err != nil {
		return
	}
	// The identifier has the range of the plain Type codec, plus zero: above
	// MaxInt64 is rejected, and on a 32-bit host a value that does not fit
	// binco.Type is rejected instead of being truncated.
	if num > math.MaxInt64 || int64(binco.Type(num)) != int64(num) {
		return 0, n, binco.ErrOverflow
	}
	return binco.Type(num), n, nil
}

func (optionalMetaCodec) Size(typ binco.Type) (size int) {
	return varint.PositiveInt64.Size(int64(typ))
}

func (optionalMetaCodec) Skip(r stream.Reader) (n int, err error) {
	_, n, err = (optionalMetaCodec{}).Unmarshal(r)
	return
}
