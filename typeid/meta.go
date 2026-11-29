// Package typeid prefixes payloads with a type identifier.
//
// A payload alone carries no hint about what it holds. Writing a binco.Type in
// front of it names the type, which is what makes polymorphic fields, versioned
// types and heterogeneous streams possible: the reader pulls the identifier off
// the wire and then knows which serializer to use.
//
// Identifiers are positive. The code generator emits them as literal constants;
// pin them with genopts.WithType when payloads have to outlive a build.

package typeid

import (
	"math"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/varint"
)

// TypeSerializer encodes and decodes type identifiers.
//
// Identifiers are positive: Marshal panics with binco.ErrOverflow for zero,
// which would otherwise be written as a huge unsigned number and never match on
// decode.
var TypeSerializer = metaCodec{}

type metaCodec struct{}

func (s metaCodec) Marshal(typ binco.Type, bs []byte) (n int) {
	if typ == 0 {
		panic(binco.ErrOverflow)
	}
	return varint.PositiveInt64.Marshal(int64(typ), bs)
}

func (s metaCodec) Unmarshal(bs []byte) (typ binco.Type, n int, err error) {
	num, n, err := varint.PositiveInt64.Unmarshal(bs)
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

func (s metaCodec) Skip(bs []byte) (n int, err error) {
	// The identifier is read through Unmarshal so that Skip applies the same
	// range checks: a value Unmarshal rejects is not silently skipped.
	_, n, err = s.Unmarshal(bs)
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

func (s optionalMetaCodec) Marshal(typ binco.Type, bs []byte) (n int) {
	return varint.PositiveInt64.Marshal(int64(typ), bs)
}

func (s optionalMetaCodec) Unmarshal(bs []byte) (typ binco.Type, n int, err error) {
	num, n, err := varint.Uint64.Unmarshal(bs)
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

func (s optionalMetaCodec) Size(typ binco.Type) (size int) {
	return varint.PositiveInt64.Size(int64(typ))
}

// Skip validates exactly like Unmarshal, so the two agree on 32-bit hosts where
// an identifier above MaxInt does not fit binco.Type.
func (s optionalMetaCodec) Skip(bs []byte) (n int, err error) {
	_, n, err = s.Unmarshal(bs)
	return
}
