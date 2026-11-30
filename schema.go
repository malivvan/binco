package binco

import (
	"encoding/hex"
	"fmt"
)

// SchemaHashSize is the length of the ASCII hexadecimal SHA-256
// hash prefix written by NewSchemaSerializer.
const SchemaHashSize = 64

// NewSchemaSerializer wraps s with an opt-in schema envelope: every payload is
// prefixed by hash, the generated <Type>Hash constant, and a
// decode whose prefix differs fails with ErrSchemaMismatch.
//
// An invalid hash is a programming error; the constructor panics with
// ErrWrongFormat. Existing codecs are unchanged: the envelope is opt-in and
// adds 64 bytes.
func NewSchemaSerializer[T any](hash string, s Serializer[T]) Serializer[T] {
	if err := ValidateSchemaHash(hash); err != nil {
		panic(err)
	}
	return schemaSerializer[T]{hash: hash, payload: s}
}

// ValidateSchemaHash checks that s is a 64-character hexadecimal string.
func ValidateSchemaHash(s string) error {
	if len(s) != SchemaHashSize {
		return fmt.Errorf("%w: schema hash has %d characters, want %d", ErrWrongFormat, len(s), SchemaHashSize)
	}
	if _, err := hex.DecodeString(s); err != nil {
		return fmt.Errorf("%w: schema hash is not hexadecimal: %v", ErrWrongFormat, err)
	}
	return nil
}

type schemaSerializer[T any] struct {
	hash    string
	payload Serializer[T]
}

func (s schemaSerializer[T]) Marshal(v T, bs []byte) (n int) {
	CheckWrite(bs, 0, SchemaHashSize)
	copy(bs, s.hash)
	n = SchemaHashSize + s.payload.Marshal(v, bs[SchemaHashSize:])
	checkWritten("schema payload", s.payload.Size(v), n-SchemaHashSize)
	return
}

func (s schemaSerializer[T]) Unmarshal(bs []byte) (v T, n int, err error) {
	if len(bs) < SchemaHashSize {
		return v, 0, ErrTruncated
	}
	if got := string(bs[:SchemaHashSize]); got != s.hash {
		return v, 0, fmt.Errorf("%w: want %s, got %s", ErrSchemaMismatch, s.hash, got)
	}
	var n1 int
	v, n1, err = s.payload.Unmarshal(bs[SchemaHashSize:])
	return v, SchemaHashSize + n1, err
}

func (s schemaSerializer[T]) Size(v T) int {
	return SchemaHashSize + s.payload.Size(v)
}

func (s schemaSerializer[T]) Skip(bs []byte) (n int, err error) {
	if len(bs) < SchemaHashSize {
		return 0, ErrTruncated
	}
	if got := string(bs[:SchemaHashSize]); got != s.hash {
		return 0, fmt.Errorf("%w: want %s, got %s", ErrSchemaMismatch, s.hash, got)
	}
	var n1 int
	n1, err = s.payload.Skip(bs[SchemaHashSize:])
	return SchemaHashSize + n1, err
}
