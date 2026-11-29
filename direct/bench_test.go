package direct_test

import (
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/direct"
)

func BenchmarkStringUnmarshal(b *testing.B) {
	bs := binco.Encode(direct.String, "hello world")
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if _, _, err := direct.String.Unmarshal(bs); err != nil {
			b.Fatal(err)
		}
	}
}

func TestStringViewUnmarshalAllocations(t *testing.T) {
	bs := binco.Encode(direct.String, "hello world")
	allocs := testing.AllocsPerRun(1000, func() {
		if _, _, err := direct.String.Unmarshal(bs); err != nil {
			t.Fatal(err)
		}
	})
	if allocs != 0 {
		t.Fatalf("direct string Unmarshal allocated %v times per run", allocs)
	}
}
