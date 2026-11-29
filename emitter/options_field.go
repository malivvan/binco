package emitter

// FieldOptions holds the codec options and the ignore flag of a field.
type FieldOptions struct {
	Type   TypeOptions
	Ignore bool
}

// FieldOption changes one field of FieldOptions.
type FieldOption func(o *FieldOptions)

// WithFieldIgnore keeps the field out of the payload.
func WithFieldIgnore() FieldOption {
	return func(o *FieldOptions) {
		o.Ignore = true
	}
}

// WithFieldType applies type options to the field.
func WithFieldType(opts ...TypeOption) FieldOption {
	return func(o *FieldOptions) {
		ApplyTypeOptions(&o.Type, opts...)
	}
}

// ApplyFieldOptions runs opts in order, skipping nil entries.
func ApplyFieldOptions(o *FieldOptions, opts ...FieldOption) {
	for _, opt := range opts {
		if opt != nil {
			opt(o)
		}
	}
}
