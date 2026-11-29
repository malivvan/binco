package main

import (
	"github.com/malivvan/binco"
	"strings"
	"testing"

	"github.com/malivvan/binco/gen"
)

func TestParseTypeRef(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in   string
		want TypeRef
	}{
		{
			in:   "Person",
			want: TypeRef{Name: "Person"},
		},
		{
			in:   "Foo[Int]",
			want: TypeRef{Name: "Foo", Args: []TypeRef{{Name: "Int"}}},
		},
		{
			in:   "Pair[A,B[C]]",
			want: TypeRef{Name: "Pair", Args: []TypeRef{{Name: "A"}, {Name: "B", Args: []TypeRef{{Name: "C"}}}}},
		},
		{
			in:   "example.com/app/impl.Envelope",
			want: TypeRef{ImportPath: "example.com/app/impl", Name: "Envelope"},
		},
		{
			in:   "example.com/app/pair.Pair[A,B]",
			want: TypeRef{ImportPath: "example.com/app/pair", Name: "Pair", Args: []TypeRef{{Name: "A"}, {Name: "B"}}},
		},
		{
			in:   "example.com/app.List",
			want: TypeRef{ImportPath: "example.com/app", Name: "List"},
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.in, func(t *testing.T) {
			t.Parallel()
			got, err := parseTypeRef(tt.in)
			if err != nil {
				t.Fatalf("parseTypeRef(%q): %v", tt.in, err)
			}
			if got.String() != tt.want.String() {
				t.Fatalf("parseTypeRef(%q) = %#v; want %#v", tt.in, got, tt.want)
			}
			if got.ImportPath != tt.want.ImportPath {
				t.Errorf("ImportPath = %q; want %q", got.ImportPath, tt.want.ImportPath)
			}
		})
	}
}

func TestParseTypeRefErrors(t *testing.T) {
	t.Parallel()
	tests := []string{
		"",
		"Foo[",
		"Foo[]",
		"Foo[Int",
		"Foo,Bar",
		"pkg.Person",
		"123",
		"a/ b.C",
	}
	for _, in := range tests {
		if got, err := parseTypeRef(in); err == nil {
			t.Errorf("parseTypeRef(%q) = %#v; want an error", in, got)
		}
	}
}

func TestParseEnums(t *testing.T) {
	t.Parallel()
	nums := map[string]gen.NumEncoding{
		"varint":         gen.NumEncodingVarint,
		"varintpositive": gen.NumEncodingVarintPositive,
		"fixed":          gen.NumEncodingFixed,
		"undefined":      gen.NumEncodingUndefined,
	}
	for in, want := range nums {
		got, err := parseNumEncoding(in)
		if err != nil || got != want {
			t.Errorf("parseNumEncoding(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
	if _, err := parseNumEncoding("binary"); err == nil {
		t.Error("parseNumEncoding(binary) = nil error")
	}

	times := map[string]gen.TimeUnit{
		"sec":      gen.TimeUnitSec,
		"milli":    gen.TimeUnitMilli,
		"micro":    gen.TimeUnitMicro,
		"nano":     gen.TimeUnitNano,
		"secutc":   gen.TimeUnitSecUTC,
		"milliutc": gen.TimeUnitMilliUTC,
		"microutc": gen.TimeUnitMicroUTC,
		"nanoutc":  gen.TimeUnitNanoUTC,
	}
	for in, want := range times {
		got, err := parseTimeUnit(in)
		if err != nil || got != want {
			t.Errorf("parseTimeUnit(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
	if _, err := parseTimeUnit("hour"); err == nil {
		t.Error("parseTimeUnit(hour) = nil error")
	}
}

func TestApplyGenParams(t *testing.T) {
	t.Parallel()
	ps, err := validateParams(scopePackage, mustParse(t, "path=example.com/app;package=app;import=example.com/x;import=example.com/y:y;any=Login,Count;anydefined=Count"))
	if err != nil {
		t.Fatal(err)
	}
	var gen GenConfig
	if err = applyGenParams(&gen, ps); err != nil {
		t.Fatalf("applyGenParams: %v", err)
	}
	if gen.Path != "example.com/app" || gen.Package != "app" {
		t.Errorf("path/package = %q/%q", gen.Path, gen.Package)
	}
	if len(gen.Imports) != 2 || gen.Imports[1].Alias != "y" {
		t.Errorf("imports = %#v", gen.Imports)
	}
	if len(gen.Any) != 2 || len(gen.AnyDefined) != 1 {
		t.Errorf("any = %#v, anydefined = %#v", gen.Any, gen.AnyDefined)
	}
}

func TestApplyTypeParams(t *testing.T) {
	t.Parallel()
	ps, err := validateParams(scopeType, mustParse(t,
		"stream;interface;impls=Circle,Square;marshaller"))
	if err != nil {
		t.Fatal(err)
	}
	ty := &Type{Name: "Shape", Kind: KindInterface}
	stream, unsafe, notUnsafe, err := applyTypeParams(ty, ps)
	if err != nil {
		t.Fatalf("applyTypeParams: %v", err)
	}
	if !stream || unsafe || notUnsafe {
		t.Errorf("mode flags = %v/%v/%v", stream, unsafe, notUnsafe)
	}
	if !ty.Interface || !ty.Marshaller || len(ty.Impls) != 2 {
		t.Errorf("interface = %#v", ty)
	}
	if ty.Typed {
		t.Error("typed was kept for an interface")
	}
}

func TestApplyTypeParamsVersioned(t *testing.T) {
	t.Parallel()
	ps, err := validateParams(scopeType, mustParse(t,
		"versioned;versions=PersonV1:toV2,PersonV2;serializer=PersonCodec;num=fixed"))
	if err != nil {
		t.Fatal(err)
	}
	ty := &Type{Name: "Person", Kind: KindDefined}
	if _, _, _, err = applyTypeParams(ty, ps); err != nil {
		t.Fatalf("applyTypeParams: %v", err)
	}
	if !ty.Versioned || len(ty.Versions) != 2 {
		t.Fatalf("versions = %#v", ty.Versions)
	}
	if ty.Versions[0].Migration != "toV2" || ty.Versions[1].Migration != "" {
		t.Errorf("migrations = %q/%q", ty.Versions[0].Migration, ty.Versions[1].Migration)
	}
	if ty.Serializer != "PersonCodec" {
		t.Errorf("serializer = %q", ty.Serializer)
	}
	if ty.TypeOpts.NumEncoding == nil || *ty.TypeOpts.NumEncoding != gen.NumEncodingFixed {
		t.Errorf("num encoding = %v", ty.TypeOpts.NumEncoding)
	}
}

func TestApplyTypeParamsErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		text string
		kind Kind
		want string
	}{
		{"interface;versioned", KindInterface, "mutually exclusive"},
		{"register", KindStruct, "register requires interface"},
		{"marshaller", KindStruct, "marshaller requires interface"},
		{"impls=A", KindStruct, "impls requires interface"},
		{"interface;definedimpls=A", KindInterface, "definedimpls requires"},
		{"versions=A,B", KindStruct, "versions requires versioned"},
		{"versioned;versions=A,B", KindStruct, "exactly one current version"},
		{"versioned;versions=A:a,B:b", KindStruct, "exactly one current version"},
		{"typeid=123", KindStruct, "typeid"},
		{"typeid=zz", KindStruct, "typeid"},
		{"num=binary", KindStruct, "number encoding"},
		{"time=hour", KindStruct, "time unit"},
		{"serializer=1x", KindStruct, "not an identifier"},
		{"typed", KindInterface, "typed does not apply"},
	}
	for _, tt := range tests {
		ps, err := validateParams(scopeType, mustParse(t, tt.text))
		if err != nil {
			t.Fatalf("validateParams(%q): %v", tt.text, err)
		}
		ty := &Type{Name: "X", Kind: tt.kind}
		_, _, _, err = applyTypeParams(ty, ps)
		if err == nil {
			t.Errorf("applyTypeParams(%q, %v) = nil error; want %q", tt.text, tt.kind, tt.want)
			continue
		}
		if !strings.Contains(err.Error(), tt.want) {
			t.Errorf("applyTypeParams(%q) error = %v; want it to contain %q", tt.text, err, tt.want)
		}
	}
}

func TestApplyFieldParams(t *testing.T) {
	t.Parallel()
	ps, err := validateParams(scopeField, mustParse(t, "validator=validateBorn;time=secutc;lenenc=fixed"))
	if err != nil {
		t.Fatal(err)
	}
	var f Field
	if f.Name = "Born"; f.Name == "" {
		t.Fatal("unreachable")
	}
	if err = applyFieldParams(&f, ps); err != nil {
		t.Fatalf("applyFieldParams: %v", err)
	}
	if f.Ignore || f.TypeOpts.Validator != "validateBorn" {
		t.Errorf("field = %#v", f)
	}
	if f.TypeOpts.TimeUnit == nil || *f.TypeOpts.TimeUnit != gen.TimeUnitSecUTC {
		t.Errorf("time unit = %v", f.TypeOpts.TimeUnit)
	}
	if f.TypeOpts.LenEnc == nil || *f.TypeOpts.LenEnc != gen.NumEncodingFixed {
		t.Errorf("len encoding = %v", f.TypeOpts.LenEnc)
	}

	ps, err = validateParams(scopeField, mustParse(t, "ignore;validator=x"))
	if err != nil {
		t.Fatal(err)
	}
	if err = applyFieldParams(&f, ps); err == nil {
		t.Error("ignore combined with another option = nil error")
	}
}

func TestMergeTypeConfig(t *testing.T) {
	t.Parallel()
	num := gen.NumEncodingFixed
	unit := gen.TimeUnitMilli
	base := TypeConfig{NumEncoding: &num, Validator: "base"}
	got := mergeTypeConfig(base, TypeConfig{TimeUnit: &unit})
	if got.NumEncoding == nil || *got.NumEncoding != num {
		t.Errorf("num encoding not inherited: %v", got.NumEncoding)
	}
	if got.Validator != "base" {
		t.Errorf("validator not inherited: %q", got.Validator)
	}
	if got.TimeUnit == nil || *got.TimeUnit != unit {
		t.Errorf("time unit not applied: %v", got.TimeUnit)
	}
}

func mustParse(t *testing.T, text string) params {
	t.Helper()
	ps, err := parseDirective(text)
	if err != nil {
		t.Fatalf("parseDirective(%q): %v", text, err)
	}
	return ps
}

func TestApplyGenParamsTypeHash(t *testing.T) {
	t.Parallel()
	var gc GenConfig
	if err := applyGenParams(&gc, mustParse(t, "typehash=32")); err != nil {
		t.Fatalf("applyGenParams: %v", err)
	}
	if gc.TypeHash != gen.TypeHash32 {
		t.Fatalf("TypeHash = %v, want TypeHash32", gc.TypeHash)
	}
	if err := applyGenParams(&gc, mustParse(t, "typehash=64")); err == nil {
		t.Fatal("applyGenParams accepted conflicting typehash values")
	}
	var bad GenConfig
	if err := applyGenParams(&bad, mustParse(t, "typehash=48")); err == nil {
		t.Fatal("applyGenParams accepted typehash=48")
	}
}

func TestApplyTypeParamsTypeID(t *testing.T) {
	t.Parallel()
	ps := mustParse(t, "typeid=0x00112233;typed")
	ty := &Type{Name: "X", Kind: KindStruct}
	if _, _, _, err := applyTypeParams(ty, ps); err != nil {
		t.Fatalf("applyTypeParams: %v", err)
	}
	if !ty.TypeID.Equal(binco.MustTypeFromHex("00112233")) {
		t.Fatalf("TypeID = %v", ty.TypeID)
	}

	for _, text := range []string{
		"interface;impls=A;typeid=01",
		"versioned;versions=A,B;typeid=01",
	} {
		ty := &Type{Name: "X", Kind: KindInterface}
		if _, _, _, err := applyTypeParams(ty, mustParse(t, text)); err == nil {
			t.Fatalf("applyTypeParams(%q) accepted typeid", text)
		}
	}
}
