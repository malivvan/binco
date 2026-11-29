// Package testdata holds the fixtures the tests and the code generator share.
package testdata

import (
	"os"
	"time"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream"
	svalues "github.com/malivvan/binco/stream/values"
	svarint "github.com/malivvan/binco/stream/varint"
	"github.com/malivvan/binco/values"
	"github.com/malivvan/binco/varint"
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

// Universal is implemented by StructImpl and DefinedImpl.
type Universal interface {
	Describe() string
}

// StructImpl is a struct implementation of Universal.
type StructImpl struct {
	Value int
}

func (i StructImpl) Describe() string { return "struct" }

// DefinedImpl is a defined-type implementation of Universal.
type DefinedImpl string

func (i DefinedImpl) Describe() string { return string(i) }

// VerFooVer1 is the first version of VerFoo.
type VerFooVer1 int

// VerFooVer2 is the current version of VerFoo.
type VerFooVer2 string

// VerFoo is a versioned type built on VerFooVer2.
type VerFoo VerFooVer2

// MigrateVerFooVer1 migrates VerFooVer1 to VerFoo.
func MigrateVerFooVer1(v VerFooVer1) VerFoo {
	return VerFoo(VerFooVer2("migrated"))
}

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
	IF  Universal
}

// SelfSerialized implements the buffer marshaller interfaces.
type SelfSerialized struct {
	V int
}

// SelfSerializedType is the pinned identifier of SelfSerialized.
var SelfSerializedType = binco.Type{0x2a}

func (SelfSerialized) Describe() string { return "self" }

func (s SelfSerialized) MarshalBinco(bs []byte) (n int) {
	return varint.PositiveInt.Marshal(s.V, bs)
}

func (s SelfSerialized) SizeBinco() (size int) {
	return varint.PositiveInt.Size(s.V)
}

func (s SelfSerialized) MarshalTypedBinco(bs []byte) (n int) {
	n = values.TypeID.Marshal(SelfSerializedType, bs)
	return n + s.MarshalBinco(bs[n:])
}

func (s SelfSerialized) SizeTypedBinco() (size int) {
	return values.TypeID.Size(SelfSerializedType) + s.SizeBinco()
}

// StreamSelfSerialized implements the stream marshaller interfaces.
type StreamSelfSerialized struct {
	V int
}

// StreamSelfSerializedType is its pinned identifier.
var StreamSelfSerializedType = binco.Type{0x2b}

func (StreamSelfSerialized) Describe() string { return "stream-self" }

func (s StreamSelfSerialized) MarshalTypedBinco(w stream.Writer) (n int, err error) {
	n, err = svalues.TypeID.Marshal(StreamSelfSerializedType, w)
	if err != nil {
		return
	}
	var n1 int
	n1, err = svarint.PositiveInt.Marshal(s.V, w)
	return n + n1, err
}

func (s StreamSelfSerialized) SizeTypedBinco() (size int) {
	return svalues.TypeID.Size(StreamSelfSerializedType) +
		svarint.PositiveInt.Size(s.V)
}

// Namer is a named interface with two implementations.
type Namer interface {
	Name() string
}

// NamedA implements Namer.
type NamedA struct{}

func (NamedA) Name() string { return "a" }

// NamedB implements Namer for a defined type.
type NamedB int

func (NamedB) Name() string { return "b" }

// UnsupportedFieldStruct has a field the generator rejects.
type UnsupportedFieldStruct struct {
	C chan int
}

// AnyEvent holds a value whose concrete type is chosen at run time.
type AnyEvent struct {
	Kind    string
	Payload any
	Meta    map[string]any
	Items   []any
}

// AnyNumber and AnyRecord are implementations the tests register for any.
type AnyNumber int

// AnyRecord is a struct implementation of any.
type AnyRecord struct {
	Name  string
	Count int
}

// AnyNode nests any inside an implementation, so the union has to exist before
// its own implementations are added.
type AnyNode struct {
	Value int
	Next  any
}

// AnyList is a defined slice of any.
type AnyList []any

// AnyKeyedMap is rejected by the generator: a decoded interface key may not be
// comparable.
type AnyKeyedMap struct {
	M map[any]int
}

// AnyPointer holds a pointer to the empty interface.
type AnyPointer struct {
	Ptr *any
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
