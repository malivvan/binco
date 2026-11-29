package emitter

import (
	"reflect"
)

// InterfaceRegisterOptions collects the implementations passed to RegisterInterface.
type InterfaceRegisterOptions struct {
	StructImpls      []StructImpl
	DefinedTypeImpls []DefinedTypeImpl
	Marshaller       bool
}

// NewInterfaceRegisterOptions returns empty InterfaceRegisterOptions.
func NewInterfaceRegisterOptions() InterfaceRegisterOptions {
	return InterfaceRegisterOptions{
		StructImpls:      []StructImpl{},
		DefinedTypeImpls: []DefinedTypeImpl{},
	}
}

// StructImpl is a struct implementation together with its options.
type StructImpl struct {
	Type reflect.Type
	Opts []StructOption
}

// DefinedTypeImpl is a defined-type implementation together with its options.
type DefinedTypeImpl struct {
	Type reflect.Type
	Opts []TypeOption
}

// InterfaceRegisterOption changes one field of InterfaceRegisterOptions.
type InterfaceRegisterOption func(o *InterfaceRegisterOptions)

// WithStructImpl registers a struct implementation.
func WithStructImpl(t reflect.Type, opts ...StructOption) InterfaceRegisterOption {
	impl := StructImpl{Type: t, Opts: opts}
	return func(o *InterfaceRegisterOptions) {
		o.StructImpls = append(o.StructImpls, impl)
	}
}

// WithDefinedTypeImpl registers a defined-type implementation.
func WithDefinedTypeImpl(t reflect.Type, opts ...TypeOption) InterfaceRegisterOption {
	impl := DefinedTypeImpl{Type: t, Opts: opts}
	return func(o *InterfaceRegisterOptions) {
		o.DefinedTypeImpls = append(o.DefinedTypeImpls, impl)
	}
}

// WithRegisterMarshaller delegates marshalling to the value instead of switching over the implementations.
func WithRegisterMarshaller() InterfaceRegisterOption {
	return func(o *InterfaceRegisterOptions) {
		o.Marshaller = true
	}
}

// ApplyInterfaceRegisterOptions runs opts in order, skipping nil entries.
func ApplyInterfaceRegisterOptions(o *InterfaceRegisterOptions, opts ...InterfaceRegisterOption) {
	for i := range opts {
		if opts[i] != nil {
			opts[i](o)
		}
	}
}
