package values_test

import (
	"errors"
	"testing"

	"github.com/malivvan/binco"
	values "github.com/malivvan/binco/values"
	"github.com/malivvan/binco/varint"
)

const typeidTyp binco.Type = 7

func TestSerializer(t *testing.T) {
	serializer := values.NewTypedSerializer(typeidTyp, varint.Int)
	if serializer.Type() != typeidTyp {
		t.Fatalf("Type returned %d", serializer.Type())
	}
	bs := binco.Encode(serializer, 300)
	if want := []byte{7, 216, 4}; len(bs) != len(want) || bs[0] != 7 {
		t.Fatalf("Marshal = %v, want %v", bs, want)
	}
	if len(bs) != serializer.Size(300) {
		t.Fatalf("Size = %d, Marshal wrote %d", serializer.Size(300), len(bs))
	}
	got, n, err := serializer.Unmarshal(bs)
	if err != nil || n != len(bs) || got != 300 {
		t.Fatalf("Unmarshal = (%d, %d, %v)", got, n, err)
	}
	if n, err = serializer.Skip(bs); err != nil || n != len(bs) {
		t.Fatalf("Skip = (%d, %v)", n, err)
	}

	data, n, err := serializer.UnmarshalData(bs[1:])
	if err != nil || n != 2 || data != 300 {
		t.Fatalf("UnmarshalData = (%d, %d, %v)", data, n, err)
	}
	if n, err = serializer.SkipData(bs[1:]); err != nil || n != 2 {
		t.Fatalf("SkipData = (%d, %v)", n, err)
	}
}

func TestWrongType(t *testing.T) {
	serializer := values.NewTypedSerializer(typeidTyp, varint.Int)
	bs := binco.Encode(values.NewTypedSerializer(typeidTyp+1, varint.Int), 1)

	_, n, err := serializer.Unmarshal(bs)
	if err == nil {
		t.Fatal("Unmarshal of a foreign Type returned no error")
	}
	wrong, ok := errors.AsType[binco.WrongTypeError](err)
	if !ok {
		t.Fatalf("Unmarshal returned %v, want WrongTypeError", err)
	}
	if wrong.Expected() != typeidTyp || wrong.Actual() != typeidTyp+1 {
		t.Fatalf("WrongTypeError carries (%d, %d)", wrong.Expected(), wrong.Actual())
	}
	if n != 1 {
		t.Fatalf("Unmarshal read %d bytes, want 1", n)
	}
	if _, err = serializer.Skip(bs); err == nil {
		t.Fatal("Skip of a foreign Type returned no error")
	}

	if _, _, err = serializer.Unmarshal(nil); err != binco.ErrTruncated {
		t.Fatalf("Unmarshal(nil) returned %v", err)
	}
}

func TestTypeSerializer(t *testing.T) {
	for _, v := range []binco.Type{1, 300, binco.Type(1 << 20)} {
		bs := binco.Encode(values.TypeID, v)
		if len(bs) != values.TypeID.Size(v) {
			t.Fatalf("Size = %d, Marshal wrote %d", values.TypeID.Size(v), len(bs))
		}
		got, n, err := values.TypeID.Unmarshal(bs)
		if err != nil || n != len(bs) || got != v {
			t.Fatalf("Unmarshal(%v) = (%d, %d, %v)", bs, got, n, err)
		}
		if n, err = values.TypeID.Skip(bs); err != nil || n != len(bs) {
			t.Fatalf("Skip = (%d, %v)", n, err)
		}
	}
}
