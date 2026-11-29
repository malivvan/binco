package values

import (
	"reflect"
	"sync/atomic"
	"unsafe"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/stream"
	"github.com/malivvan/binco/pkg/stream/varint"
)

// This file holds the two pointer codecs: NewPtrSerializer, which writes a nil
// flag and copies the pointed-to value, and NewPointerSerializer, which writes a
// shared value once and refers to it by identifier so that identity and cycles
// survive the round trip. WrapPointer resets the maps of the second one around
// every operation.

// NewPtrSerializer returns a pointer serializer that encodes nil as a flag byte.
//
// Unmarshalling a recursive type recurses once per non-nil pointer. The codec
// counts the active nesting and reports ErrTooDeep above
// binco.MaxPointerDepth, so hostile input cannot exhaust the goroutine stack.
func NewPtrSerializer[T any](baseSerializer stream.Serializer[T]) stream.Serializer[*T] {
	return plainPtrCodec[T]{baseSerializer: baseSerializer, depth: new(atomic.Int64)}
}

type plainPtrCodec[T any] struct {
	baseSerializer stream.Serializer[T]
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

func (s plainPtrCodec[T]) Marshal(v *T, w stream.Writer) (n int, err error) {
	if v == nil {
		err = w.WriteByte(byte(binco.PointerNil))
		if err != nil {
			return
		}
		n++
		return
	}
	if !s.enter() {
		return 0, binco.ErrTooDeep
	}
	defer s.leave()
	if err = w.WriteByte(byte(binco.PointerNotNil)); err != nil {
		return
	}
	n, err = s.baseSerializer.Marshal(*v, w)
	n += 1
	return
}

func (s plainPtrCodec[T]) Unmarshal(r stream.Reader) (v *T, n int, err error) {
	b, err := r.ReadByte()
	if err != nil {
		return
	}
	n++
	if b == byte(binco.PointerNil) {
		return
	}
	if b != byte(binco.PointerNotNil) {
		err = binco.ErrWrongFormat
		return
	}
	if !s.enter() {
		return nil, n, binco.ErrTooDeep
	}
	defer s.leave()
	var n1 int
	k, n1, err := s.baseSerializer.Unmarshal(r)
	n += n1
	if err != nil {
		return
	}
	v = &k
	return
}

func (s plainPtrCodec[T]) Size(v *T) (size int) {
	size = 1
	if v != nil {
		if !s.enter() {
			panic(binco.ErrTooDeep)
		}
		defer s.leave()
		size += s.baseSerializer.Size(*v)
	}
	return
}

func (s plainPtrCodec[T]) Skip(r stream.Reader) (n int, err error) {
	b, err := r.ReadByte()
	if err != nil {
		return
	}
	n++
	if b == byte(binco.PointerNil) {
		return
	}
	if b != byte(binco.PointerNotNil) {
		err = binco.ErrWrongFormat
		return
	}
	if !s.enter() {
		return n, binco.ErrTooDeep
	}
	defer s.leave()
	var n1 int
	n1, err = s.baseSerializer.Skip(r)
	n += n1
	return
}

// NewPointerSerializer returns a pointer serializer that writes the pointed-to data once and refers to it by identifier afterwards.
//
// Every identifier remembers the type it was decoded as, and a reference is
// only resolved when that type matches the field that reads it, so a payload
// cannot turn an *int into a *string. Share one pair of maps between all codecs
// of a value and wrap the outermost one with WrapPointer.
func NewPointerSerializer[T any](ptrMap *binco.PointerMap, revPointerMap *binco.ReversePointerMap,
	baseSerializer stream.Serializer[T],
) stream.Serializer[*T] {
	return mappedPtrCodec[T]{ptrMap, revPointerMap, baseSerializer, reflect.TypeFor[T]()}
}

type mappedPtrCodec[T any] struct {
	ptrMap         *binco.PointerMap
	revPointerMap  *binco.ReversePointerMap
	baseSerializer stream.Serializer[T]
	typ            reflect.Type
}

func (s mappedPtrCodec[T]) Marshal(v *T, w stream.Writer) (n int, err error) {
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
	id, newOne := pointerID(unsafe.Pointer(v), s.typ, s.ptrMap)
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

func (s mappedPtrCodec[T]) Unmarshal(r stream.Reader) (v *T, n int, err error) {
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

func (s mappedPtrCodec[T]) Skip(r stream.Reader) (n int, err error) {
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

func (s mappedPtrCodec[T]) unmarshalData(id int, r stream.Reader) (v *T, n int, err error) {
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

func pointerID(ptr unsafe.Pointer, typ reflect.Type, mp *binco.PointerMap) (id int, newOne bool) {
	id, pst := mp.Get(ptr, typ)
	if !pst {
		id = mp.Put(ptr, typ)
		newOne = true
	}
	return
}

// WrapPointer returns a serializer that clears the pointer maps around every operation, so identifiers start at zero for each value.
//
// The maps are cleared in place instead of being reallocated, and both are
// reset: clearing only one of them would leave stale identifiers behind. An
// inner codec must not be used on its own, because Size and Marshal assign the
// identifiers that the next call expects to start from zero.
func WrapPointer[T any](ptrMap *binco.PointerMap, revPointerMap *binco.ReversePointerMap,
	serializer stream.Serializer[T],
) stream.Serializer[T] {
	return pointerScope[T]{ptrMap, revPointerMap, serializer}
}

type pointerScope[T any] struct {
	ptrMap        *binco.PointerMap
	revPointerMap *binco.ReversePointerMap
	serializer    stream.Serializer[T]
}

func (p pointerScope[T]) Marshal(v T, w stream.Writer) (n int, err error) {
	defer p.ptrMap.Clear()
	return p.serializer.Marshal(v, w)
}

func (p pointerScope[T]) Unmarshal(r stream.Reader) (t T, n int, err error) {
	defer p.revPointerMap.Clear()
	return p.serializer.Unmarshal(r)
}

func (p pointerScope[T]) Size(v T) int {
	defer p.ptrMap.Clear()
	return p.serializer.Size(v)
}

func (p pointerScope[T]) Skip(r stream.Reader) (n int, err error) {
	defer p.revPointerMap.Clear()
	return p.serializer.Skip(r)
}
