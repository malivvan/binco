package pointer

import (
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream"
)

// Wrap returns a serializer that clears the pointer maps around every operation, so identifiers start at zero for each values.
//
// The maps are cleared in place instead of being reallocated, and both are
// reset: clearing only one of them would leave stale identifiers behind.
func Wrap[T any](ptrMap *binco.PointerMap, revPointerMap *binco.ReversePointerMap,
	serializer stream.Serializer[T],
) scope[T] {
	return scope[T]{ptrMap, revPointerMap, serializer}
}

type scope[T any] struct {
	ptrMap        *binco.PointerMap
	revPointerMap *binco.ReversePointerMap
	serializer    stream.Serializer[T]
}

func (p scope[T]) Marshal(v T, w stream.Writer) (n int, err error) {
	defer p.ptrMap.Clear()
	return p.serializer.Marshal(v, w)
}

func (p scope[T]) Unmarshal(r stream.Reader) (t T, n int, err error) {
	defer p.revPointerMap.Clear()
	return p.serializer.Unmarshal(r)
}

func (p scope[T]) Size(v T) int {
	defer p.ptrMap.Clear()
	return p.serializer.Size(v)
}

func (p scope[T]) Skip(r stream.Reader) (n int, err error) {
	defer p.revPointerMap.Clear()
	return p.serializer.Skip(r)
}
