// Type identifiers prefix a payload with the binco.Type it was encoded as.
//
// A payload alone carries no hint about what it holds. Writing a binco.Type in
// front of it names the type, which is what makes polymorphic fields, versioned
// types and heterogeneous wires possible: the reader pulls the identifier off
// the wire and then knows which serializer to use.
//
// Identifiers are positive. The code generator emits them as literal constants;
// pin them with genopts.WithType when payloads have to outlive a build.
package values

import (
	"math"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/wire"
	"github.com/malivvan/binco/wire/varint"
)

// TypeID reads and writes type identifiers.
//
// Identifiers are positive: Marshal returns binco.ErrOverflow for a zero or
// zero value, which would otherwise be written as a huge unsigned number.
var TypeID = metaCodec{}

type metaCodec struct{}

func (s metaCodec) Marshal(typ binco.Type, w wire.Writer) (n int, err error) {
	if typ == 0 {
		return 0, binco.ErrOverflow
	}
	return varint.PositiveInt64.Marshal(int64(typ), w)
}

func (s metaCodec) Unmarshal(r wire.Reader) (typ binco.Type, n int, err error) {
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

func (s metaCodec) Skip(r wire.Reader) (n int, err error) {
	// The identifier is read through Unmarshal so that Skip applies the same
	// range checks: a value Unmarshal rejects is not silently skipped.
	_, n, err = s.Unmarshal(r)
	return
}

// OptionalTypeID reads and writes the identifier an interface payload
// carries.
//
// It is TypeID with one difference: identifier zero is reserved for a nil
// interface value, so it is written and decoded instead of being rejected. Every
// non-zero identifier behaves exactly like TypeID and produces the same
// bytes.
var OptionalTypeID = optionalMetaCodec{}

type optionalMetaCodec struct{}

func (optionalMetaCodec) Marshal(typ binco.Type, w wire.Writer) (n int, err error) {
	return varint.PositiveInt64.Marshal(int64(typ), w)
}

func (optionalMetaCodec) Unmarshal(r wire.Reader) (typ binco.Type, n int, err error) {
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

func (optionalMetaCodec) Skip(r wire.Reader) (n int, err error) {
	_, n, err = (optionalMetaCodec{}).Unmarshal(r)
	return
}
