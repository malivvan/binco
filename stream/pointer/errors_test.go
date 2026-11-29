package pointer_test

import (
	"errors"
	"io"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/stream"
	"github.com/malivvan/binco/stream/pointer"
	"github.com/malivvan/binco/stream/varnum"
)

func TestPointerCodecStreamErrors(t *testing.T) {
	newSerializer := func() stream.Serializer[*int] {
		return pointer.NewPtrSerializer(binco.NewPointerMap(), binco.NewReversePointerMap(), varnum.Int)
	}

	tests := []struct {
		name string
		fn   func() error
		want error
	}{
		{"unmarshal empty", func() error {
			_, _, err := newSerializer().Unmarshal(reader())
			return err
		}, io.EOF},
		{"unmarshal unknown flag", func() error {
			_, _, err := newSerializer().Unmarshal(reader(0xFF))
			return err
		}, binco.ErrWrongFormat},
		{"unmarshal truncated id", func() error {
			_, _, err := newSerializer().Unmarshal(reader(byte(binco.PointerMapping)))
			return err
		}, io.EOF},
		{"unmarshal truncated data", func() error {
			_, _, err := newSerializer().Unmarshal(reader(byte(binco.PointerMapping), 0))
			return err
		}, io.EOF},
		{"skip empty", func() error {
			_, err := newSerializer().Skip(reader())
			return err
		}, io.EOF},
		{"skip unknown flag", func() error {
			_, err := newSerializer().Skip(reader(0xFF))
			return err
		}, binco.ErrWrongFormat},
		{"skip truncated id", func() error {
			_, err := newSerializer().Skip(reader(byte(binco.PointerMapping)))
			return err
		}, io.EOF},
		{"skip truncated data", func() error {
			_, err := newSerializer().Skip(reader(byte(binco.PointerMapping), 0))
			return err
		}, io.EOF},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.fn(); !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestPointerCodecWriterErrors(t *testing.T) {
	want := errors.New("write failed")
	serializer := pointer.NewPtrSerializer(binco.NewPointerMap(), binco.NewReversePointerMap(), varnum.Int)
	v := 5

	if _, err := serializer.Marshal(nil, failingWriter{err: want}); !errors.Is(err, want) {
		t.Fatalf("Marshal(nil) returned %v, want %v", err, want)
	}
	if _, err := serializer.Marshal(&v, failingWriter{err: want}); !errors.Is(err, want) {
		t.Fatalf("Marshal(&v) returned %v, want %v", err, want)
	}
}
