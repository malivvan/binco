package emitter_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/malivvan/binco/emitter"
	stopts "github.com/malivvan/binco/emitter/config/struct"
	"github.com/malivvan/binco/internal/testdata"
)

func TestStdlibDefinedTypes(t *testing.T) {
	g := newGenerator(t)
	if err := g.AddStruct(reflect.TypeFor[testdata.StdlibDefined]()); err != nil {
		t.Fatalf("AddStruct: %v", err)
	}
	src := generate(t, g)
	for _, want := range []string{
		"varnum.Int64.Marshal(int64(v), bs)",
		"varnum.Int.Marshal(int(v), bs)",
		"varnum.Uint32.Marshal(uint32(v), bs)",
		"DurationBinco.Marshal(v.Duration",
		"MonthBinco.Marshal(v.Month",
		"WeekdayBinco.Marshal(v.Weekday",
		"FileModeBinco.Marshal(v.Mode",
	} {
		if !strings.Contains(src, want) {
			t.Fatalf("generated code does not contain %q\n%s", want, src)
		}
	}
}

func TestUnregisteredFieldIsRejected(t *testing.T) {
	g := newGenerator(t)
	err := g.AddStruct(reflect.TypeFor[testdata.HoldsUnregistered]())
	if !errors.Is(err, emitter.ErrNoSerializer) {
		t.Fatalf("AddStruct = %v, want ErrNoSerializer", err)
	}
	if !strings.Contains(err.Error(), "N") || !strings.Contains(err.Error(), "UnregisteredCount") {
		t.Fatalf("error does not name the field and type: %v", err)
	}

	g = newGenerator(t)
	if err = g.AddDefinedType(reflect.TypeFor[testdata.UnregisteredCount]()); err != nil {
		t.Fatalf("AddDefinedType: %v", err)
	}
	if err = g.AddStruct(reflect.TypeFor[testdata.HoldsUnregistered]()); err != nil {
		t.Fatalf("AddStruct after AddDefinedType: %v", err)
	}
}

func TestUnderlyingTimeRejectsPlainStruct(t *testing.T) {
	g := newGenerator(t)
	err := g.AddStruct(reflect.TypeFor[testdata.NotTime](), stopts.WithUnderlyingTime())
	if err == nil {
		t.Fatal("WithUnderlyingTime accepted a plain struct")
	}
	if !strings.Contains(err.Error(), "time.Time") {
		t.Fatalf("error does not mention time.Time: %v", err)
	}
}
