package binco_test

import (
	"errors"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/scalar"
	"github.com/malivvan/binco/values"
	"github.com/malivvan/binco/varint"
)

// TestMarshalPanicsWithOneSentinel covers the D5 note that Marshal panicked
// sometimes with ErrBufferTooSmall and sometimes with a raw runtime index
// error, so a caller could not write one recover for both.
func TestMarshalPanicsWithOneSentinel(t *testing.T) {
	tests := []struct {
		name string
		fn   func()
	}{
		{"varint.Int", func() { varint.Int.Marshal(300, nil) }},
		{"scalar.Int64", func() { scalar.Int64.Marshal(1, nil) }},
		{"values.Bool", func() { values.Bool.Marshal(true, nil) }},
		{"values.String", func() { values.String.Marshal("abcd", make([]byte, 2)) }},
		{"values.ByteSlice", func() { values.ByteSlice.Marshal([]byte{1, 2}, make([]byte, 1)) }},
		{"values.Slice", func() {
			values.NewSliceSerializer(varint.Int).Marshal([]int{1, 2, 3}, make([]byte, 2))
		}},
		{"values.Map", func() {
			values.NewMapSerializer(varint.Int, varint.Int).Marshal(map[int]int{1: 1}, nil)
		}},
		{"values.Ptr", func() {
			v := 1
			values.NewPtrSerializer(varint.Int).Marshal(&v, nil)
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				r := recover()
				if r == nil {
					t.Fatal("Marshal did not panic")
				}
				err, ok := r.(error)
				if !ok || !errors.Is(err, binco.ErrBufferTooSmall) {
					t.Fatalf("panic value %v, want ErrBufferTooSmall", r)
				}
			}()
			tc.fn()
		})
	}
}
