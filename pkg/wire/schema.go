package wire

import (
	"fmt"

	"github.com/malivvan/binco"
)

// NewSchemaSerializer wraps s with the schema envelope described by
// binco.NewSchemaSerializer.
func NewSchemaSerializer[T any](hash string, s Serializer[T]) Serializer[T] {
	if err := binco.ValidateSchemaHash(hash); err != nil {
		panic(err)
	}
	return schemaSerializer[T]{hash: hash, payload: s}
}

type schemaSerializer[T any] struct {
	hash    string
	payload Serializer[T]
}

func (s schemaSerializer[T]) Marshal(v T, w Writer) (n int, err error) {
	n, err = w.WriteString(s.hash)
	if err != nil {
		return
	}
	var n1 int
	n1, err = s.payload.Marshal(v, w)
	return n + n1, err
}

func (s schemaSerializer[T]) Unmarshal(r Reader) (v T, n int, err error) {
	prefix, n, err := ReadFixed(r, binco.SchemaHashSize)
	if err != nil {
		return
	}
	if got := string(prefix); got != s.hash {
		return v, n, fmt.Errorf("%w: want %s, got %s", binco.ErrSchemaMismatch, s.hash, got)
	}
	var n1 int
	v, n1, err = s.payload.Unmarshal(r)
	return v, n + n1, err
}

func (s schemaSerializer[T]) Size(v T) int {
	return binco.SchemaHashSize + s.payload.Size(v)
}

func (s schemaSerializer[T]) Skip(r Reader) (n int, err error) {
	prefix, n, err := ReadFixed(r, binco.SchemaHashSize)
	if err != nil {
		return
	}
	if got := string(prefix); got != s.hash {
		return n, fmt.Errorf("%w: want %s, got %s", binco.ErrSchemaMismatch, s.hash, got)
	}
	var n1 int
	n1, err = s.payload.Skip(r)
	return n + n1, err
}
