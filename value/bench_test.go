package value_test

import (
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/fixed"
	"github.com/malivvan/binco/value"
)

func BenchmarkSliceMarshalFixedWidth(b *testing.B) {
	serializer := value.NewSliceSerializer(fixed.Int32)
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
	serializer := value.NewSliceSerializer(fixed.Int32)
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
	serializer := value.NewSliceSerializer(fixed.Int32)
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
	bs := binco.Encode(value.StringView, "hello world")
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if _, _, err := value.StringView.Unmarshal(bs); err != nil {
			b.Fatal(err)
		}
	}
}

// TestStringViewUnmarshalAllocations pins the point of the view codecs: decoding
// a string that aliases the buffer allocates nothing.
func TestStringViewUnmarshalAllocations(t *testing.T) {
	bs := binco.Encode(value.StringView, "hello world")
	allocs := testing.AllocsPerRun(1000, func() {
		if _, _, err := value.StringView.Unmarshal(bs); err != nil {
			t.Fatal(err)
		}
	})
	if allocs != 0 {
		t.Fatalf("string view Unmarshal allocated %v times per run", allocs)
	}
}
