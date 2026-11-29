package stream

import (
	"fmt"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/internal"
)

// NewSchemaSerializer wraps s with the schema envelope described by
// binco.NewSchemaSerializer.
func NewSchemaSerializer[T any](fingerprint string, s Serializer[T]) Serializer[T] {
	if err := binco.ValidateSchemaFingerprint(fingerprint); err != nil {
		panic(err)
	}
	return schemaSerializer[T]{fingerprint: fingerprint, payload: s}
}

type schemaSerializer[T any] struct {
	fingerprint string
	payload     Serializer[T]
}

func (s schemaSerializer[T]) Marshal(v T, w Writer) (n int, err error) {
	n, err = w.WriteString(s.fingerprint)
	if err != nil {
		return
	}
	var n1 int
	n1, err = s.payload.Marshal(v, w)
	return n + n1, err
}

func (s schemaSerializer[T]) Unmarshal(r Reader) (v T, n int, err error) {
	prefix, n, err := internal.ReadFixed(r, binco.SchemaFingerprintSize)
	if err != nil {
		return
	}
	if got := string(prefix); got != s.fingerprint {
		return v, n, fmt.Errorf("%w: want %s, got %s", binco.ErrSchemaMismatch, s.fingerprint, got)
	}
	var n1 int
	v, n1, err = s.payload.Unmarshal(r)
	return v, n + n1, err
}

// UnmarshalBudget decodes the payload and charges the schema envelope.
func (s schemaSerializer[T]) UnmarshalBudget(r Reader, budget *binco.Budget) (v T, n int, err error) {
	prefix, n, err := internal.ReadFixed(r, binco.SchemaFingerprintSize)
	if err != nil {
		return
	}
	if got := string(prefix); got != s.fingerprint {
		return v, n, fmt.Errorf("%w: want %s, got %s", binco.ErrSchemaMismatch, s.fingerprint, got)
	}
	if err = budget.AddBytes(binco.SchemaFingerprintSize); err != nil {
		return v, n, err
	}
	v, n1, err := UnmarshalBudget(s.payload, r, budget)
	return v, n + n1, err
}

func (s schemaSerializer[T]) Size(v T) int {
	return binco.SchemaFingerprintSize + s.payload.Size(v)
}

func (s schemaSerializer[T]) Skip(r Reader) (n int, err error) {
	prefix, n, err := internal.ReadFixed(r, binco.SchemaFingerprintSize)
	if err != nil {
		return
	}
	if got := string(prefix); got != s.fingerprint {
		return n, fmt.Errorf("%w: want %s, got %s", binco.ErrSchemaMismatch, s.fingerprint, got)
	}
	var n1 int
	n1, err = s.payload.Skip(r)
	return n + n1, err
}

// SkipBudget skips the payload and charges the schema envelope.
func (s schemaSerializer[T]) SkipBudget(r Reader, budget *binco.Budget) (n int, err error) {
	prefix, n, err := internal.ReadFixed(r, binco.SchemaFingerprintSize)
	if err != nil {
		return
	}
	if got := string(prefix); got != s.fingerprint {
		return n, fmt.Errorf("%w: want %s, got %s", binco.ErrSchemaMismatch, s.fingerprint, got)
	}
	if err = budget.AddBytes(binco.SchemaFingerprintSize); err != nil {
		return n, err
	}
	n1, err := SkipBudget(s.payload, r, budget)
	return n + n1, err
}
