package values

import (
	"fmt"
	"sort"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream"
	mapopts "github.com/malivvan/binco/stream/config/map"
	"github.com/malivvan/binco/stream/varint"
)

// NewMapSerializer returns a map serializer that encodes keys with keySerializer and values with valueSerializer.
//
// Length, key and value validators passed through opts are honoured.
//
// T must be comparable, and a key type that is an interface must not be able to
// hold a value that is not comparable: decoding such a key panics inside the map
// assignment. The generator rejects map[any]T for that reason; a hand-written
// union key codec has to make the same choice.
func NewMapSerializer[T comparable, V any](keySerializer stream.Serializer[T],
	valueSerializer stream.Serializer[V], opts ...mapopts.SetOption[T, V],
) stream.Serializer[map[T]V] {
	o := mapopts.Options[T, V]{}
	mapopts.Apply(opts, &o)
	return newMapSerializer(newDictCodec(keySerializer, valueSerializer, o), o)
}

// newMapSerializer wraps the plain codec when any validator is set.
func newMapSerializer[T comparable, V any](dict dictCodec[T, V],
	o mapopts.Options[T, V],
) stream.Serializer[map[T]V] {
	if o.LenVl == nil && o.KeyVl == nil && o.ValueVl == nil {
		return dict
	}
	return checkedDict[T, V]{
		dictCodec: dict,
		lenVl:     o.LenVl,
		keyVl:     o.KeyVl,
		valueVl:   o.ValueVl,
	}
}

// NewSortedMapSerializer is NewMapSerializer with a deterministic byte order.
//
// A Go map iterates in a random order, so the default codec produces a
// different payload for the same value on every run. This serializer sorts the
// entries by their encoded key bytes before writing them; the wire format is
// otherwise identical and decodes with any map codec.
func NewSortedMapSerializer[T comparable, V any](keySerializer stream.Serializer[T],
	valueSerializer stream.Serializer[V], opts ...mapopts.SetOption[T, V],
) stream.Serializer[map[T]V] {
	o := mapopts.Options[T, V]{}
	mapopts.Apply(opts, &o)

	dict := newDictCodec(keySerializer, valueSerializer, o)
	return sortedDictCodec[T, V]{
		serializer: newMapSerializer(dict, o),
		key:        keySerializer,
		value:      valueSerializer,
		lenSer:     dict.lenSerializer,
	}
}

type sortedDictCodec[T comparable, V any] struct {
	serializer stream.Serializer[map[T]V]
	key        stream.Serializer[T]
	value      stream.Serializer[V]
	lenSer     stream.Serializer[int]
}

type dictEntry struct {
	key   []byte
	value []byte
}

// encodeBuffer marshals one map entry into a buffer of exactly the size its
// serializer reported.
//
// An element serializer that fails or writes a different number of bytes than it
// reported would shift every following entry, so the error is returned to the
// caller (or, for the size mismatch, reported as one) rather than written out as
// a corrupt payload.
func encodeBuffer(size int, marshal func(*stream.SliceWriter) (int, error)) ([]byte, error) {
	w := stream.NewSliceWriter(make([]byte, size))
	n, err := marshal(w)
	if err != nil {
		return nil, err
	}
	if n != size {
		return nil, fmt.Errorf("%w: serializer wrote %d of %d bytes", binco.ErrWrongSize, n, size)
	}
	return w.Buf[:n], nil
}

func (s sortedDictCodec[T, V]) Marshal(v map[T]V, w stream.Writer) (n int, err error) {
	entries := make([]dictEntry, 0, len(v))
	for k, val := range v {
		kb, encodeErr := encodeBuffer(s.key.Size(k), func(buf *stream.SliceWriter) (int, error) {
			return s.key.Marshal(k, buf)
		})
		if encodeErr != nil {
			return 0, encodeErr
		}
		vb, encodeErr := encodeBuffer(s.value.Size(val), func(buf *stream.SliceWriter) (int, error) {
			return s.value.Marshal(val, buf)
		})
		if encodeErr != nil {
			return 0, encodeErr
		}
		entries = append(entries, dictEntry{key: kb, value: vb})
	}
	sort.Slice(entries, func(i, j int) bool {
		return string(entries[i].key) < string(entries[j].key)
	})
	n, err = s.lenSer.Marshal(len(v), w)
	if err != nil {
		return
	}
	var n1 int
	for _, e := range entries {
		n1, err = w.Write(e.key)
		n += n1
		if err != nil {
			return
		}
		n1, err = w.Write(e.value)
		n += n1
		if err != nil {
			return
		}
	}
	return
}

func (s sortedDictCodec[T, V]) Unmarshal(r stream.Reader) (map[T]V, int, error) {
	return s.serializer.Unmarshal(r)
}

func (s sortedDictCodec[T, V]) Size(v map[T]V) (size int) {
	return s.serializer.Size(v)
}

func (s sortedDictCodec[T, V]) Skip(r stream.Reader) (int, error) {
	return s.serializer.Skip(r)
}

func newDictCodec[T comparable, V any](keySerializer stream.Serializer[T],
	valueSerializer stream.Serializer[V], o mapopts.Options[T, V],
) dictCodec[T, V] {
	var lenSerializer stream.Serializer[int] = varint.PositiveInt
	if o.LenSerializer != nil {
		lenSerializer = o.LenSerializer
	}
	return dictCodec[T, V]{lenSerializer, keySerializer, valueSerializer}
}

type dictCodec[T comparable, V any] struct {
	lenSerializer stream.Serializer[int]
	keySerializer stream.Serializer[T]
	valSerializer stream.Serializer[V]
}

func (s dictCodec[T, V]) Marshal(v map[T]V, w stream.Writer) (n int, err error) {
	n, err = s.lenSerializer.Marshal(len(v), w)
	if err != nil {
		return
	}
	var n1 int
	for k, v := range v {
		n1, err = s.keySerializer.Marshal(k, w)
		n += n1
		if err != nil {
			return
		}
		n1, err = s.valSerializer.Marshal(v, w)
		n += n1
		if err != nil {
			return
		}
	}
	return
}

func (s dictCodec[T, V]) Unmarshal(r stream.Reader) (v map[T]V, n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(r)
	if err != nil {
		return
	}
	if length < 0 {
		return nil, n, binco.ErrNegativeLength
	}
	return s.unmarshalPairs(r, n, length, nil, nil, nil)
}

// unmarshalPairs decodes length key/value pairs. The validators may be nil.
//
// A pair that consumes no input stops the loop: further pairs cannot make
// progress, so the declared length would only spin.
func (s dictCodec[T, V]) unmarshalPairs(r stream.Reader, n, length int,
	lenVl binco.Validator[int], keyVl binco.Validator[T], valueVl binco.Validator[V],
) (v map[T]V, end int, err error) {
	if lenVl != nil {
		if err = lenVl.Validate(length); err != nil {
			return nil, n, err
		}
	}
	v = make(map[T]V, hintLength(length))
	var n1 int

	var k T

	var p V

	for range length {
		k, n1, err = s.keySerializer.Unmarshal(r)
		n += n1
		if err != nil {
			return nil, n, err
		}
		if keyVl != nil {
			if err = keyVl.Validate(k); err != nil {
				return nil, n, err
			}
		}
		keyLen := n1
		p, n1, err = s.valSerializer.Unmarshal(r)
		n += n1
		if err != nil {
			return nil, n, err
		}
		if valueVl != nil {
			if err = valueVl.Validate(p); err != nil {
				return nil, n, err
			}
		}
		v[k] = p
		if keyLen == 0 && n1 == 0 {
			if length > binco.MaxZeroSizeElements {
				return nil, n, binco.ErrTooLargeLength
			}
			return v, n, nil
		}
	}
	return v, n, nil
}

func (s dictCodec[T, V]) Size(v map[T]V) (size int) {
	size = s.lenSerializer.Size(len(v))
	for k, v := range v {
		size += s.keySerializer.Size(k)
		size += s.valSerializer.Size(v)
	}
	return
}

func (s dictCodec[T, V]) Skip(r stream.Reader) (n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(r)
	if err != nil {
		return
	}
	if length < 0 {
		return n, binco.ErrNegativeLength
	}
	var n1 int
	for range length {
		n1, err = s.keySerializer.Skip(r)
		n += n1
		if err != nil {
			return
		}
		keyLen := n1
		n1, err = s.valSerializer.Skip(r)
		n += n1
		if err != nil {
			return
		}
		if keyLen == 0 && n1 == 0 {
			if length > binco.MaxZeroSizeElements {
				return n, binco.ErrTooLargeLength
			}
			return
		}
	}
	return
}

type checkedDict[T comparable, V any] struct {
	dictCodec[T, V]
	lenVl   binco.Validator[int]
	keyVl   binco.Validator[T]
	valueVl binco.Validator[V]
}

func (s checkedDict[T, V]) Unmarshal(r stream.Reader) (v map[T]V, n int,
	err error,
) {
	length, n, err := s.lenSerializer.Unmarshal(r)
	if err != nil {
		return
	}
	if length < 0 {
		return nil, n, binco.ErrNegativeLength
	}
	return s.unmarshalPairs(r, n, length, s.lenVl, s.keyVl, s.valueVl)
}

// UnmarshalBudget decodes a map, charging entries and nested values.
func (s dictCodec[T, V]) UnmarshalBudget(r stream.Reader, budget *binco.Budget) (v map[T]V, n int, err error) {
	return s.unmarshalPairsBudget(r, budget, nil, nil, nil)
}

// SkipBudget advances over a map, charging entries.
func (s dictCodec[T, V]) SkipBudget(r stream.Reader, budget *binco.Budget) (n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(r)
	if err != nil {
		return
	}
	if length < 0 {
		return n, binco.ErrNegativeLength
	}
	if err = budget.AddElems(length); err != nil {
		return n, err
	}
	var n1 int
	for range length {
		n1, err = stream.SkipBudget(s.keySerializer, r, budget)
		n += n1
		if err != nil {
			return
		}
		keyLen := n1
		n1, err = stream.SkipBudget(s.valSerializer, r, budget)
		n += n1
		if err != nil {
			return
		}
		if keyLen == 0 && n1 == 0 {
			if length > binco.MaxZeroSizeElements {
				return n, binco.ErrTooLargeLength
			}
			return n, nil
		}
	}
	return
}

func (s dictCodec[T, V]) unmarshalPairsBudget(r stream.Reader, budget *binco.Budget,
	lenVl binco.Validator[int], keyVl binco.Validator[T], valueVl binco.Validator[V],
) (v map[T]V, n int, err error) {
	length, n, err := s.lenSerializer.Unmarshal(r)
	if err != nil {
		return
	}
	if length < 0 {
		return nil, n, binco.ErrNegativeLength
	}
	if lenVl != nil {
		if err = lenVl.Validate(length); err != nil {
			return nil, n, err
		}
	}
	if err = budget.AddElems(length); err != nil {
		return nil, n, err
	}
	v = make(map[T]V, hintLength(length))
	var k T
	var val V
	var n1 int
	for range length {
		k, n1, err = stream.UnmarshalBudget(s.keySerializer, r, budget)
		n += n1
		if err != nil {
			return nil, n, err
		}
		if keyVl != nil {
			if err = keyVl.Validate(k); err != nil {
				return nil, n, err
			}
		}
		keyLen := n1
		val, n1, err = stream.UnmarshalBudget(s.valSerializer, r, budget)
		n += n1
		if err != nil {
			return nil, n, err
		}
		if valueVl != nil {
			if err = valueVl.Validate(val); err != nil {
				return nil, n, err
			}
		}
		v[k] = val
		if keyLen == 0 && n1 == 0 {
			if length > binco.MaxZeroSizeElements {
				return nil, n, binco.ErrTooLargeLength
			}
			return v, n, nil
		}
	}
	return v, n, nil
}

// UnmarshalBudget decodes a validated map, charging entries.
func (s checkedDict[T, V]) UnmarshalBudget(r stream.Reader, budget *binco.Budget) (v map[T]V, n int, err error) {
	return s.unmarshalPairsBudget(r, budget, s.lenVl, s.keyVl, s.valueVl)
}

// UnmarshalBudget delegates to the wrapped map serializer.
func (s sortedDictCodec[T, V]) UnmarshalBudget(r stream.Reader, budget *binco.Budget) (map[T]V, int, error) {
	return stream.UnmarshalBudget(s.serializer, r, budget)
}

// SkipBudget delegates to the wrapped map serializer.
func (s sortedDictCodec[T, V]) SkipBudget(r stream.Reader, budget *binco.Budget) (int, error) {
	return stream.SkipBudget(s.serializer, r, budget)
}
