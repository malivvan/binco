package values

import (
	"reflect"
	"sync/atomic"
	"unsafe"

	"github.com/malivvan/binco"

	varint "github.com/malivvan/binco/pkg/byte/varint"
)

// This file holds the two pointer codecs: NewPtrSerializer, which encodes nil
// as a flag byte and copies the pointed-to value, and NewPointerSerializer, which
// writes a shared value once and refers to it by identifier so that identity
// and cycles survive the round trip. WrapPointer resets the maps of the second
// one around every operation.

// NewPtrSerializer returns a pointer serializer that encodes nil as a flag byte.
//
// Unmarshalling a recursive type recurses once per non-nil pointer. The codec
// counts the active nesting and reports ErrTooDeep above
// binco.MaxPointerDepth, so hostile input cannot exhaust the goroutine stack.
// The counter is atomic, so the serializer stays safe for concurrent use.
func NewPtrSerializer[T any](baseSerializer binco.Serializer[T]) binco.Serializer[*T] {
	return plainPtrCodec[T]{baseSerializer: baseSerializer, depth: new(atomic.Int64)}
}

type plainPtrCodec[T any] struct {
	baseSerializer binco.Serializer[T]
	depth          *atomic.Int64
}

func (s plainPtrCodec[T]) enter() bool {
	// The failed increment is undone: without that, one ErrTooDeep would leave
	// the counter above the limit and every later call on this serializer would
	// fail too.
	if s.depth.Add(1) > binco.MaxPointerDepth {
		s.depth.Add(-1)
		return false
	}
	return true
}

func (s plainPtrCodec[T]) leave() {
	s.depth.Add(-1)
}

func (s plainPtrCodec[T]) Marshal(v *T, bs []byte) (n int) {
	binco.CheckWrite(bs, 0, 1)
	if v == nil {
		bs[0] = byte(binco.PointerNil)
		n = 1
		return
	}
	if !s.enter() {
		panic(binco.ErrTooDeep)
	}
	defer s.leave()
	bs[0] = byte(binco.PointerNotNil)
	return 1 + s.baseSerializer.Marshal(*v, bs[1:])
}

func (s plainPtrCodec[T]) Unmarshal(bs []byte) (v *T, n int, err error) {
	if len(bs) < 1 {
		err = binco.ErrTruncated
		return
	}
	if bs[0] == byte(binco.PointerNil) {
		n = 1
		return
	}
	if bs[0] != byte(binco.PointerNotNil) {
		err = binco.ErrWrongFormat
		return
	}
	if !s.enter() {
		err = binco.ErrTooDeep
		return
	}
	defer s.leave()
	k, n, err := s.baseSerializer.Unmarshal(bs[1:])
	if err != nil {
		n = 1 + n
		return
	}
	return &k, 1 + n, err
}

func (s plainPtrCodec[T]) Size(v *T) (size int) {
	if v != nil {
		if !s.enter() {
			panic(binco.ErrTooDeep)
		}
		defer s.leave()
		return 1 + s.baseSerializer.Size(*v)
	}
	return 1
}

func (s plainPtrCodec[T]) Skip(bs []byte) (n int, err error) {
	if len(bs) < 1 {
		err = binco.ErrTruncated
		return
	}
	if bs[0] == byte(binco.PointerNil) {
		n = 1
		return
	}
	if bs[0] != byte(binco.PointerNotNil) {
		err = binco.ErrWrongFormat
		return
	}
	if !s.enter() {
		return 0, binco.ErrTooDeep
	}
	defer s.leave()
	n, err = s.baseSerializer.Skip(bs[1:])
	return 1 + n, err
}

// NewPointerSerializer returns a pointer serializer that writes the pointed-to data once and refers to it by identifier afterwards.
//
// Every identifier remembers the type it was decoded as, and a reference is
// only resolved when that type matches the field that reads it. A payload can
// therefore not make a *string out of an *int: the mismatch is reported as
// binco.ErrPointerTypeMismatch instead of being cast with unsafe.Pointer.
// Share one pair of maps between all codecs of a value and wrap the outermost
// one with WrapPointer.
func NewPointerSerializer[T any](ptrMap *binco.PointerMap, revPointerMap *binco.ReversePointerMap,
	baseSerializer binco.Serializer[T],
) binco.Serializer[*T] {
	return mappedPtrCodec[T]{ptrMap, revPointerMap, baseSerializer, reflect.TypeFor[T]()}
}

type mappedPtrCodec[T any] struct {
	ptrMap         *binco.PointerMap
	revPointerMap  *binco.ReversePointerMap
	baseSerializer binco.Serializer[T]
	typ            reflect.Type
}

func (s mappedPtrCodec[T]) Marshal(v *T, bs []byte) (n int) {
	binco.CheckWrite(bs, 0, 1)
	if v == nil {
		bs[0] = byte(binco.PointerNil)
		return 1
	}
	bs[0] = byte(binco.PointerMapping)
	n = 1
	id, newOne := pointerID(unsafe.Pointer(v), s.typ, s.ptrMap)
	n += varint.PositiveInt.Marshal(id, bs[n:])
	if newOne {
		n += s.baseSerializer.Marshal(*v, bs[n:])
	}
	return
}

func (s mappedPtrCodec[T]) Unmarshal(bs []byte) (v *T, n int, err error) {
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
			v, n1, err = resolvePointer(id, s.typ, s.baseSerializer, s.revPointerMap, bs[n:])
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

func (s mappedPtrCodec[T]) Size(v *T) (size int) {
	size = 1
	if v != nil {
		id, newOne := pointerID(unsafe.Pointer(v), s.typ, s.ptrMap)
		size += varint.PositiveInt.Size(id)
		if newOne {
			return size + s.baseSerializer.Size(*v)
		}
	}
	return
}

func (s mappedPtrCodec[T]) Skip(bs []byte) (n int, err error) {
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

func resolvePointer[T any](id int, typ reflect.Type, serializer binco.Serializer[T],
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

func pointerID(ptr unsafe.Pointer, typ reflect.Type, ptrMap *binco.PointerMap) (id int, newOne bool) {
	id, pst := ptrMap.Get(ptr, typ)
	if !pst {
		id = ptrMap.Put(ptr, typ)
		newOne = true
	}
	return
}

// WrapPointer returns a serializer that clears the pointer maps around every operation, so identifiers start at zero for each value.
//
// The maps are cleared in place instead of being replaced by freshly allocated
// ones, and both are reset: a decoder that only cleared the reverse map would
// leave the encoder's identifiers from the previous value behind. An inner
// codec must not be used on its own, because Size and Marshal assign the
// identifiers that the next call expects to start from zero.
func WrapPointer[T any](ptrMap *binco.PointerMap, revPointerMap *binco.ReversePointerMap,
	serializer binco.Serializer[T],
) binco.Serializer[T] {
	return pointerScope[T]{ptrMap, revPointerMap, serializer}
}

type pointerScope[T any] struct {
	ptrMap        *binco.PointerMap
	revPointerMap *binco.ReversePointerMap
	serializer    binco.Serializer[T]
}

func (p pointerScope[T]) Marshal(v T, bs []byte) (n int) {
	defer p.ptrMap.Clear()
	return p.serializer.Marshal(v, bs)
}

func (p pointerScope[T]) Unmarshal(bs []byte) (t T, n int, err error) {
	defer p.revPointerMap.Clear()
	return p.serializer.Unmarshal(bs)
}

func (p pointerScope[T]) Size(v T) int {
	defer p.ptrMap.Clear()
	return p.serializer.Size(v)
}

func (p pointerScope[T]) Skip(bs []byte) (n int, err error) {
	defer p.revPointerMap.Clear()
	return p.serializer.Skip(bs)
}
