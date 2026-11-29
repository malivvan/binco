// Package bslopts provides options for the wire byte slice serializer.
package bslopts

import (
	"github.com/malivvan/binco"
	"github.com/malivvan/binco/wire"
)

// Options for the byte slice serializer.
// Options collects the codecs and validators a serializer accepts.
type Options struct {
	LenSerializer wire.Serializer[int]
	LenVl         binco.Validator[int]
}

// The wire constructors honour every validator set here; use
// WithLenValidator to reject implausible input while decoding.
// SetOption changes one field of Options.
type SetOption func(o *Options)

// WithLenSerializer replaces the codec used for the length.
func WithLenSerializer(lenSerializer wire.Serializer[int]) SetOption {
	return func(o *Options) { o.LenSerializer = lenSerializer }
}

// WithLenValidator sets the validator called with the decoded length.
func WithLenValidator(lenVl binco.Validator[int]) SetOption {
	return func(o *Options) { o.LenVl = lenVl }
}

// Apply runs opts in order, skipping nil entries.
func Apply(opts []SetOption, o *Options) {
	for i := range opts {
		if opts[i] != nil {
			opts[i](o)
		}
	}
}
