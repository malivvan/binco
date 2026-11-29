package values

import (
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/stream"
)

// This file holds the configuration of every container and text serializer. A
// constructor takes a pointer to the one config of its own kind, so a config is
// always applied to the serializer it was written for. A nil config selects
// every default and a nil field keeps the default, so the zero config and a nil
// pointer mean the same thing.

// ArrayConfig configures an array serializer.
type ArrayConfig[T any] struct {
	// LenSerializer replaces the codec used for the length.
	LenSerializer stream.Serializer[int]
	// ElemValidator is called with every decoded element.
	ElemValidator binco.Validator[T]
}

// BytesConfig configures a byte slice serializer.
type BytesConfig struct {
	// LenSerializer replaces the codec used for the length.
	LenSerializer stream.Serializer[int]
	// LenValidator is called with the decoded length.
	LenValidator binco.Validator[int]
}

// MapConfig configures a map serializer.
type MapConfig[T, V any] struct {
	// LenSerializer replaces the codec used for the length.
	LenSerializer stream.Serializer[int]
	// LenValidator is called with the decoded length.
	LenValidator binco.Validator[int]
	// KeyValidator is called with every decoded key.
	KeyValidator binco.Validator[T]
	// ValueValidator is called with every decoded value.
	ValueValidator binco.Validator[V]
}

// SliceConfig configures a slice serializer.
type SliceConfig[T any] struct {
	// LenSerializer replaces the codec used for the length.
	LenSerializer stream.Serializer[int]
	// LenValidator is called with the decoded length.
	LenValidator binco.Validator[int]
	// ElemValidator is called with every decoded element.
	ElemValidator binco.Validator[T]
}

// StringConfig configures a string serializer.
type StringConfig struct {
	// LenSerializer replaces the codec used for the length.
	LenSerializer stream.Serializer[int]
	// LenValidator is called with the decoded length.
	LenValidator binco.Validator[int]
}

// configOf returns the config a constructor applies; a nil pointer selects
// every default.
func configOf[C any](conf *C) C {
	if conf == nil {
		var zero C
		return zero
	}
	return *conf
}
