package pointer_test

import (
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pointer"
	"github.com/malivvan/binco/varint"
)

func TestPointerCodecErrors(t *testing.T) {
	newSerializer := func() binco.Serializer[*int] {
		return pointer.NewPtrSerializer(binco.NewPointerMap(), binco.NewReversePointerMap(), varint.Int)
	}

	tests := []struct {
		name string
		fn   func() error
		want error
	}{
		{"unmarshal empty", func() error {
			_, _, err := newSerializer().Unmarshal(nil)
			return err
		}, binco.ErrTruncated},
		{"unmarshal unknown flag", func() error {
			_, _, err := newSerializer().Unmarshal([]byte{0xFF})
			return err
		}, binco.ErrWrongFormat},
		{"unmarshal truncated id", func() error {
			_, _, err := newSerializer().Unmarshal([]byte{byte(binco.PointerMapping)})
			return err
		}, binco.ErrTruncated},
		{"unmarshal truncated data", func() error {
			_, _, err := newSerializer().Unmarshal([]byte{byte(binco.PointerMapping), 0})
			return err
		}, binco.ErrTruncated},
		{"skip empty", func() error {
			_, err := newSerializer().Skip(nil)
			return err
		}, binco.ErrTruncated},
		{"skip unknown flag", func() error {
			_, err := newSerializer().Skip([]byte{0xFF})
			return err
		}, binco.ErrWrongFormat},
		{"skip truncated id", func() error {
			_, err := newSerializer().Skip([]byte{byte(binco.PointerMapping)})
			return err
		}, binco.ErrTruncated},
		{"skip truncated data", func() error {
			_, err := newSerializer().Skip([]byte{byte(binco.PointerMapping), 0})
			return err
		}, binco.ErrTruncated},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.fn(); err != tc.want {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestPointerCodecNil(t *testing.T) {
	serializer := pointer.NewPtrSerializer(binco.NewPointerMap(), binco.NewReversePointerMap(), varint.Int)

	bs := binco.Encode(serializer, (*int)(nil))
	if len(bs) != 1 || bs[0] != byte(binco.PointerNil) {
		t.Fatalf("Marshal(nil) = %v", bs)
	}
	got, n, err := serializer.Unmarshal(bs)
	if err != nil || got != nil || n != 1 {
		t.Fatalf("Unmarshal = (%v, %d, %v)", got, n, err)
	}
	if size := serializer.Size(nil); size != 1 {
		t.Fatalf("Size(nil) = %d, want 1", size)
	}
	if n, err := serializer.Skip(bs); err != nil || n != 1 {
		t.Fatalf("Skip = (%d, %v)", n, err)
	}
}
