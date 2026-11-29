package binco

import (
	"fmt"
	"math"
)

// Budget is a caller-owned limit on the total bytes and container elements one
// decode may consume.
//
// A nil *Budget means no accounting. A zero or negative maximum means that
// dimension is unlimited. A Budget is not safe for concurrent use: create one
// per decode (or per goroutine) and call Reset before reusing it.
type Budget struct {
	maxBytes int64
	maxElems int64
	bytes    int64
	elems    int64
}

// NewBudget returns a budget allowing maxBytes decoded bytes and maxElems
// container elements. A maximum <= 0 means unlimited in that dimension.
func NewBudget(maxBytes, maxElems int64) *Budget {
	return &Budget{maxBytes: maxBytes, maxElems: maxElems}
}

// Reset returns the running totals to zero.
func (b *Budget) Reset() {
	if b == nil {
		return
	}
	b.bytes = 0
	b.elems = 0
}

// AddBytes charges n decoded bytes and reports ErrBudgetExceeded above the
// byte limit.
func (b *Budget) AddBytes(n int) error {
	if b == nil {
		return nil
	}
	if n < 0 {
		return ErrNegativeLength
	}
	if b.maxBytes > 0 && (int64(n) > b.maxBytes || b.bytes > b.maxBytes-int64(n)) {
		return fmt.Errorf("%w: %d bytes exceed the %d-byte budget", ErrBudgetExceeded, b.bytes+int64(n), b.maxBytes)
	}
	b.bytes += int64(n)
	return nil
}

// AddElems charges n decoded container elements and reports
// ErrBudgetExceeded above the element limit.
func (b *Budget) AddElems(n int) error {
	if b == nil {
		return nil
	}
	if n < 0 {
		return ErrNegativeLength
	}
	if b.maxElems > 0 && (int64(n) > b.maxElems || b.elems > b.maxElems-int64(n)) {
		return fmt.Errorf("%w: %d elements exceed the %d-element budget", ErrBudgetExceeded, b.elems+int64(n), b.maxElems)
	}
	b.elems += int64(n)
	return nil
}

// Bytes returns the number of bytes charged so far.
func (b *Budget) Bytes() int64 {
	if b == nil {
		return 0
	}
	return b.bytes
}

// Elems returns the number of elements charged so far.
func (b *Budget) Elems() int64 {
	if b == nil {
		return 0
	}
	return b.elems
}

// CheckLengthBudget is CheckLength plus a budget charge for the body.
func CheckLengthBudget(bs []byte, n, length int, b *Budget) error {
	if err := CheckLength(bs, n, length); err != nil {
		return err
	}
	return b.AddBytes(length)
}

// CheckLengthElemBudget is CheckLengthElem plus a budget charge for the
// elements and their raw bytes.
func CheckLengthElemBudget(bs []byte, n, length, elemSize int, b *Budget) error {
	if err := CheckLengthElem(bs, n, length, elemSize); err != nil {
		return err
	}
	if err := b.AddElems(length); err != nil {
		return err
	}
	if elemSize > 0 && length > math.MaxInt/elemSize {
		return ErrTooLargeLength
	}
	return b.AddBytes(length * elemSize)
}
