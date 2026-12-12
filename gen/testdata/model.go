// Package testdata holds the fixtures the tests and the code generator share.
package testdata

import (
	"os"
	"time"
)

// Int is a defined integer.
type Int int

// IntSlice is a defined slice of Int.
type IntSlice []int

// IntHolder wraps an Int.
type IntHolder struct {
	V Int
}

// Str is a defined string.
type Str string

// Blob is a defined byte slice.
type Blob []byte

// SimpleStruct has one int and one string field.
type SimpleStruct struct {
	Num int
	Str string
}

// IgnoredFieldStruct exercises ignored fields.
type IgnoredFieldStruct struct {
	Num int
	Str string
}

// Time is a defined time.Time.
type Time time.Time

// ValidateInt accepts any Int.
func ValidateInt(v Int) error { return nil }

// ValidateLength accepts any length.
func ValidateLength(n int) error { return nil }

// ValidateElem accepts any element.
func ValidateElem(v int) error { return nil }

// ValidateKey accepts any key.
func ValidateKey(s string) error { return nil }

// FullStruct covers every field family the generator supports.
type FullStruct struct {
	B   bool
	By  byte
	I   int
	I8  int8
	I16 int16
	I32 int32
	I64 int64
	U   uint
	U8  uint8
	U16 uint16
	U32 uint32
	U64 uint64
	F32 float32
	F64 float64
	S   string
	Bs  []byte
	Sl  []int
	M   map[string]int
	A   [3]int
	P   *int
	T   time.Time
}

// UnsupportedFieldStruct has a field the generator rejects.
type UnsupportedFieldStruct struct {
	C chan int
}

// ArrayWidths and LengthEncodings pin the anonymous-serializer naming: two
// fields whose generated code differs must not share one serializer.
type ArrayWidths struct {
	Three [3]int
	Four  [4]int
}

// LengthEncodings uses two different length codecs.
type LengthEncodings struct {
	A []int
	B []int
}

// UnregisteredCount is a defined type the tests deliberately do not register.
type UnregisteredCount int

// HoldsUnregistered has a field whose serializer was never generated.
type HoldsUnregistered struct {
	N UnregisteredCount
}

// StdlibDefined exercises the standard-library defined-type rules.
type StdlibDefined struct {
	Duration time.Duration
	Month    time.Month
	Weekday  time.Weekday
	Mode     os.FileMode
}

// NotTime is a struct that does not wrap time.Time.
type NotTime struct {
	N int
}

// ComplexFields exercises the complex64 and complex128 scalar codecs.
type ComplexFields struct {
	C64  complex64
	C128 complex128
}

// TwoDurations repeats a standard-library defined type so the generator's
// automatic serializer is reused rather than declared twice.
type TwoDurations struct {
	A time.Duration
	B time.Duration
}

// SameName exists twice in this module, here and in testdata/other, so that the
// generator's name-collision check has something to reject.
type SameName struct {
	Value int
}

// Pair is a generic fixture for the type-identity tests.
type Pair[A, B any] struct {
	A A
	B B
}

// IntPtr is a defined pointer type; Go forbids methods on it.
type IntPtr *int

// StringField has a field whose name collides with the generated String method.
type StringField struct {
	String string
}

// EmptyStruct has no fields, so its generated String method has no arguments.
type EmptyStruct struct{}

// GenericSlice is a generic defined type used to check that String is not
// generated for an instantiation.
type GenericSlice[T any] []T
