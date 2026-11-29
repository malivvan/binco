package gen_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/gen"
	testdata "github.com/malivvan/binco/gen/test"
)

func TestTypeHashGoldenVectors(t *testing.T) {
	const identity = "example.com/app.Foo"
	vectors := []struct {
		name string
		hash gen.TypeHash
		want string
	}{
		{"xxh32", gen.TypeHash32, "1f82dd8a"},
		{"xxh3-64", gen.TypeHash64, "e3759a5bb3baf793"},
		{"xxh3-128", gen.TypeHash128, "57f566c50e61b920e7575967224a68ee"},
		{"highway-256", gen.TypeHash256, "0e8f4f451de831cfee3f9354d8fb932dd4e1d20a952e6d5f2390fc4ee0787aec"},
	}
	for _, tc := range vectors {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.hash.Sum(identity)
			if got.Hex() != tc.want {
				t.Fatalf("Sum(%q) = %s, want %s", identity, got.Hex(), tc.want)
			}
			if len(got) != tc.hash.Size() {
				t.Fatalf("Sum length = %d, want %d", len(got), tc.hash.Size())
			}
		})
	}
}

func TestTypeHashSizesAndDefault(t *testing.T) {
	if gen.TypeHashDefault.Bits() != 64 || gen.TypeHashDefault.Size() != 8 {
		t.Fatalf("TypeHashDefault = %d bits", gen.TypeHashDefault.Bits())
	}
	for _, tc := range []struct {
		hash gen.TypeHash
		bits int
	}{
		{gen.TypeHash32, 32},
		{gen.TypeHash64, 64},
		{gen.TypeHash128, 128},
		{gen.TypeHash256, 256},
	} {
		if got := tc.hash.Bits(); got != tc.bits {
			t.Fatalf("%v.Bits() = %d, want %d", tc.hash, got, tc.bits)
		}
		if got := tc.hash.Size(); got != tc.bits/8 {
			t.Fatalf("%v.Size() = %d, want %d", tc.hash, got, tc.bits/8)
		}
		if !tc.hash.Valid() {
			t.Fatalf("%v is not valid", tc.hash)
		}
	}
	if gen.TypeHash(99).Valid() {
		t.Fatal("TypeHash(99) is valid")
	}
}

func TestParseTypeHash(t *testing.T) {
	for text, want := range map[string]gen.TypeHash{
		"32":  gen.TypeHash32,
		"64":  gen.TypeHash64,
		"128": gen.TypeHash128,
		"256": gen.TypeHash256,
	} {
		got, err := gen.ParseTypeHash(text)
		if err != nil || got != want {
			t.Fatalf("ParseTypeHash(%q) = (%v, %v), want %v", text, got, err, want)
		}
	}
	for _, text := range []string{"", "48", "xxh64"} {
		if _, err := gen.ParseTypeHash(text); !errors.Is(err, gen.ErrInvalidTypeHash) {
			t.Fatalf("ParseTypeHash(%q) = %v, want ErrInvalidTypeHash", text, err)
		}
	}
}

func TestTypeIdentity(t *testing.T) {
	typ := reflect.TypeFor[binco.Type]()
	got, err := gen.TypeIdentity(typ)
	if err != nil {
		t.Fatalf("TypeIdentity: %v", err)
	}
	if want := typ.PkgPath() + ".Type"; got != want {
		t.Fatalf("TypeIdentity = %q, want %q", got, want)
	}

	fixture := reflect.TypeFor[testdata.StructImpl]()
	got, err = gen.TypeIdentity(fixture)
	if err != nil {
		t.Fatalf("TypeIdentity: %v", err)
	}
	if want := fixture.PkgPath() + ".StructImpl"; got != want {
		t.Fatalf("TypeIdentity = %q, want %q", got, want)
	}

	if _, err = gen.TypeIdentity(reflect.TypeFor[struct{ X int }]()); err == nil {
		t.Fatal("TypeIdentity accepted an unnamed type")
	}
	if _, err = gen.TypeIdentity(nil); err == nil {
		t.Fatal("TypeIdentity accepted a nil type")
	}

	generic := reflect.TypeFor[testdata.Pair[int, string]]()
	got, err = gen.TypeIdentity(generic)
	if err != nil {
		t.Fatalf("TypeIdentity(generic): %v", err)
	}
	if want := generic.PkgPath() + ".Pair[int,string]"; got != want {
		t.Fatalf("TypeIdentity(generic) = %q, want %q", got, want)
	}
}

func TestTypeIDFor(t *testing.T) {
	typ := reflect.TypeFor[testdata.SimpleStruct]()
	for _, h := range []gen.TypeHash{gen.TypeHashDefault, gen.TypeHash32, gen.TypeHash64, gen.TypeHash128, gen.TypeHash256} {
		first, err := gen.TypeIDFor(typ, h)
		if err != nil {
			t.Fatalf("TypeIDFor(%v): %v", h, err)
		}
		second, err := gen.TypeIDFor(typ, h)
		if err != nil {
			t.Fatalf("TypeIDFor(%v): %v", h, err)
		}
		if !first.Equal(second) {
			t.Fatalf("TypeIDFor(%v) is not stable", h)
		}
		if len(first) != h.Size() {
			t.Fatalf("TypeIDFor(%v) length = %d, want %d", h, len(first), h.Size())
		}
	}
}

func TestInvalidTypeHash(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("TypeHash(99).Sum did not panic")
		} else if err, ok := r.(error); !ok || !errors.Is(err, gen.ErrInvalidTypeHash) {
			t.Fatalf("panic value = %v, want ErrInvalidTypeHash", r)
		}
	}()
	gen.TypeHash(99).Sum("example.com/app.Foo")
}
