package emitter

import (
	"errors"
	"reflect"
)

// VersionOptions lists the versions of a type.
//
// Exactly one version must be the current one; every other version needs a
// migration function with the same name.
type VersionOptions struct {
	Versions []Version
}

// ValidateVersionOptions reports a missing or duplicated current version.
func ValidateVersionOptions(o *VersionOptions) error {
	current := 0
	for _, v := range o.Versions {
		if v.Migration == "" {
			current++
		}
	}
	switch {
	case current == 0:
		return errors.New("no current version found")
	case current > 1:
		return errors.New("multiple current versions found")
	}
	return nil
}

// Version is one representation of a type together with the function that converts it to the current one.
type Version struct {
	Type      reflect.Type
	Migration string
}

// VersionOption changes one field of VersionOptions.
type VersionOption func(o *VersionOptions)

// WithVersion adds an older version and the name of its migration function.
func WithVersion(t reflect.Type, migration string) VersionOption {
	return func(o *VersionOptions) {
		o.Versions = append(o.Versions, Version{
			Type:      t,
			Migration: migration,
		})
	}
}

// WithCurrentVersion adds the version the serializer writes.
func WithCurrentVersion(t reflect.Type) VersionOption {
	return func(o *VersionOptions) {
		o.Versions = append(o.Versions, Version{
			Type:      t,
			Migration: "",
		})
	}
}

// ApplyVersionOptions runs opts in order and validates the result.
func ApplyVersionOptions(o *VersionOptions, opts ...VersionOption) error {
	for _, opt := range opts {
		if opt != nil {
			opt(o)
		}
	}
	return ValidateVersionOptions(o)
}
