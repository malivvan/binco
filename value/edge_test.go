package value_test

import (
	"errors"
	"testing"

	"github.com/malivvan/binco"
	bsopts "github.com/malivvan/binco/config/byte_slice"
	mapopts "github.com/malivvan/binco/config/map"
	slopts "github.com/malivvan/binco/config/slice"
	stropts "github.com/malivvan/binco/config/string"
	"github.com/malivvan/binco/value"
	"github.com/malivvan/binco/varnum"
)

var errTooLong = errors.New("too long")

func TestStringEdgeCases(t *testing.T) {
	// A buffer that cannot hold the value is a caller bug, so it panics.
	checkPanics(t, func() {
		value.MarshalString("hello", varnum.PositiveInt, make([]byte, 2))
	})

	// Skip must not read past the payload.
	if _, err := value.SkipString(varnum.PositiveInt, []byte{5, 'a'}); err != binco.ErrTruncated {
		t.Fatalf("SkipString returned %v, want ErrTruncated", err)
	}

	// The validating codec reports a rejected length and a short payload.
	valid := value.NewStringSerializer(stropts.WithLenValidator(
		binco.ValidatorFn[int](func(int) error { return errTooLong })))
	if _, _, err := valid.Unmarshal([]byte{3, 'a', 'b', 'c'}); !errors.Is(err, errTooLong) {
		t.Fatalf("validated Unmarshal returned %v, want %v", err, errTooLong)
	}

	short := value.NewStringSerializer(stropts.WithLenValidator(
		binco.ValidatorFn[int](func(int) error { return nil })))
	if _, _, err := short.Unmarshal([]byte{3, 'a'}); err != binco.ErrTruncated {
		t.Fatalf("validated Unmarshal of a short payload returned %v", err)
	}
}

func TestByteSliceEdgeCases(t *testing.T) {
	if _, err := value.SkipByteSlice(varnum.PositiveInt, []byte{3, 1}); err != binco.ErrTruncated {
		t.Fatalf("SkipByteSlice returned %v, want ErrTruncated", err)
	}

	valid := value.NewByteSliceSerializer(bsopts.WithLenValidator(
		binco.ValidatorFn[int](func(int) error { return errTooLong })))
	if _, _, err := valid.Unmarshal([]byte{3, 1, 2, 3}); !errors.Is(err, errTooLong) {
		t.Fatalf("validated Unmarshal returned %v, want %v", err, errTooLong)
	}

	short := value.NewByteSliceSerializer(bsopts.WithLenValidator(
		binco.ValidatorFn[int](func(int) error { return nil })))
	if _, _, err := short.Unmarshal([]byte{3, 1}); err != binco.ErrTruncated {
		t.Fatalf("validated Unmarshal of a short payload returned %v", err)
	}
}

func TestPtrUnmarshalTruncated(t *testing.T) {
	serializer := value.NewPtrSerializer(varnum.Int)
	if _, _, err := serializer.Unmarshal([]byte{byte(binco.PointerNotNil)}); err != binco.ErrTruncated {
		t.Fatalf("Unmarshal of a truncated pointer returned %v", err)
	}
}

func TestValidContainersRejectBadData(t *testing.T) {
	reject := binco.ValidatorFn[int](func(int) error { return errTooLong })

	validSlice := value.NewSliceSerializer(varnum.Int,
		slopts.WithElemValidator[int](reject))
	if _, _, err := validSlice.Unmarshal([]byte{2, 2, 4}); !errors.Is(err, errTooLong) {
		t.Fatalf("element validator returned %v, want %v", err, errTooLong)
	}

	validMap := value.NewMapSerializer(varnum.Int, varnum.Int,
		mapopts.WithKeyValidator[int, int](reject))
	if _, _, err := validMap.Unmarshal([]byte{1, 2, 4}); !errors.Is(err, errTooLong) {
		t.Fatalf("key validator returned %v, want %v", err, errTooLong)
	}
}
