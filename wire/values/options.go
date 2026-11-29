package values

import (
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/wire"
)

// This file holds the options of every container and text serializer. Each kind
// has its own option type and its own With… constructors, so a set of options
// is always applied to the serializer it was written for.

// ArrayOptions collects the codecs and validators an array serializer accepts.
type ArrayOptions[T any] struct {
	LenSerializer wire.Serializer[int]
	ElemValidator binco.Validator[T]
}

// ArraySetOption changes one field of ArrayOptions.
type ArraySetOption[T any] func(o *ArrayOptions[T])

// WithArrayLenSerializer replaces the codec used for the length.
func WithArrayLenSerializer[T any](lenSerializer wire.Serializer[int]) ArraySetOption[T] {
	return func(o *ArrayOptions[T]) { o.LenSerializer = lenSerializer }
}

// WithArrayElemValidator sets the validator called with every decoded element.
func WithArrayElemValidator[T any](elemValidator binco.Validator[T]) ArraySetOption[T] {
	return func(o *ArrayOptions[T]) { o.ElemValidator = elemValidator }
}

// ApplyArrayOptions runs opts in order, skipping nil entries.
func ApplyArrayOptions[T any](opts []ArraySetOption[T], o *ArrayOptions[T]) {
	for i := range opts {
		if opts[i] != nil {
			opts[i](o)
		}
	}
}

// BytesOptions collects the codecs and validators a byte slice serializer
// accepts.
type BytesOptions struct {
	LenSerializer wire.Serializer[int]
	LenValidator  binco.Validator[int]
}

// BytesSetOption changes one field of BytesOptions.
type BytesSetOption func(o *BytesOptions)

// WithBytesLenSerializer replaces the codec used for the length.
func WithBytesLenSerializer(lenSerializer wire.Serializer[int]) BytesSetOption {
	return func(o *BytesOptions) { o.LenSerializer = lenSerializer }
}

// WithBytesLenValidator sets the validator called with the decoded length.
func WithBytesLenValidator(lenValidator binco.Validator[int]) BytesSetOption {
	return func(o *BytesOptions) { o.LenValidator = lenValidator }
}

// ApplyBytesOptions runs opts in order, skipping nil entries.
func ApplyBytesOptions(opts []BytesSetOption, o *BytesOptions) {
	for i := range opts {
		if opts[i] != nil {
			opts[i](o)
		}
	}
}

// MapOptions collects the codecs and validators a map serializer accepts.
type MapOptions[T, V any] struct {
	LenSerializer  wire.Serializer[int]
	LenValidator   binco.Validator[int]
	KeyValidator   binco.Validator[T]
	ValueValidator binco.Validator[V]
}

// MapSetOption changes one field of MapOptions.
type MapSetOption[T, V any] func(o *MapOptions[T, V])

// WithMapLenSerializer replaces the codec used for the length.
func WithMapLenSerializer[T, V any](lenSerializer wire.Serializer[int]) MapSetOption[T, V] {
	return func(o *MapOptions[T, V]) { o.LenSerializer = lenSerializer }
}

// WithMapLenValidator sets the validator called with the decoded length.
func WithMapLenValidator[T, V any](lenValidator binco.Validator[int]) MapSetOption[T, V] {
	return func(o *MapOptions[T, V]) { o.LenValidator = lenValidator }
}

// WithMapKeyValidator sets the validator called with every decoded key.
func WithMapKeyValidator[T, V any](keyValidator binco.Validator[T]) MapSetOption[T, V] {
	return func(o *MapOptions[T, V]) { o.KeyValidator = keyValidator }
}

// WithMapValueValidator sets the validator called with every decoded value.
func WithMapValueValidator[T, V any](valueValidator binco.Validator[V]) MapSetOption[T, V] {
	return func(o *MapOptions[T, V]) { o.ValueValidator = valueValidator }
}

// ApplyMapOptions runs opts in order, skipping nil entries.
func ApplyMapOptions[T, V any](opts []MapSetOption[T, V], o *MapOptions[T, V]) {
	for i := range opts {
		if opts[i] != nil {
			opts[i](o)
		}
	}
}

// SliceOptions collects the codecs and validators a slice serializer accepts.
type SliceOptions[T any] struct {
	LenSerializer wire.Serializer[int]
	LenValidator  binco.Validator[int]
	ElemValidator binco.Validator[T]
}

// SliceSetOption changes one field of SliceOptions.
type SliceSetOption[T any] func(o *SliceOptions[T])

// WithSliceLenSerializer replaces the codec used for the length.
func WithSliceLenSerializer[T any](lenSerializer wire.Serializer[int]) SliceSetOption[T] {
	return func(o *SliceOptions[T]) { o.LenSerializer = lenSerializer }
}

// WithSliceLenValidator sets the validator called with the decoded length.
func WithSliceLenValidator[T any](lenValidator binco.Validator[int]) SliceSetOption[T] {
	return func(o *SliceOptions[T]) { o.LenValidator = lenValidator }
}

// WithSliceElemValidator sets the validator called with every decoded element.
func WithSliceElemValidator[T any](elemValidator binco.Validator[T]) SliceSetOption[T] {
	return func(o *SliceOptions[T]) { o.ElemValidator = elemValidator }
}

// ApplySliceOptions runs opts in order, skipping nil entries.
func ApplySliceOptions[T any](opts []SliceSetOption[T], o *SliceOptions[T]) {
	for i := range opts {
		if opts[i] != nil {
			opts[i](o)
		}
	}
}

// StringOptions collects the codecs and validators a string serializer accepts.
type StringOptions struct {
	LenSerializer wire.Serializer[int]
	LenValidator  binco.Validator[int]
}

// StringSetOption changes one field of StringOptions.
type StringSetOption func(o *StringOptions)

// WithStringLenSerializer replaces the codec used for the length.
func WithStringLenSerializer(lenSerializer wire.Serializer[int]) StringSetOption {
	return func(o *StringOptions) { o.LenSerializer = lenSerializer }
}

// WithStringLenValidator sets the validator called with the decoded length.
func WithStringLenValidator(lenValidator binco.Validator[int]) StringSetOption {
	return func(o *StringOptions) { o.LenValidator = lenValidator }
}

// ApplyStringOptions runs opts in order, skipping nil entries.
func ApplyStringOptions(opts []StringSetOption, o *StringOptions) {
	for i := range opts {
		if opts[i] != nil {
			opts[i](o)
		}
	}
}
