package binco

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"strings"
)

// MaxTypeIDSize is the widest type identifier the codecs accept.
//
// The generator emits 4 (XXH32), 8 (XXH3-64), 16 (XXH3-128) or 32
// (HighwayHash-256) byte identifiers. Widening this constant is a
// stream-format change.
const MaxTypeIDSize = 32

// Type identifies the type of a payload.
//
// It is the digest of the type's canonical identity, written as a
// length-prefixed byte string in front of the data. The zero value (nil or an
// empty slice) is reserved for a nil interface value and is not a valid
// identifier for values.TypeID.
//
// A Type is a byte slice, so it is not comparable with == and cannot be a map
// key. Use Equal, and key maps by Hex() or string(t) when one is needed. Treat
// a Type returned by an API as read-only; constructors and accessors copy.
type Type []byte

// NewType returns a copy of b as a Type.
func NewType(b []byte) Type {
	if len(b) == 0 {
		return nil
	}
	return append(Type(nil), b...)
}

// TypeFromHex parses a hexadecimal type identifier. It accepts an optional 0x
// or 0X prefix, requires an even number of digits and at least one byte, and
// rejects identifiers longer than MaxTypeIDSize.
func TypeFromHex(s string) (Type, error) {
	s = strings.TrimPrefix(s, "0x")
	s = strings.TrimPrefix(s, "0X")
	if s == "" {
		return nil, fmt.Errorf("%w: empty type identifier", ErrWrongFormat)
	}
	if len(s)%2 != 0 {
		return nil, fmt.Errorf("%w: type identifier %q has an odd number of hex digits", ErrWrongFormat, s)
	}
	b, err := hex.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrWrongFormat, err)
	}
	if len(b) > MaxTypeIDSize {
		return nil, fmt.Errorf("%w: type identifier is %d bytes, maximum is %d",
			ErrTooLargeLength, len(b), MaxTypeIDSize)
	}
	return Type(b), nil
}

// MustTypeFromHex is TypeFromHex, panicking on error.
func MustTypeFromHex(s string) Type {
	t, err := TypeFromHex(s)
	if err != nil {
		panic(err)
	}
	return t
}

// Clone returns a copy of t, or nil when t is empty.
func (t Type) Clone() Type { return NewType(t) }

// Equal reports whether t and u hold the same identifier bytes.
func (t Type) Equal(u Type) bool { return bytes.Equal(t, u) }

// IsZero reports whether t is the reserved empty identifier.
func (t Type) IsZero() bool { return len(t) == 0 }

// Hex returns the lowercase hexadecimal spelling of t, without a prefix.
func (t Type) Hex() string { return hex.EncodeToString(t) }

// String returns "0x" followed by Hex, or "<nil>" for the reserved empty
// identifier.
func (t Type) String() string {
	if len(t) == 0 {
		return "<nil>"
	}
	return "0x" + t.Hex()
}

// GoLiteral returns a Go expression of type binco.Type holding t, such as
// "binco.Type{0x01, 0x02}". The generator uses it for generated identifiers.
func (t Type) GoLiteral() string {
	if len(t) == 0 {
		return "binco.Type(nil)"
	}
	var b strings.Builder
	b.WriteString("binco.Type{")
	for i, c := range t {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "0x%02x", c)
	}
	b.WriteString("}")
	return b.String()
}
