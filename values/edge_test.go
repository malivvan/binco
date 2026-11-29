package values_test

import (
	"errors"
	"testing"

	"github.com/malivvan/binco"
	bsopts "github.com/malivvan/binco/config/byte_slice"
	mapopts "github.com/malivvan/binco/config/map"
	slopts "github.com/malivvan/binco/config/slice"
	stropts "github.com/malivvan/binco/config/string"
	"github.com/malivvan/binco/values"
	"github.com/malivvan/binco/varnum"
)

var errTooLong = errors.New("too long")

func TestStringEdgeCases(t *testing.T) {
	// A buffer that cannot hold the value is a caller bug, so it panics.
	checkPanics(t, func() {
		values.MarshalString("hello", varnum.PositiveInt, make([]byte, 2))
	})

	// Skip must not read past the payload.
	if _, err := values.SkipString(varnum.PositiveInt, []byte{5, 'a'}); err != binco.ErrTruncated {
		t.Fatalf("SkipString returned %v, want ErrTruncated", err)
	}

	// The validating codec reports a rejected length and a short payload.
	valid := values.NewStringSerializer(stropts.WithLenValidator(
		binco.ValidatorFn[int](func(int) error { return errTooLong })))
	if _, _, err := valid.Unmarshal([]byte{3, 'a', 'b', 'c'}); !errors.Is(err, errTooLong) {
		t.Fatalf("validated Unmarshal returned %v, want %v", err, errTooLong)
	}

	short := values.NewStringSerializer(stropts.WithLenValidator(
		binco.ValidatorFn[int](func(int) error { return nil })))
	if _, _, err := short.Unmarshal([]byte{3, 'a'}); err != binco.ErrTruncated {
		t.Fatalf("validated Unmarshal of a short payload returned %v", err)
	}
}

func TestByteSliceEdgeCases(t *testing.T) {
	if _, err := values.SkipByteSlice(varnum.PositiveInt, []byte{3, 1}); err != binco.ErrTruncated {
		t.Fatalf("SkipByteSlice returned %v, want ErrTruncated", err)
	}

	valid := values.NewByteSliceSerializer(bsopts.WithLenValidator(
		binco.ValidatorFn[int](func(int) error { return errTooLong })))
	if _, _, err := valid.Unmarshal([]byte{3, 1, 2, 3}); !errors.Is(err, errTooLong) {
		t.Fatalf("validated Unmarshal returned %v, want %v", err, errTooLong)
	}

	short := values.NewByteSliceSerializer(bsopts.WithLenValidator(
		binco.ValidatorFn[int](func(int) error { return nil })))
	if _, _, err := short.Unmarshal([]byte{3, 1}); err != binco.ErrTruncated {
		t.Fatalf("validated Unmarshal of a short payload returned %v", err)
	}
}

func TestPtrUnmarshalTruncated(t *testing.T) {
	serializer := values.NewPtrSerializer(varnum.Int)
	if _, _, err := serializer.Unmarshal([]byte{byte(binco.PointerNotNil)}); err != binco.ErrTruncated {
		t.Fatalf("Unmarshal of a truncated pointer returned %v", err)
	}
}

func TestValidContainersRejectBadData(t *testing.T) {
	reject := binco.ValidatorFn[int](func(int) error { return errTooLong })

	validSlice := values.NewSliceSerializer(varnum.Int,
		slopts.WithElemValidator[int](reject))
	if _, _, err := validSlice.Unmarshal([]byte{2, 2, 4}); !errors.Is(err, errTooLong) {
		t.Fatalf("element validator returned %v, want %v", err, errTooLong)
	}

	validMap := values.NewMapSerializer(varnum.Int, varnum.Int,
		mapopts.WithKeyValidator[int, int](reject))
	if _, _, err := validMap.Unmarshal([]byte{1, 2, 4}); !errors.Is(err, errTooLong) {
		t.Fatalf("key validator returned %v, want %v", err, errTooLong)
	}
}
