package binco

import (
	"reflect"
	"unsafe"
)

// PointerFlag is the one-byte tag that introduces a pointer.
type PointerFlag byte

// The pointer flags: PointerNotNil is followed by the value, PointerNil ends the pointer, and PointerMapping is followed by a pointer identifier.
const (
	// PointerNotNil means that the pointer is not nil and its value follows.
	PointerNotNil PointerFlag = iota
	// PointerNil means that the pointer is nil.
	PointerNil
	// PointerMapping means that the pointer is encoded by reference: a positive
	// integer pointer ID follows, and the pointed-to data is present only the
	// first time the ID occurs.
	PointerMapping
)

// PointerKey identifies a pointer together with the type of the value it points to.
//
// The type is part of the key on purpose. Two pointers to different types can
// share an address (a struct and its first field, or any two zero-size values),
// and a pointer table keyed by the address alone would then hand the second
// value the identifier of the first one and decode it as the wrong type.
type PointerKey struct {
	Pointer unsafe.Pointer
	Type    reflect.Type
}

// NewPointerMap returns an empty map from pointer to identifier.
func NewPointerMap() *PointerMap {
	return &PointerMap{
		ids: make(map[PointerKey]int),
	}
}

// PointerMap hands out increasing identifiers for pointers while a value is encoded.
//
// A PointerMap is stateful: it is reset by PointerMap.Clear (or by
// values.WrapPointer) between values and is not safe for concurrent use.
type PointerMap struct {
	next int
	ids  map[PointerKey]int
}

// Put stores the pointer and its type and returns the identifier assigned to
// them.
func (m *PointerMap) Put(ptr unsafe.Pointer, typ reflect.Type) (key int) {
	key = m.next
	m.ids[PointerKey{Pointer: ptr, Type: typ}] = key
	m.next++
	return
}

// Get reports the identifier of the pointer, if this exact pointer and type
// have been stored.
func (m *PointerMap) Get(ptr unsafe.Pointer, typ reflect.Type) (key int, pst bool) {
	key, pst = m.ids[PointerKey{Pointer: ptr, Type: typ}]
	return
}

// Len reports how many pointers have been stored.
func (m *PointerMap) Len() int {
	return len(m.ids)
}

// Next reports the identifier the next Put will assign.
func (m *PointerMap) Next() int {
	return m.next
}

// Clear forgets every pointer and restarts the identifiers at zero.
func (m *PointerMap) Clear() {
	clear(m.ids)
	m.next = 0
}

// PointerEntry is one entry of a ReversePointerMap: the pointer that was decoded and
// the type it was decoded as.
type PointerEntry struct {
	Pointer unsafe.Pointer
	Type    reflect.Type
}

// NewReversePointerMap returns an empty map from identifier to pointer.
func NewReversePointerMap() *ReversePointerMap {
	return &ReversePointerMap{
		ptrs: make(map[int]PointerEntry),
	}
}

// ReversePointerMap resolves identifiers back to pointers while a value is decoded.
//
// Like PointerMap it is stateful and not safe for concurrent use.
type ReversePointerMap struct {
	ptrs  map[int]PointerEntry
	depth Depth
}

// Put stores ptr under key together with the type it was decoded as.
func (mp *ReversePointerMap) Put(key int, ptr unsafe.Pointer, typ reflect.Type) {
	mp.ptrs[key] = PointerEntry{Pointer: ptr, Type: typ}
}

// Get reports the pointer stored under key, the type it was decoded as, and
// whether the key is known.
func (mp *ReversePointerMap) Get(key int) (ptr unsafe.Pointer, typ reflect.Type, pst bool) {
	entry, pst := mp.ptrs[key]
	return entry.Pointer, entry.Type, pst
}

// Len reports how many pointers have been stored.
func (mp *ReversePointerMap) Len() int {
	return len(mp.ptrs)
}

// Enter records one level of reference nesting.
//
// The counter lives on the map because every codec in one decode shares it, so
// the limit applies to the whole value rather than to each codec separately.
func (mp *ReversePointerMap) Enter() error {
	return mp.depth.Enter()
}

// Leave ends one level of reference nesting.
func (mp *ReversePointerMap) Leave() {
	mp.depth.Leave()
}

// Clear forgets every pointer and resets the nesting counter.
func (mp *ReversePointerMap) Clear() {
	clear(mp.ptrs)
	mp.depth.Reset()
}
