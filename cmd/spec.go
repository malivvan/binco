package main

import (
	"fmt"
	"go/token"
	"strings"

	"github.com/malivvan/binco/gen"
)

// Package is the configuration scanned out of one Go package.
type Package struct {
	Dir        string
	ImportPath string
	Name       string
	Gen        GenConfig
	Types      []*Type
}

// Directed reports whether the package has anything to generate.
func (p *Package) Directed() bool {
	return len(p.Types) > 0
}

// GenConfig is the package-scope configuration.
type GenConfig struct {
	Byte    bool
	Wire    bool
	Hash    bool
	String  bool
	Mode    gen.Mode
	Path    string // "" means the import path reported by go list
	Package string // "" means the package name reported by go list
	Imports []Import
	// TypeOpts are the defaults every directed type inherits.
	TypeOpts TypeConfig
}

// Import is one WithImport or WithImportAlias entry.
type Import struct {
	Path  string
	Alias string
}

// Kind is the AST shape of a directed type declaration.
type Kind int

const (
	// KindDefined is a named type that is not a struct or an interface.
	KindDefined Kind = iota
	// KindStruct is a `type X struct{...}` declaration.
	KindStruct
)

// String names the kind in errors.
func (k Kind) String() string {
	switch k {
	case KindDefined:
		return "defined type"
	case KindStruct:
		return "struct"
	default:
		return "unknown"
	}
}

// Type is one directed type declaration.
type Type struct {
	Name string
	Kind Kind
	Ref  TypeRef

	// Serializer is the WithSerializer name ("" means none).
	Serializer string

	// TypeOpts holds the options of a defined type; for a struct they are the
	// defaults of its fields.
	TypeOpts TypeConfig
	// UnderlyingTime marks a struct that wraps time.Time; the bool says whether
	// the directive named a unit in UnderlyingTimeUnit.
	UnderlyingTime     bool
	UnderlyingTimeUnit *gen.TimeUnit

	// Instances lists the concrete instantiations of a generic declaration.
	Instances []Instance

	// Fields lists every struct field in declaration order, directed or not.
	Fields []*Field
}

// Instance is one concrete instantiation of a generic type declaration.
type Instance struct {
	Ref        TypeRef
	Serializer string
}

// TypeConfig is the subset of type options a directive can set.
type TypeConfig struct {
	NumEncoding   *gen.NumEncoding
	TimeUnit      *gen.TimeUnit
	Validator     string
	LenEnc        *gen.NumEncoding
	LenValidator  string
	ElemValidator string
	KeyValidator  string
}

// Field is one struct field.
type Field struct {
	Name     string
	TypeOpts TypeConfig
	Ignore   bool
}

// TypeRef is a type named in a directive.
//
// ImportPath is empty for a type in the target package; a foreign reference
// carries the import path it belongs to. Args holds the generic arguments.
type TypeRef struct {
	ImportPath string
	Name       string
	Args       []TypeRef
}

// String renders the reference in directive syntax.
func (r TypeRef) String() string {
	var b strings.Builder
	if r.ImportPath != "" {
		b.WriteString(r.ImportPath)
		b.WriteByte('.')
	}
	b.WriteString(r.Name)
	if len(r.Args) > 0 {
		b.WriteByte('[')
		for i, arg := range r.Args {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(arg.String())
		}
		b.WriteByte(']')
	}
	return b.String()
}

// parseTypeRef parses a type reference as it appears in a directive value.
//
// A reference whose qualifier contains a slash or a dot is foreign: the text
// before the last top-level dot is its import path.
func parseTypeRef(s string) (TypeRef, error) {
	if s == "" {
		return TypeRef{}, fmt.Errorf("empty type reference")
	}
	dot := lastTopLevelDot(s)
	if dot < 0 {
		return parseLocalTypeRef(s)
	}
	path, name := s[:dot], s[dot+1:]
	if !strings.Contains(path, "/") && !strings.Contains(path, ".") {
		return TypeRef{}, fmt.Errorf("invalid foreign type reference %q: %q is not an import path", s, path)
	}
	if strings.IndexFunc(path, func(r rune) bool { return r == ' ' || r == '\t' }) >= 0 {
		return TypeRef{}, fmt.Errorf("invalid foreign type reference %q: import path contains whitespace", s)
	}
	local, err := parseLocalTypeRef(name)
	if err != nil {
		return TypeRef{}, fmt.Errorf("invalid type reference %q: %w", s, err)
	}
	local.ImportPath = path
	return local, nil
}

// parseInstance parses <TypeRef>[:<SerializerName>].
func parseInstance(s string) (Instance, error) {
	refText, name := s, ""
	if i := strings.LastIndexByte(s, ':'); i >= 0 {
		refText, name = s[:i], s[i+1:]
		if !token.IsIdentifier(name) {
			return Instance{}, fmt.Errorf("%q is not a serializer identifier", name)
		}
	}
	ref, err := parseTypeRef(refText)
	if err != nil {
		return Instance{}, err
	}
	return Instance{Ref: ref, Serializer: name}, nil
}

// lastTopLevelDot returns the index of the last '.' outside brackets, or -1.
func lastTopLevelDot(s string) int {
	depth := 0
	last := -1
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '[':
			depth++
		case ']':
			depth--
		case '.':
			if depth == 0 {
				last = i
			}
		}
	}
	return last
}

// parseLocalTypeRef parses `Ident` or `Ident[Arg,...]`.
func parseLocalTypeRef(s string) (TypeRef, error) {
	p := &refParser{s: s}
	ref, err := p.parseRef()
	if err != nil {
		return TypeRef{}, err
	}
	if p.i != len(p.s) {
		return TypeRef{}, fmt.Errorf("unexpected %q", p.s[p.i:])
	}
	return ref, nil
}

type refParser struct {
	s string
	i int
}

func (p *refParser) parseRef() (TypeRef, error) {
	name := p.ident()
	if name == "" {
		return TypeRef{}, fmt.Errorf("expected a type name in %q", p.s)
	}
	if !token.IsIdentifier(name) {
		return TypeRef{}, fmt.Errorf("%q is not a type identifier", name)
	}
	ref := TypeRef{Name: name}
	if p.i >= len(p.s) || p.s[p.i] != '[' {
		return ref, nil
	}
	p.i++ // '['
	for {
		arg, err := p.parseRef()
		if err != nil {
			return TypeRef{}, err
		}
		ref.Args = append(ref.Args, arg)
		if p.i >= len(p.s) {
			return TypeRef{}, fmt.Errorf("unclosed '[' in %q", p.s)
		}
		switch p.s[p.i] {
		case ',':
			p.i++
			continue
		case ']':
			p.i++
			return ref, nil
		default:
			return TypeRef{}, fmt.Errorf("unexpected %q in %q", p.s[p.i:], p.s)
		}
	}
}

func (p *refParser) ident() string {
	start := p.i
	for p.i < len(p.s) {
		c := p.s[p.i]
		if c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' {
			p.i++
			continue
		}
		break
	}
	return p.s[start:p.i]
}

// checkModeFlags rejects a directive that selects both unsafe and hybrid.
func checkModeFlags(ps params) error {
	if ps.has("unsafe") && ps.has("hybrid") {
		return fmt.Errorf("unsafe and hybrid are mutually exclusive")
	}
	return nil
}

// directiveFormats are the output formats one directive selects.
type directiveFormats struct {
	byte   bool
	wire   bool
	hash   bool
	string bool
}

// parseNumEncoding resolves a directive spelling to a gen encoding.
func parseNumEncoding(s string) (gen.NumEncoding, error) {
	switch s {
	case "varint":
		return gen.NumEncodingVarint, nil
	case "varintpositive":
		return gen.NumEncodingVarintPositive, nil
	case "fixed":
		return gen.NumEncodingFixed, nil
	case "undefined":
		return gen.NumEncodingUndefined, nil
	default:
		return 0, fmt.Errorf("unknown number encoding %q", s)
	}
}

// parseTimeUnit resolves a directive spelling to a gen time unit.
func parseTimeUnit(s string) (gen.TimeUnit, error) {
	switch s {
	case "sec":
		return gen.TimeUnitSec, nil
	case "milli":
		return gen.TimeUnitMilli, nil
	case "micro":
		return gen.TimeUnitMicro, nil
	case "nano":
		return gen.TimeUnitNano, nil
	case "secutc":
		return gen.TimeUnitSecUTC, nil
	case "milliutc":
		return gen.TimeUnitMilliUTC, nil
	case "microutc":
		return gen.TimeUnitMicroUTC, nil
	case "nanoutc":
		return gen.TimeUnitNanoUTC, nil
	default:
		return 0, fmt.Errorf("unknown time unit %q", s)
	}
}

// parseTypeConfig reads the type-option keys shared by every scope.
func parseTypeConfig(ps params, o *TypeConfig) error {
	if v, ok := ps.get("num"); ok {
		enc, err := parseNumEncoding(v)
		if err != nil {
			return err
		}
		o.NumEncoding = &enc
	}
	if v, ok := ps.get("lenenc"); ok {
		enc, err := parseNumEncoding(v)
		if err != nil {
			return fmt.Errorf("lenenc: %w", err)
		}
		o.LenEnc = &enc
	}
	if v, ok := ps.get("time"); ok {
		unit, err := parseTimeUnit(v)
		if err != nil {
			return err
		}
		o.TimeUnit = &unit
	}
	if v, ok := ps.get("validator"); ok {
		o.Validator = v
	}
	if v, ok := ps.get("lenvalidator"); ok {
		o.LenValidator = v
	}
	if v, ok := ps.get("elemvalidator"); ok {
		o.ElemValidator = v
	}
	if v, ok := ps.get("keyvalidator"); ok {
		o.KeyValidator = v
	}
	return nil
}

// mergeTypeConfig returns base overlaid with every value set in over.
func mergeTypeConfig(base, over TypeConfig) TypeConfig {
	out := base
	if over.NumEncoding != nil {
		out.NumEncoding = over.NumEncoding
	}
	if over.TimeUnit != nil {
		out.TimeUnit = over.TimeUnit
	}
	if over.Validator != "" {
		out.Validator = over.Validator
	}
	if over.LenEnc != nil {
		out.LenEnc = over.LenEnc
	}
	if over.LenValidator != "" {
		out.LenValidator = over.LenValidator
	}
	if over.ElemValidator != "" {
		out.ElemValidator = over.ElemValidator
	}
	if over.KeyValidator != "" {
		out.KeyValidator = over.KeyValidator
	}
	return out
}

// applyGenParams fills the package-scope configuration.
func applyGenParams(gc *GenConfig, ps params) error {
	if err := checkModeFlags(ps); err != nil {
		return err
	}
	if v, ok := ps.get("path"); ok {
		gc.Path = v
	}
	if v, ok := ps.get("package"); ok {
		if !token.IsIdentifier(v) {
			return fmt.Errorf("package: %q is not an identifier", v)
		}
		gc.Package = v
	}
	for _, v := range ps.getAll("import") {
		imp := Import{Path: v}
		if i := strings.LastIndexByte(v, ':'); i >= 0 {
			imp.Path, imp.Alias = v[:i], v[i+1:]
			if !token.IsIdentifier(imp.Alias) {
				return fmt.Errorf("import: %q is not an identifier", imp.Alias)
			}
		}
		if imp.Path == "" {
			return fmt.Errorf("import: empty import path")
		}
		gc.Imports = append(gc.Imports, imp)
	}
	return parseTypeConfig(ps, &gc.TypeOpts)
}

// applyTypeParams fills one type declaration. The format and mode flags are
// returned so the package can hoist and reconcile them.
func applyTypeParams(t *Type, ps params) (formats directiveFormats, unsafe, notUnsafe bool, err error) {
	if err = checkModeFlags(ps); err != nil {
		return directiveFormats{}, false, false, err
	}
	formats = directiveFormats{
		byte:   ps.has("byte"),
		wire:   ps.has("wire"),
		hash:   ps.has("hash"),
		string: ps.has("string"),
	}
	unsafe, notUnsafe = ps.has("unsafe"), ps.has("hybrid")
	t.UnderlyingTime = ps.has("underlyingtime")

	if v, ok := ps.get("serializer"); ok {
		if !token.IsIdentifier(v) {
			return directiveFormats{}, false, false, fmt.Errorf("serializer: %q is not an identifier", v)
		}
		t.Serializer = v
	}
	if v, ok := ps.get("underlyingtime"); ok {
		unit, unitErr := parseTimeUnit(v)
		if unitErr != nil {
			return directiveFormats{}, false, false, fmt.Errorf("underlyingtime: %w", unitErr)
		}
		t.UnderlyingTime = true
		t.UnderlyingTimeUnit = &unit
	}
	if err = parseTypeConfig(ps, &t.TypeOpts); err != nil {
		return directiveFormats{}, false, false, err
	}
	for _, v := range ps.getAll("instances") {
		inst, instErr := parseInstance(v)
		if instErr != nil {
			return directiveFormats{}, false, false, fmt.Errorf("instances: %w", instErr)
		}
		t.Instances = append(t.Instances, inst)
	}
	return formats, unsafe, notUnsafe, nil
}

// applyFieldParams fills one field's options.
func applyFieldParams(f *Field, ps params) error {
	f.Ignore = ps.has("ignore")
	if f.Ignore && len(ps) > 1 {
		return fmt.Errorf("ignore cannot be combined with other field options")
	}
	return parseTypeConfig(ps, &f.TypeOpts)
}
