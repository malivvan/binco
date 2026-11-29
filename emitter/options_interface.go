package emitter

import (
	"reflect"
)

// InterfaceOptions lists the implementations of an interface.
type InterfaceOptions struct {
	Impls      []reflect.Type
	Marshaller bool
}

// InterfaceOption changes one field of InterfaceOptions.
type InterfaceOption func(o *InterfaceOptions)

// WithInterfaceImpl registers one implementation type.
func WithInterfaceImpl(impl reflect.Type) InterfaceOption {
	return WithInterfaceImpls(impl)
}

// WithMarshaller delegates marshalling to the value instead of switching over the implementations.
func WithMarshaller() InterfaceOption {
	return func(o *InterfaceOptions) {
		o.Marshaller = true
	}
}

// WithInterfaceImpls registers several implementation types.
func WithInterfaceImpls(impls ...reflect.Type) InterfaceOption {
	return func(o *InterfaceOptions) {
		o.Impls = append(o.Impls, impls...)
	}
}

// ApplyInterfaceOptions runs opts in order, skipping nil entries.
func ApplyInterfaceOptions(o *InterfaceOptions, opts ...InterfaceOption) {
	for _, opt := range opts {
		if opt != nil {
			opt(o)
		}
	}
}
