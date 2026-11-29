package values_test

import (
	"testing"

	"github.com/malivvan/binco"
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

func BenchmarkStringViewUnmarshal(b *testing.B) {
	bs := binco.Encode(values.StringView, "hello world")
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if _, _, err := values.StringView.Unmarshal(bs); err != nil {
			b.Fatal(err)
		}
	}
}

// TestStringViewUnmarshalAllocations pins the point of the view codecs: decoding
// a string that aliases the buffer allocates nothing.
func TestStringViewUnmarshalAllocations(t *testing.T) {
	bs := binco.Encode(values.StringView, "hello world")
	allocs := testing.AllocsPerRun(1000, func() {
		if _, _, err := values.StringView.Unmarshal(bs); err != nil {
			t.Fatal(err)
		}
	})
	if allocs != 0 {
		t.Fatalf("string view Unmarshal allocated %v times per run", allocs)
	}
}
