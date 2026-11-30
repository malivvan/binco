package gen_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/malivvan/binco/gen"
	"github.com/malivvan/binco/gen/testdata"
)

func TestStdlibDefinedTypes(t *testing.T) {
	g := newGenerator(t, gen.GeneratorConfig{})
	if err := g.AddStruct(reflect.TypeFor[testdata.StdlibDefined](), gen.StructConfig{}); err != nil {
		t.Fatalf("AddStruct: %v", err)
	}
	src := generate(t, g)
	for _, want := range []string{
		"pkgbyte.Varint.Int64.Marshal(int64(v), bs)",
		"pkgbyte.Varint.Int.Marshal(int(v), bs)",
		"pkgbyte.Varint.Uint32.Marshal(uint32(v), bs)",
		"DurationByteCodec.Marshal(v.Duration",
		"MonthByteCodec.Marshal(v.Month",
		"WeekdayByteCodec.Marshal(v.Weekday",
		"FileModeByteCodec.Marshal(v.Mode",
	} {
		if !strings.Contains(src, want) {
			t.Fatalf("generated code does not contain %q\n%s", want, src)
		}
	}
}

func TestUnregisteredFieldIsRejected(t *testing.T) {
	g := newGenerator(t, gen.GeneratorConfig{})
	err := g.AddStruct(reflect.TypeFor[testdata.HoldsUnregistered](), gen.StructConfig{})
	if !errors.Is(err, gen.ErrNoSerializer) {
		t.Fatalf("AddStruct = %v, want ErrNoSerializer", err)
	}
	if !strings.Contains(err.Error(), "N") || !strings.Contains(err.Error(), "UnregisteredCount") {
		t.Fatalf("error does not name the field and type: %v", err)
	}

	g = newGenerator(t, gen.GeneratorConfig{})
	if err = g.AddDefinedType(reflect.TypeFor[testdata.UnregisteredCount](), gen.TypeConfig{}); err != nil {
		t.Fatalf("AddDefinedType: %v", err)
	}
	if err = g.AddStruct(reflect.TypeFor[testdata.HoldsUnregistered](), gen.StructConfig{}); err != nil {
		t.Fatalf("AddStruct after AddDefinedType: %v", err)
	}
}

func TestUnderlyingTimeRejectsPlainStruct(t *testing.T) {
	g := newGenerator(t, gen.GeneratorConfig{})
	err := g.AddStruct(reflect.TypeFor[testdata.NotTime](), gen.StructConfig{UnderlyingTime: &gen.UnderlyingTimeConfig{}})
	if err == nil {
		t.Fatal("WithUnderlyingTime accepted a plain struct")
	}
	if !strings.Contains(err.Error(), "time.Time") {
		t.Fatalf("error does not mention time.Time: %v", err)
	}
}
