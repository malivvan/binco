package scalar

import (
	"github.com/malivvan/binco/internal/lew"
	"github.com/malivvan/binco/stream"
)

// SkipInteger8 advances over one byte.
func SkipInteger8(r stream.Reader) (int, error) { return lew.Skip8(r) }

// SkipInteger16 advances over two little-endian bytes.
func SkipInteger16(r stream.Reader) (int, error) { return lew.Skip16(r) }

// SkipInteger32 advances over four little-endian bytes.
func SkipInteger32(r stream.Reader) (int, error) { return lew.Skip32(r) }

// SkipInteger64 advances over eight little-endian bytes.
func SkipInteger64(r stream.Reader) (int, error) { return lew.Skip64(r) }
