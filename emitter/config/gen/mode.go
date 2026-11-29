package genopts

// Mode selects the codec family the generator emits.
type Mode int

const (
	// ModeSafe selects the copying codecs (the generator default).
	ModeSafe Mode = iota
	// ModeUnsafe selects the zero-copy codecs.
	ModeUnsafe
	// ModeNotUnsafe selects the zero-copy codecs with the copying string codec.
	ModeNotUnsafe
)
