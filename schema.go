package binco

import (
	"encoding/hex"
	"fmt"
)

// SchemaFingerprintSize is the length of the ASCII hexadecimal SHA-256
// fingerprint prefix written by NewSchemaSerializer.
const SchemaFingerprintSize = 64

// NewSchemaSerializer wraps s with an opt-in schema envelope: every payload is
// prefixed by fingerprint, the generated SchemaFingerprint constant, and a
// decode whose prefix differs fails with ErrSchemaMismatch.
//
// An invalid fingerprint is a programming error; the constructor panics with
// ErrWrongFormat. Existing codecs are unchanged: the envelope is opt-in and
// adds 64 bytes.
func NewSchemaSerializer[T any](fingerprint string, s Serializer[T]) Serializer[T] {
	if err := ValidateSchemaFingerprint(fingerprint); err != nil {
		panic(err)
	}
	return schemaSerializer[T]{fingerprint: fingerprint, payload: s}
}

// ValidateSchemaFingerprint checks that s is a 64-character hexadecimal string.
func ValidateSchemaFingerprint(s string) error {
	if len(s) != SchemaFingerprintSize {
		return fmt.Errorf("%w: schema fingerprint has %d characters, want %d", ErrWrongFormat, len(s), SchemaFingerprintSize)
	}
	if _, err := hex.DecodeString(s); err != nil {
		return fmt.Errorf("%w: schema fingerprint is not hexadecimal: %v", ErrWrongFormat, err)
	}
	return nil
}

type schemaSerializer[T any] struct {
	fingerprint string
	payload     Serializer[T]
}

func (s schemaSerializer[T]) Marshal(v T, bs []byte) (n int) {
	CheckWrite(bs, 0, SchemaFingerprintSize)
	copy(bs, s.fingerprint)
	n = SchemaFingerprintSize + s.payload.Marshal(v, bs[SchemaFingerprintSize:])
	checkWritten("schema payload", s.payload.Size(v), n-SchemaFingerprintSize)
	return
}

func (s schemaSerializer[T]) Unmarshal(bs []byte) (v T, n int, err error) {
	if len(bs) < SchemaFingerprintSize {
		return v, 0, ErrTruncated
	}
	if got := string(bs[:SchemaFingerprintSize]); got != s.fingerprint {
		return v, 0, fmt.Errorf("%w: want %s, got %s", ErrSchemaMismatch, s.fingerprint, got)
	}
	var n1 int
	v, n1, err = s.payload.Unmarshal(bs[SchemaFingerprintSize:])
	return v, SchemaFingerprintSize + n1, err
}

// UnmarshalBudget decodes the payload and charges the schema envelope.
func (s schemaSerializer[T]) UnmarshalBudget(bs []byte, budget *Budget) (v T, n int, err error) {
	if len(bs) < SchemaFingerprintSize {
		return v, 0, ErrTruncated
	}
	if got := string(bs[:SchemaFingerprintSize]); got != s.fingerprint {
		return v, 0, fmt.Errorf("%w: want %s, got %s", ErrSchemaMismatch, s.fingerprint, got)
	}
	if err = budget.AddBytes(SchemaFingerprintSize); err != nil {
		return v, SchemaFingerprintSize, err
	}
	v, n, err = UnmarshalBudget(s.payload, bs[SchemaFingerprintSize:], budget)
	return v, SchemaFingerprintSize + n, err
}

func (s schemaSerializer[T]) Size(v T) int {
	return SchemaFingerprintSize + s.payload.Size(v)
}

func (s schemaSerializer[T]) Skip(bs []byte) (n int, err error) {
	if len(bs) < SchemaFingerprintSize {
		return 0, ErrTruncated
	}
	if got := string(bs[:SchemaFingerprintSize]); got != s.fingerprint {
		return 0, fmt.Errorf("%w: want %s, got %s", ErrSchemaMismatch, s.fingerprint, got)
	}
	var n1 int
	n1, err = s.payload.Skip(bs[SchemaFingerprintSize:])
	return SchemaFingerprintSize + n1, err
}

// SkipBudget skips the payload and charges the schema envelope.
func (s schemaSerializer[T]) SkipBudget(bs []byte, budget *Budget) (n int, err error) {
	if len(bs) < SchemaFingerprintSize {
		return 0, ErrTruncated
	}
	if got := string(bs[:SchemaFingerprintSize]); got != s.fingerprint {
		return 0, fmt.Errorf("%w: want %s, got %s", ErrSchemaMismatch, s.fingerprint, got)
	}
	if err = budget.AddBytes(SchemaFingerprintSize); err != nil {
		return SchemaFingerprintSize, err
	}
	n, err = SkipBudget(s.payload, bs[SchemaFingerprintSize:], budget)
	return SchemaFingerprintSize + n, err
}
