package values_test

import (
	"testing"

	"github.com/malivvan/binco/scalar"
	"github.com/malivvan/binco/values"
)

func BenchmarkSliceMarshalFixedWidth(b *testing.B) {
	serializer := values.NewSliceSerializer(scalar.Int32)
	v := make([]int32, 1024)
	bs := make([]byte, serializer.Size(v))
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if n := serializer.Marshal(v, bs); n != len(bs) {
			b.Fatalf("wrote %d of %d", n, len(bs))
		}
	}
}

func BenchmarkSliceSkipFixedWidth(b *testing.B) {
	serializer := values.NewSliceSerializer(scalar.Int32)
	v := make([]int32, 1024)
	bs := make([]byte, serializer.Size(v))
	serializer.Marshal(v, bs)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if _, err := serializer.Skip(bs); err != nil {
			b.Fatal(err)
		}
	}
}

func TestFixedWidthSliceSkipAllocations(t *testing.T) {
	serializer := values.NewSliceSerializer(scalar.Int32)
	v := make([]int32, 1024)
	bs := make([]byte, serializer.Size(v))
	serializer.Marshal(v, bs)
	allocs := testing.AllocsPerRun(1000, func() {
		if _, err := serializer.Skip(bs); err != nil {
			t.Fatal(err)
		}
	})
	if allocs != 0 {
		t.Fatalf("fixed-width Skip allocated %v times per run", allocs)
	}
}
