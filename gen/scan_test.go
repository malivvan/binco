package gen_test

import (
	"errors"
	"github.com/malivvan/binco/gen"
	"strings"
	"testing"
)

type recorder[T gen.QualifiedName] struct {
	events []string
	infos  []gen.TypeInfo[T]
	tops   []gen.TypeOptions
}

func (r *recorder[T]) ProcessType(t gen.TypeInfo[T], tops gen.TypeOptions) error {
	r.events = append(r.events, "type:"+string(t.Name))
	r.infos = append(r.infos, t)
	r.tops = append(r.tops, tops)
	return nil
}

func (r *recorder[T]) ProcessLeftSquare()  { r.events = append(r.events, "[") }
func (r *recorder[T]) ProcessComma()       { r.events = append(r.events, ",") }
func (r *recorder[T]) ProcessRightSquare() { r.events = append(r.events, "]") }

func events(events []string) string {
	out := ""
	for i, e := range events {
		if i > 0 {
			out += " "
		}
		out += e
	}
	return out
}

func TestScan(t *testing.T) {
	tests := []struct {
		name       string
		scan       gen.FullName
		wantEvents string
	}{
		{"primitive", "int", "type:int"},
		{"defined", "pkg.Type", "type:Type"},
		{"pointer", "*pkg.Type", "type:Type"},
		{"array", "[3]int", "type:[3]int type:int"},
		{"slice", "[]pkg.Type", "type:[]pkg.Type type:Type"},
		{"map", "map[string]int", "type:map[string]int [ type:string ] type:int"},
		{"empty interface", "any", "type:any"},
		{"pointer to empty interface", "*any", "type:any"},
		{"map of empty interface", "map[string]any",
			"type:map[string]any [ type:string ] type:any"},
		{"nested map", "map[string][]int",
			"type:map[string][]int [ type:string ] type:[]int type:int"},
		{"generic", "pkg.Type[pkg.Param]", "type:Type [ type:Param ]"},
		{"two params", "pkg.Type[pkg.A, pkg.B]", "type:Type [ type:A , type:B ]"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := &recorder[gen.FullName]{}
			if err := gen.Scan(gen.ScanConfig{}, tc.scan, r, gen.TypeOptions{}); err != nil {
				t.Fatalf("Scan: %v", err)
			}
			if got := events(r.events); got != tc.wantEvents {
				t.Fatalf("events = %q, want %q", got, tc.wantEvents)
			}
		})
	}
}

func TestScanTypeInfo(t *testing.T) {
	r := &recorder[gen.FullName]{}
	if err := gen.Scan(gen.ScanConfig{},
		"*github.com/user/project/types.Foo", r, gen.TypeOptions{}); err != nil {
		t.Fatalf("Scan: %v", err)
	}
	info := r.infos[0]
	if info.Kind != gen.KindDefined {
		t.Fatalf("Kind = %v, want KindDefined", info.Kind)
	}
	if info.Stars != "*" {
		t.Fatalf("Stars = %q, want *", info.Stars)
	}
	if info.PkgPath != "github.com/user/project" {
		t.Fatalf("PkgPath = %q", info.PkgPath)
	}
	if info.Package != "types" {
		t.Fatalf("Package = %q", info.Package)
	}
	if info.Name != "Foo" {
		t.Fatalf("Name = %q", info.Name)
	}
	if info.Position != gen.PositionUndefined {
		t.Fatalf("Position = %v", info.Position)
	}
}

func TestScanContainerInfo(t *testing.T) {
	r := &recorder[gen.FullName]{}
	if err := gen.Scan(gen.ScanConfig{}, "map[string][]int", r, gen.TypeOptions{}); err != nil {
		t.Fatalf("Scan: %v", err)
	}
	m := r.infos[0]
	if m.Kind != gen.KindMap || m.KeyType != "string" || m.ElemType != "[]int" {
		t.Fatalf("unexpected map info %+v", m)
	}
	if r.infos[1].Position != gen.PositionKey {
		t.Fatalf("key position = %v", r.infos[1].Position)
	}
	if r.infos[2].Position != gen.PositionElem {
		t.Fatalf("elem position = %v", r.infos[2].Position)
	}
	if r.infos[2].Kind != gen.KindSlice || r.infos[2].ElemType != "int" {
		t.Fatalf("unexpected slice info %+v", r.infos[2])
	}
}

func TestScanArrayInfo(t *testing.T) {
	r := &recorder[gen.FullName]{}
	if err := gen.Scan(gen.ScanConfig{}, "*[4][]byte", r, gen.TypeOptions{}); err != nil {
		t.Fatalf("Scan: %v", err)
	}
	a := r.infos[0]
	if a.Kind != gen.KindArray || a.Stars != "*" || a.ArrLength != "4" || a.ElemType != "[]byte" {
		t.Fatalf("unexpected array info %+v", a)
	}
}

func TestScanWithoutParams(t *testing.T) {
	r := &recorder[gen.FullName]{}
	if err := gen.Scan(gen.ScanConfig{WithoutParams: true}, "pkg.Type[pkg.A]", r,
		gen.TypeOptions{}); err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if got, want := events(r.events), "type:Type"; got != want {
		t.Fatalf("events = %q, want %q", got, want)
	}
}

func TestScanErrors(t *testing.T) {
	r := &recorder[gen.FullName]{}
	err := gen.Scan(gen.ScanConfig{}, "struct{}", r, gen.TypeOptions{})
	if err == nil {
		t.Fatal("Scan of an unsupported name returned no error")
	}
	if want := gen.NewUnsupportedQualifiedNameError(gen.FullName("struct{}")); err.Error() != want.Error() {
		t.Fatalf("error = %v, want %v", err, want)
	}
}

func TestScanToptsPropagation(t *testing.T) {
	r := &recorder[gen.FullName]{}
	tops := gen.TypeOptions{LenValidator: "Validate"}
	if err := gen.Scan(gen.ScanConfig{}, "[]int", r, tops); err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if r.tops[0].LenValidator != "Validate" {
		t.Fatalf("options were not passed to the container")
	}
	if r.tops[1].LenValidator != "" {
		t.Fatalf("options were passed to the element")
	}
}

func TestParseContainerType(t *testing.T) {
	if _, _, _, kind, ok := gen.ParseContainerType(gen.FullName("[3]int")); !ok || kind != gen.KindArray {
		t.Fatalf("array: ok=%v kind=%v", ok, kind)
	}
	if _, _, _, kind, ok := gen.ParseContainerType(gen.FullName("[]int")); !ok || kind != gen.KindSlice {
		t.Fatalf("slice: ok=%v kind=%v", ok, kind)
	}
	if _, _, _, kind, ok := gen.ParseContainerType(gen.FullName("map[int]string")); !ok || kind != gen.KindMap {
		t.Fatalf("map: ok=%v kind=%v", ok, kind)
	}
	if _, _, _, _, ok := gen.ParseContainerType(gen.FullName("int")); ok {
		t.Fatal("a primitive was parsed as a container")
	}
}

// failingOp fails when it meets a type whose name contains failOn, or on the
// callAt-th call when callAt is not zero.
type failingOp struct {
	failOn string
	callAt int
	calls  int
	err    error
}

func (o *failingOp) ProcessType(t gen.TypeInfo[gen.CompleteName], tops gen.TypeOptions) error {
	o.calls++
	if o.callAt > 0 && o.calls == o.callAt {
		return o.err
	}
	if o.failOn != "" && strings.Contains(string(t.Name), o.failOn) {
		return o.err
	}
	return nil
}
func (o *failingOp) ProcessLeftSquare()  {}
func (o *failingOp) ProcessComma()       {}
func (o *failingOp) ProcessRightSquare() {}

// TestScanPropagatesOpErrors checks that an error from any level of a name stops
// the scan and is returned unchanged.
func TestScanPropagatesOpErrors(t *testing.T) {
	boom := errors.New("boom")
	cases := []struct {
		name   string
		cfg    gen.ScanConfig
		scan   gen.CompleteName
		failOn string
		callAt int
	}{
		{"container", gen.ScanConfig{}, "[]example.com/p.Foo", "Foo", 0},
		// A map reports its key and its element in one type name, so the key
		// error is reached by failing on the second type the scan reports.
		{"container key", gen.ScanConfig{}, "map[example.com/p.Key]example.com/p.Value", "", 2},
		{"defined", gen.ScanConfig{}, "example.com/p.Foo", "Foo", 0},
		{"type parameter", gen.ScanConfig{}, "example.com/p.Gen[example.com/p.Param]", "Param", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			op := &failingOp{failOn: tc.failOn, callAt: tc.callAt, err: boom}
			if err := gen.Scan(tc.cfg, tc.scan, op, gen.TypeOptions{}); !errors.Is(err, boom) {
				t.Fatalf("Scan(%q) = %v, want %v", tc.scan, err, boom)
			}
		})
	}
}

// countingOp records how many types it saw.
type countingOp struct{ types int }

func (o *countingOp) ProcessType(t gen.TypeInfo[gen.CompleteName], tops gen.TypeOptions) error {
	o.types++
	return nil
}
func (o *countingOp) ProcessLeftSquare()  {}
func (o *countingOp) ProcessComma()       {}
func (o *countingOp) ProcessRightSquare() {}

// TestWithoutParamsSkipsTypeParameters checks the config flag that ignores the
// parameters of a generic name.
func TestWithoutParamsSkipsTypeParameters(t *testing.T) {
	with := &countingOp{}
	if err := gen.Scan(gen.ScanConfig{}, "example.com/p.Gen[example.com/p.Param]", with, gen.TypeOptions{}); err != nil {
		t.Fatalf("Scan: %v", err)
	}
	without := &countingOp{}
	if err := gen.Scan(gen.ScanConfig{WithoutParams: true}, "example.com/p.Gen[example.com/p.Param]", without, gen.TypeOptions{}); err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if without.types >= with.types {
		t.Fatalf("WithoutParams saw %d types, with parameters %d", without.types, with.types)
	}
}

func TestParseMap(t *testing.T) {
	tests := []struct {
		name string
		in   gen.FullName
		ok   bool
		key  gen.FullName
		elem gen.FullName
	}{
		{"map", "map[string]int", true, "string", "int"},
		{"pointer to map", "*map[string][]int", true, "string", "[]int"},
		{"nested key", "map[[2]int]pkg.A", true, "[2]int", "pkg.A"},
		{"not a map", "pkg.Type", false, "", ""},
		{"unbalanced", "map[string", false, "", ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			info, key, elem, ok := gen.ContainerName[gen.FullName](tc.in).ParseMap()
			if ok != tc.ok {
				t.Fatalf("ParseMap(%q) ok = %v, want %v", tc.in, ok, tc.ok)
			}
			if !ok {
				return
			}
			if key != tc.key || elem != tc.elem {
				t.Fatalf("ParseMap(%q) = (%q, %q), want (%q, %q)",
					tc.in, key, elem, tc.key, tc.elem)
			}
			if info.KeyType != tc.key || info.ElemType != tc.elem {
				t.Fatalf("ParseMap(%q) info = %+v", tc.in, info)
			}
		})
	}
}

func TestScanNestedParams(t *testing.T) {
	r := &recorder[gen.FullName]{}
	if err := gen.Scan(gen.ScanConfig{}, "pkg.Type[[]int, map[string]int]", r,
		gen.TypeOptions{}); err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if r.events[0] != "type:Type" {
		t.Fatalf("first event = %q, want the outer type", r.events[0])
	}
	if len(r.infos) < 4 {
		t.Fatalf("parameters were not scanned: %d types, events %q", len(r.infos), events(r.events))
	}
}

func TestScanWithoutParamsSkipsNestedParams(t *testing.T) {
	r := &recorder[gen.FullName]{}
	if err := gen.Scan(gen.ScanConfig{WithoutParams: true},
		"pkg.Type[[]int, map[string]int]", r, gen.TypeOptions{}); err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if got, want := events(r.events), "type:Type"; got != want {
		t.Fatalf("events = %q, want %q", got, want)
	}
	if len(r.infos) != 1 {
		t.Fatalf("parameters were scanned: %d types", len(r.infos))
	}
}

func TestParseAnyType(t *testing.T) {
	tests := []struct {
		name  gen.FullName
		ok    bool
		stars string
	}{
		{"any", true, ""},
		{"*any", true, "*"},
		{"interface{}", true, ""},
		{"interface {}", true, ""},
		{"*interface{}", true, "*"},
		{"anything", false, ""},
		{"pkg.any", false, ""},
		{"", false, ""},
	}
	for _, tc := range tests {
		t.Run(string(tc.name), func(t *testing.T) {
			info, ok := gen.ParseAnyType(tc.name)
			if ok != tc.ok {
				t.Fatalf("ParseAnyType(%q) ok = %v, want %v", tc.name, ok, tc.ok)
			}
			if !ok {
				return
			}
			if info.Name != gen.TypeName("any") || info.Kind != gen.KindAny {
				t.Fatalf("ParseAnyType(%q) = %+v", tc.name, info)
			}
			if info.Stars != tc.stars {
				t.Fatalf("ParseAnyType(%q) Stars = %q, want %q", tc.name, info.Stars, tc.stars)
			}
		})
	}
}
