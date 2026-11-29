package binco_test

import (
	"bytes"
	"errors"
	"reflect"
	"testing"
	"unsafe"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/scalar"
	"github.com/malivvan/binco/varint"
)

type marshaller struct{ v int }

func (m marshaller) MarshalBinco(bs []byte) (n int) { return varint.Int.Marshal(m.v, bs) }
func (m marshaller) SizeBinco() (size int)          { return varint.Int.Size(m.v) }

type marshallerTyped struct{ typ binco.Type }

func (m marshallerTyped) MarshalTypedBinco(bs []byte) (n int) {
	bs[0] = byte(m.typ)
	return 1
}
func (m marshallerTyped) SizeTypedBinco() (size int) { return 1 }

func TestEncodeDecode(t *testing.T) {
	v := 300
	bs := binco.Encode(varint.Int, v)
	if got, want := len(bs), varint.Int.Size(v); got != want {
		t.Fatalf("Encode allocated %d bytes, want %d", got, want)
	}
	got, err := binco.Decode(varint.Int, bs)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if got != v {
		t.Fatalf("Decode returned %d, want %d", got, v)
	}
	if _, err = binco.Decode(varint.Int, nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("Decode of empty input returned %v, want ErrTruncated", err)
	}
}

func TestMarshal(t *testing.T) {
	bs := binco.Marshal(marshaller{v: 5})
	want := binco.Encode(varint.Int, 5)
	if string(bs) != string(want) {
		t.Fatalf("Marshal returned %v, want %v", bs, want)
	}
	bs = binco.MarshalTyped(marshallerTyped{typ: 3})
	if len(bs) != 1 || bs[0] != 3 {
		t.Fatalf("MarshalTyped returned %v", bs)
	}
}

func TestValidatorFn(t *testing.T) {
	want := errors.New("invalid")
	var vl binco.Validator[int] = binco.ValidatorFn[int](func(n int) error {
		if n < 0 {
			return want
		}
		return nil
	})
	if err := vl.Validate(-1); !errors.Is(err, want) {
		t.Fatalf("Validate returned %v, want %v", err, want)
	}
	if err := vl.Validate(1); err != nil {
		t.Fatalf("Validate returned %v", err)
	}
}

func TestPointerMaps(t *testing.T) {
	a := new(int)
	b := new(int)
	m := binco.NewPointerMap()
	rev := binco.NewReversePointerMap()

	intType := reflect.TypeFor[int]()
	if _, ok := m.Get(unsafe.Pointer(a), intType); ok {
		t.Fatal("Get of an unknown pointer returned ok")
	}
	if id := m.Put(unsafe.Pointer(a), intType); id != 0 {
		t.Fatalf("first Put returned %d, want 0", id)
	}
	if id := m.Put(unsafe.Pointer(b), intType); id != 1 {
		t.Fatalf("second Put returned %d, want 1", id)
	}
	if id, ok := m.Get(unsafe.Pointer(a), intType); !ok || id != 0 {
		t.Fatalf("Get returned (%d, %v), want (0, true)", id, ok)
	}
	// The type is part of the key: the same address with another type is a
	// different pointer, which is what stops type confusion in pointer.
	if _, ok := m.Get(unsafe.Pointer(a), reflect.TypeFor[string]()); ok {
		t.Fatal("Get of the same address with another type returned ok")
	}
	if m.Len() != 2 {
		t.Fatalf("Len returned %d, want 2", m.Len())
	}
	m.Clear()
	if m.Len() != 0 || m.Next() != 0 {
		t.Fatalf("Clear left %d entries and next id %d", m.Len(), m.Next())
	}

	rev.Put(1, unsafe.Pointer(b), intType)
	if p, typ, ok := rev.Get(1); !ok || p != unsafe.Pointer(b) || typ != intType {
		t.Fatalf("reverse Get returned (%v, %v, %v)", p, typ, ok)
	}
	if rev.Len() != 1 {
		t.Fatalf("reverse Len returned %d, want 1", rev.Len())
	}
	rev.Clear()
	if rev.Len() != 0 {
		t.Fatalf("reverse Clear left %d entries", rev.Len())
	}
}

func TestErrors(t *testing.T) {
	if binco.ErrorPrefix != "binco: " {
		t.Fatalf("unexpected ErrorPrefix %q", binco.ErrorPrefix)
	}
	if got, want := binco.ErrOverflow.Error(), "binco: overflow"; got != want {
		t.Fatalf("unexpected error text %q, want %q", got, want)
	}
	unexpected := binco.NewUnexpectedTypeError(7)
	if unexpected.Type() != 7 {
		t.Fatalf("unexpected type %d", unexpected.Type())
	}
	if got, want := unexpected.Error(), "binco: unexpected type 7"; got != want {
		t.Fatalf("unexpected error text %q, want %q", got, want)
	}
	wrong := binco.NewWrongTypeError(1, 2)
	if wrong.Expected() != 1 || wrong.Actual() != 2 {
		t.Fatalf("wrong type expected/actual %d/%d", wrong.Expected(), wrong.Actual())
	}
	if got, want := wrong.Error(), "binco: wrong type, expected 1, got 2"; got != want {
		t.Fatalf("unexpected error text %q, want %q", got, want)
	}
}

// TestGoldenVectors pins the bytes of the primitive codecs. The format is a
// compatibility surface, so a change to any of these vectors is a wire-format
// change and must be deliberate.
func TestGoldenVectors(t *testing.T) {
	vectors := []struct {
		name string
		fn   func() []byte
		want []byte
	}{
		{"varint 0", func() []byte { return binco.Encode(varint.Uint64, 0) }, []byte{0x00}},
		{"varint 1", func() []byte { return binco.Encode(varint.Uint64, 1) }, []byte{0x01}},
		{"varint 127", func() []byte { return binco.Encode(varint.Uint64, 127) }, []byte{0x7f}},
		{"varint 128", func() []byte { return binco.Encode(varint.Uint64, 128) }, []byte{0x80, 0x01}},
		{"varint 300", func() []byte { return binco.Encode(varint.Uint64, 300) }, []byte{0xac, 0x02}},
		{"varint max", func() []byte {
			return binco.Encode(varint.Uint64, ^uint64(0))
		}, []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01}},
		{"zigzag -1", func() []byte { return binco.Encode(varint.Int64, -1) }, []byte{0x01}},
		{"zigzag -2", func() []byte { return binco.Encode(varint.Int64, -2) }, []byte{0x03}},
		{"zigzag 1", func() []byte { return binco.Encode(varint.Int64, 1) }, []byte{0x02}},
		{"scalar uint32", func() []byte { return binco.Encode(scalar.Uint32, 0x01020304) },
			[]byte{0x04, 0x03, 0x02, 0x01}},
		{"scalar int32 -1", func() []byte { return binco.Encode(scalar.Int32, -1) },
			[]byte{0xff, 0xff, 0xff, 0xff}},
		{"scalar uint16", func() []byte { return binco.Encode(scalar.Uint16, 0x0102) },
			[]byte{0x02, 0x01}},
	}
	for _, tc := range vectors {
		if got := tc.fn(); !bytes.Equal(got, tc.want) {
			t.Fatalf("%s = %x, want %x", tc.name, got, tc.want)
		}
	}
}
