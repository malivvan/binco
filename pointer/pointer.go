// Package ptrmap encodes values whose pointers matter.
//
// A plain pointer codec in

package pointer

import (
	"reflect"
	"unsafe"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/varint"
)

// NewPtrSerializer returns a pointer serializer that writes the pointed-to data once and refers to it by identifier afterwards.
//
// Every identifier remembers the type it was decoded as, and a reference is
// only resolved when that type matches the field that reads it. A payload can
// therefore not make a *string out of an *int: the mismatch is reported as
// binco.ErrPointerTypeMismatch instead of being cast with unsafe.Pointer.
func NewPtrSerializer[T any](ptrMap *binco.PointerMap, revPointerMap *binco.ReversePointerMap,
	baseSerializer binco.Serializer[T],
) ptrCodec[T] {
	return ptrCodec[T]{ptrMap, revPointerMap, baseSerializer, reflect.TypeFor[T]()}
}

type ptrCodec[T any] struct {
	ptrMap         *binco.PointerMap
	revPointerMap  *binco.ReversePointerMap
	baseSerializer binco.Serializer[T]
	typ            reflect.Type
}

func (s ptrCodec[T]) Marshal(v *T, bs []byte) (n int) {
	binco.CheckWrite(bs, 0, 1)
	if v == nil {
		bs[0] = byte(binco.PointerNil)
		return 1
	}
	bs[0] = byte(binco.PointerMapping)
	n = 1
	id, newOne := idFor(unsafe.Pointer(v), s.typ, s.ptrMap)
	n += varint.PositiveInt.Marshal(id, bs[n:])
	if newOne {
		n += s.baseSerializer.Marshal(*v, bs[n:])
	}
	return
}

func (s ptrCodec[T]) Unmarshal(bs []byte) (v *T, n int, err error) {
	if len(bs) < 1 {
		err = binco.ErrTruncated
		return
	}
	if err = s.revPointerMap.Enter(); err != nil {
		return nil, 0, err
	}
	defer s.revPointerMap.Leave()
	switch bs[0] {
	case byte(binco.PointerNil):
		n = 1
		return
	case byte(binco.PointerMapping):
		var n1 int

		var id int

		n = 1
		id, n1, err = varint.PositiveInt.Unmarshal(bs[n:])
		n += n1
		if err != nil {
			return
		}
		ptr, typ, pst := s.revPointerMap.Get(id)
		if !pst || ptr == nil {
			var n1 int
			v, n1, err = resolveData(id, s.typ, s.baseSerializer, s.revPointerMap, bs[n:])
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

func (s ptrCodec[T]) Skip(bs []byte) (n int, err error) {
	if len(bs) < 1 {
		err = binco.ErrTruncated
		return
	}
	if err = s.revPointerMap.Enter(); err != nil {
		return 0, err
	}
	defer s.revPointerMap.Leave()
	switch bs[0] {
	case byte(binco.PointerNil):
		n = 1
		return
	case byte(binco.PointerMapping):
		n = 1
		var id int

		var n1 int

		id, n1, err = varint.PositiveInt.Unmarshal(bs[n:])
		n += n1
		if err != nil {
			return
		}
		_, _, pst := s.revPointerMap.Get(id)
		if !pst {
			s.revPointerMap.Put(id, nil, s.typ)
			n1, err = s.baseSerializer.Skip(bs[n:])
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

func resolveData[T any](id int, typ reflect.Type, serializer binco.Serializer[T],
	revPointerMap *binco.ReversePointerMap,
	bs []byte,
) (v *T, n int, err error) {
	var k T

	var n1 int

	// The identifier is registered before the value is decoded so that a
	// reference inside the value resolves to the value being built. That is what
	// restores cycles; the depth counter bounds the recursion.
	revPointerMap.Put(id, unsafe.Pointer(&k), typ)
	k, n1, err = serializer.Unmarshal(bs)
	n += n1
	if err != nil {
		return nil, n, err
	}
	v = &k
	return
}

func idFor(ptr unsafe.Pointer, typ reflect.Type, ptrMap *binco.PointerMap) (id int, newOne bool) {
	id, pst := ptrMap.Get(ptr, typ)
	if !pst {
		id = ptrMap.Put(ptr, typ)
		newOne = true
	}
	return
}
