package values

import (
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream"
)

// This file holds the configuration of every container and text serializer. A
// constructor takes at most one config of its own kind, so a config is always
// applied to the serializer it was written for. A nil field keeps the default,
// which makes the zero config select every default.

// ArrayConfig configures an array serializer.
type ArrayConfig[T any] struct {
	// LenSerializer replaces the codec used for the length.
	LenSerializer stream.Serializer[int]
	// ElemValidator is called with every decoded element.
	ElemValidator binco.Validator[T]
}

// apply merges next into c; a non-nil field of next wins.
func (c ArrayConfig[T]) apply(next ArrayConfig[T]) ArrayConfig[T] {
	if next.LenSerializer != nil {
		c.LenSerializer = next.LenSerializer
	}
	if next.ElemValidator != nil {
		c.ElemValidator = next.ElemValidator
	}
	return c
}

// applyArrayConfigs merges cfgs in order; a later non-nil field wins.
func applyArrayConfigs[T any](cfgs []ArrayConfig[T]) ArrayConfig[T] {
	var cfg ArrayConfig[T]
	for _, c := range cfgs {
		cfg = cfg.apply(c)
	}
	return cfg
}

// BytesConfig configures a byte slice serializer.
type BytesConfig struct {
	// LenSerializer replaces the codec used for the length.
	LenSerializer stream.Serializer[int]
	// LenValidator is called with the decoded length.
	LenValidator binco.Validator[int]
}

// apply merges next into c; a non-nil field of next wins.
func (c BytesConfig) apply(next BytesConfig) BytesConfig {
	if next.LenSerializer != nil {
		c.LenSerializer = next.LenSerializer
	}
	if next.LenValidator != nil {
		c.LenValidator = next.LenValidator
	}
	return c
}

// applyBytesConfigs merges cfgs in order; a later non-nil field wins.
func applyBytesConfigs(cfgs []BytesConfig) BytesConfig {
	var cfg BytesConfig
	for _, c := range cfgs {
		cfg = cfg.apply(c)
	}
	return cfg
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

// apply merges next into c; a non-nil field of next wins.
func (c MapConfig[T, V]) apply(next MapConfig[T, V]) MapConfig[T, V] {
	if next.LenSerializer != nil {
		c.LenSerializer = next.LenSerializer
	}
	if next.LenValidator != nil {
		c.LenValidator = next.LenValidator
	}
	if next.KeyValidator != nil {
		c.KeyValidator = next.KeyValidator
	}
	if next.ValueValidator != nil {
		c.ValueValidator = next.ValueValidator
	}
	return c
}

// applyMapConfigs merges cfgs in order; a later non-nil field wins.
func applyMapConfigs[T, V any](cfgs []MapConfig[T, V]) MapConfig[T, V] {
	var cfg MapConfig[T, V]
	for _, c := range cfgs {
		cfg = cfg.apply(c)
	}
	return cfg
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

// apply merges next into c; a non-nil field of next wins.
func (c SliceConfig[T]) apply(next SliceConfig[T]) SliceConfig[T] {
	if next.LenSerializer != nil {
		c.LenSerializer = next.LenSerializer
	}
	if next.LenValidator != nil {
		c.LenValidator = next.LenValidator
	}
	if next.ElemValidator != nil {
		c.ElemValidator = next.ElemValidator
	}
	return c
}

// applySliceConfigs merges cfgs in order; a later non-nil field wins.
func applySliceConfigs[T any](cfgs []SliceConfig[T]) SliceConfig[T] {
	var cfg SliceConfig[T]
	for _, c := range cfgs {
		cfg = cfg.apply(c)
	}
	return cfg
}

// StringConfig configures a string serializer.
type StringConfig struct {
	// LenSerializer replaces the codec used for the length.
	LenSerializer stream.Serializer[int]
	// LenValidator is called with the decoded length.
	LenValidator binco.Validator[int]
}

// apply merges next into c; a non-nil field of next wins.
func (c StringConfig) apply(next StringConfig) StringConfig {
	if next.LenSerializer != nil {
		c.LenSerializer = next.LenSerializer
	}
	if next.LenValidator != nil {
		c.LenValidator = next.LenValidator
	}
	return c
}

// applyStringConfigs merges cfgs in order; a later non-nil field wins.
func applyStringConfigs(cfgs []StringConfig) StringConfig {
	var cfg StringConfig
	for _, c := range cfgs {
		cfg = cfg.apply(c)
	}
	return cfg
}
