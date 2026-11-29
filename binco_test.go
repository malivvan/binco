package binco_test

import (
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/pkg/varint"
)

func BenchmarkAppendEncodeReuse(b *testing.B) {
	dst := make([]byte, 0, 16)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		dst = binco.AppendEncode(dst[:0], varint.Int, 42)
	}
}

func TestReuseBufferAllocations(t *testing.T) {
	dst := make([]byte, 0, 16)
	allocs := testing.AllocsPerRun(1000, func() {
		dst = binco.AppendEncode(dst[:0], varint.Int, 42)
	})
	if allocs != 0 {
		t.Fatalf("steady-state AppendEncode allocated %v times per run", allocs)
	}
}
