package testdata_test

import (
	"bytes"
	"testing"

	testdata "github.com/malivvan/binco/internal/test"
)

func TestFixtureHelpers(t *testing.T) {
	if got := (testdata.StructImpl{}).Describe(); got != "struct" {
		t.Fatalf("StructImpl.Describe = %q", got)
	}
	if got := testdata.DefinedImpl("defined").Describe(); got != "defined" {
		t.Fatalf("DefinedImpl.Describe = %q", got)
	}
	if got := testdata.MigrateVerFooVer1(1); got != testdata.VerFoo("migrated") {
		t.Fatalf("MigrateVerFooVer1 = %v", got)
	}
	if testdata.ValidateInt(1) != nil || testdata.ValidateLength(1) != nil ||
		testdata.ValidateElem(1) != nil || testdata.ValidateKey("k") != nil {
		t.Fatal("fixture validator returned an error")
	}
	if got := (testdata.SelfSerialized{}).Describe(); got != "self" {
		t.Fatalf("SelfSerialized.Describe = %q", got)
	}
	if got := (testdata.StreamSelfSerialized{}).Describe(); got != "stream-self" {
		t.Fatalf("StreamSelfSerialized.Describe = %q", got)
	}
	if got := (testdata.NamedA{}).Name(); got != "a" {
		t.Fatalf("NamedA.Name = %q", got)
	}
	if got := (testdata.NamedB(0)).Name(); got != "b" {
		t.Fatalf("NamedB.Name = %q", got)
	}

	s := testdata.SelfSerialized{V: 7}
	buf := make([]byte, s.SizeBinco())
	if n := s.MarshalBinco(buf); n != len(buf) {
		t.Fatalf("SelfSerialized.MarshalBinco = %d, want %d", n, len(buf))
	}
	tbuf := make([]byte, s.SizeTypedBinco())
	if n := s.MarshalTypedBinco(tbuf); n != len(tbuf) {
		t.Fatalf("SelfSerialized.MarshalTypedBinco = %d, want %d", n, len(tbuf))
	}

	ss := testdata.StreamSelfSerialized{V: 7}
	var out bytes.Buffer
	n, err := ss.MarshalTypedBinco(&out)
	if err != nil || n != out.Len() || n != ss.SizeTypedBinco() {
		t.Fatalf("StreamSelfSerialized.MarshalTypedBinco = (%d, %v), len %d, size %d", n, err, out.Len(), ss.SizeTypedBinco())
	}
}
