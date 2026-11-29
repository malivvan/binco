// Package typeid prefixes payloads with a type identifier.
//
// A payload alone carries no hint about what it holds. Adding a DTM (data type
// metadata) in front of it names the type, which is what makes polymorphic
// fields, versioned types and heterogeneous streams possible: the reader pulls
// the identifier off the wire and then knows which serializer to use.
//
// Identifiers are positive. DTMSerializer rejects zero with
// binco.ErrOverflow, which would otherwise be written as a huge unsigned number.
// The code generator emits the identifiers as literal constants; pin them with
// genopts.WithDTM when payloads have to outlive a build.

package typeid

import (
	"math"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/varint"
)

// DTMSerializer encodes and decodes type identifiers.
//
// Identifiers are positive: Marshal panics with binco.ErrOverflow for a zero or
// zero value, which would otherwise be written as a huge unsigned number
// and never match on decode.
var DTMSerializer = metaCodec{}

type metaCodec struct{}

func (s metaCodec) Marshal(dtm binco.Type, bs []byte) (n int) {
	if dtm == 0 {
		panic(binco.ErrOverflow)
	}
	return varint.PositiveInt64.Marshal(int64(dtm), bs)
}

func (s metaCodec) Unmarshal(bs []byte) (dtm binco.Type, n int, err error) {
	num, n, err := varint.PositiveInt64.Unmarshal(bs)
	if err != nil {
		return
	}
	if num <= 0 || int64(binco.Type(num)) != num {
		return 0, n, binco.ErrOverflow
	}
	dtm = binco.Type(num)
	return
}

func (s metaCodec) Size(dtm binco.Type) (size int) {
	if dtm == 0 {
		panic(binco.ErrOverflow)
	}
	return varint.PositiveInt64.Size(int64(dtm))
}

func (s metaCodec) Skip(bs []byte) (n int, err error) {
	// The identifier is read through Unmarshal so that Skip applies the same
	// range checks: a value Unmarshal rejects is not silently skipped.
	_, n, err = s.Unmarshal(bs)
	return
}

// OptionalDTMSerializer reads and writes the identifier an interface payload
// carries.
//
// It is DTMSerializer with one difference: identifier zero is reserved for a nil
// interface value, so it is written and decoded instead of being rejected. Every
// non-zero identifier behaves exactly like DTMSerializer and produces the same
// bytes.
var OptionalDTMSerializer = optionalMetaCodec{}

type optionalMetaCodec struct{}

func (s optionalMetaCodec) Marshal(dtm binco.Type, bs []byte) (n int) {
	return varint.PositiveInt64.Marshal(int64(dtm), bs)
}

func (s optionalMetaCodec) Unmarshal(bs []byte) (dtm binco.Type, n int, err error) {
	num, n, err := varint.Uint64.Unmarshal(bs)
	if err != nil {
		return
	}
	// The identifier has the range of the plain DTM codec, plus zero: above
	// MaxInt64 is rejected, and on a 32-bit host a value that does not fit
	// binco.Type is rejected instead of being truncated.
	if num > math.MaxInt64 || int64(binco.Type(num)) != int64(num) {
		return 0, n, binco.ErrOverflow
	}
	return binco.Type(num), n, nil
}

func (s optionalMetaCodec) Size(dtm binco.Type) (size int) {
	return varint.PositiveInt64.Size(int64(dtm))
}

// Skip validates exactly like Unmarshal, so the two agree on 32-bit hosts where
// an identifier above MaxInt does not fit binco.Type.
func (s optionalMetaCodec) Skip(bs []byte) (n int, err error) {
	_, n, err = s.Unmarshal(bs)
	return
}
