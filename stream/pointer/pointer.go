// Package ptrmap writes pointer graphs to a wire without losing pointer identity.
//
// Every pointer gets an identifier; the pointed-to data is written the first time
// an identifier appears and later occurrences are just a reference. Shared
// references and cycles therefore survive the round trip. Share one pair of maps
// between all codecs of a value and wrap the outermost codec with Wrap.

package pointer

import (
	"reflect"
	"unsafe"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream"
	"github.com/malivvan/binco/stream/varint"
)

// NewPtrSerializer returns a pointer serializer that writes the pointed-to data once and refers to it by identifier afterwards.
//
// Every identifier remembers the type it was decoded as, and a reference is
// only resolved when that type matches the field that reads it, so a payload
// cannot turn an *int into a *string.
func NewPtrSerializer[T any](ptrMap *binco.PointerMap, revPointerMap *binco.ReversePointerMap,
	baseSerializer stream.Serializer[T],
) ptrCodec[T] {
	return ptrCodec[T]{ptrMap, revPointerMap, baseSerializer, reflect.TypeFor[T]()}
}

type ptrCodec[T any] struct {
	ptrMap         *binco.PointerMap
	revPointerMap  *binco.ReversePointerMap
	baseSerializer stream.Serializer[T]
	typ            reflect.Type
}

func (s ptrCodec[T]) Marshal(v *T, w stream.Writer) (n int, err error) {
	if v == nil {
		err = w.WriteByte(byte(binco.PointerNil))
		if err != nil {
			return
		}
		n++
		return
	}
	err = w.WriteByte(byte(binco.PointerMapping))
	if err != nil {
		return
	}
	n++
	id, newOne := idFor(unsafe.Pointer(v), s.typ, s.ptrMap)
	var n1 int
	n1, err = varint.PositiveInt.Marshal(id, w)
	n += n1
	if err != nil {
		return
	}
	if newOne {
		n1, err = s.baseSerializer.Marshal(*v, w)
		n += n1
	}
	return
}

func (s ptrCodec[T]) Unmarshal(r stream.Reader) (v *T, n int, err error) {
	b, err := r.ReadByte()
	if err != nil {
		return
	}
	if err = s.revPointerMap.Enter(); err != nil {
		return nil, 0, err
	}
	defer s.revPointerMap.Leave()
	switch b {
	case byte(binco.PointerNil):
		n = 1
		return
	case byte(binco.PointerMapping):
		var n1 int

		var id int

		n = 1
		id, n1, err = varint.PositiveInt.Unmarshal(r)
		n += n1
		if err != nil {
			return
		}
		ptr, typ, pst := s.revPointerMap.Get(id)
		if !pst || ptr == nil {
			var n1 int
			v, n1, err = s.unmarshalData(id, r)
			n += n1
			return
		}
		if typ != s.typ {
			return nil, n, binco.ErrPointerTypeMismatch
		}
		v = (*T)(ptr)
		return
	default:
		err = binco.ErrWrongFormat
	}
	return
}

func (s ptrCodec[T]) Size(v *T) (size int) {
	size = 1
	if v != nil {
		id, newOne := idFor(unsafe.Pointer(v), s.typ, s.ptrMap)
		size += varint.PositiveInt.Size(id)
		if newOne {
			return size + s.baseSerializer.Size(*v)
		}
	}
	return
}

func (s ptrCodec[T]) Skip(r stream.Reader) (n int, err error) {
	b, err := r.ReadByte()
	if err != nil {
		return
	}
	if err = s.revPointerMap.Enter(); err != nil {
		return 0, err
	}
	defer s.revPointerMap.Leave()
	switch b {
	case byte(binco.PointerNil):
		n = 1
		return
	case byte(binco.PointerMapping):
		n = 1
		var id int

		var n1 int

		id, n1, err = varint.PositiveInt.Unmarshal(r)
		n += n1
		if err != nil {
			return
		}
		_, _, pst := s.revPointerMap.Get(id)
		if !pst {
			s.revPointerMap.Put(id, nil, s.typ)
			n1, err = s.baseSerializer.Skip(r)
			n += n1
			if err != nil {
				return
			}
		}
	default:
		err = binco.ErrWrongFormat
	}
	return
}

func (s ptrCodec[T]) unmarshalData(id int, r stream.Reader) (v *T, n int, err error) {
	var k T

	var n1 int

	s.revPointerMap.Put(id, unsafe.Pointer(&k), s.typ)
	k, n1, err = s.baseSerializer.Unmarshal(r)
	n += n1
	if err != nil {
		return nil, n, err
	}
	v = &k
	return
}

func idFor(ptr unsafe.Pointer, typ reflect.Type, mp *binco.PointerMap) (id int, newOne bool) {
	id, pst := mp.Get(ptr, typ)
	if !pst {
		id = mp.Put(ptr, typ)
		newOne = true
	}
	return
}
