package main

import (
	"go/ast"
	"testing"

	"github.com/malivvan/binco/gen"
)

func TestKindString(t *testing.T) {
	for _, tc := range []struct {
		kind Kind
		want string
	}{
		{KindDefined, "defined type"},
		{KindStruct, "struct"},
		{Kind(99), "unknown"},
	} {
		if got := tc.kind.String(); got != tc.want {
			t.Fatalf("Kind(%d).String() = %q, want %q", tc.kind, got, tc.want)
		}
	}
}

func TestFieldName(t *testing.T) {
	if got := fieldName(&ast.Field{Names: []*ast.Ident{ast.NewIdent("Name")}}); got != "Name" {
		t.Fatalf("fieldName(named) = %q", got)
	}
	if got := fieldName(&ast.Field{}); got != "embedded field" {
		t.Fatalf("fieldName(embedded) = %q", got)
	}
}

func TestUsesTypeParam(t *testing.T) {
	params := map[string]bool{"T": true}
	if !usesTypeParam(TypeRef{Name: "T"}, params) {
		t.Fatal("a direct type parameter should match")
	}
	if !usesTypeParam(TypeRef{Name: "Slice", Args: []TypeRef{{Name: "T"}}}, params) {
		t.Fatal("a nested type parameter should match")
	}
	if usesTypeParam(TypeRef{Name: "int"}, params) {
		t.Fatal("a concrete type should not match")
	}
}

func TestEncodingAndTimeNames(t *testing.T) {
	nums := []struct {
		enc  gen.NumEncoding
		want string
	}{
		{gen.NumEncodingVarint, "NumEncodingVarint"},
		{gen.NumEncodingVarintPositive, "NumEncodingVarintPositive"},
		{gen.NumEncodingFixed, "NumEncodingFixed"},
		{gen.NumEncodingUndefined, "NumEncodingUndefined"},
	}
	for _, tc := range nums {
		if got := numEncodingName(tc.enc); got != tc.want {
			t.Fatalf("numEncodingName(%v) = %q, want %q", tc.enc, got, tc.want)
		}
	}

	times := []struct {
		unit gen.TimeUnit
		want string
	}{
		{gen.TimeUnitSec, "TimeUnitSec"},
		{gen.TimeUnitMilli, "TimeUnitMilli"},
		{gen.TimeUnitMicro, "TimeUnitMicro"},
		{gen.TimeUnitNano, "TimeUnitNano"},
		{gen.TimeUnitSecUTC, "TimeUnitSecUTC"},
		{gen.TimeUnitMilliUTC, "TimeUnitMilliUTC"},
		{gen.TimeUnitMicroUTC, "TimeUnitMicroUTC"},
		{gen.TimeUnitNanoUTC, "TimeUnitNanoUTC"},
		{gen.TimeUnitUndefined, "TimeUnitUndefined"},
	}
	for _, tc := range times {
		if got := timeUnitName(tc.unit); got != tc.want {
			t.Fatalf("timeUnitName(%v) = %q, want %q", tc.unit, got, tc.want)
		}
	}
}

func TestSetupLogger(t *testing.T) {
	log.mu.Lock()
	old := log.verbose
	log.mu.Unlock()
	defer setupLogger(old)

	setupLogger(true)
	log.mu.Lock()
	got := log.verbose
	log.mu.Unlock()
	if !got {
		t.Fatal("setupLogger(true) did not enable verbose output")
	}
	setupLogger(false)
	log.mu.Lock()
	got = log.verbose
	log.mu.Unlock()
	if got {
		t.Fatal("setupLogger(false) did not disable verbose output")
	}
}
