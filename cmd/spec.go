package main

import (
	"fmt"
	"go/token"
	"strings"

	"github.com/malivvan/binco"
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
	return len(p.Types) > 0 || len(p.Gen.Any) > 0 || len(p.Gen.AnyDefined) > 0
}

// GenConfig is the package-scope configuration.
type GenConfig struct {
	Stream  bool
	Mode    gen.Mode
	Path    string // "" means the import path reported by go list
	Package string // "" means the package name reported by go list
	Imports []Import
	Any     []TypeRef
	// AnyDefined lists the defined-type implementations of the empty interface.
	AnyDefined []TypeRef
	// TypeHash selects the digest used for generated identifiers.
	TypeHash gen.TypeHash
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
	// KindInterface is a `type X interface{...}` declaration.
	KindInterface
)

// String names the kind in errors.
func (k Kind) String() string {
	switch k {
	case KindDefined:
		return "defined type"
	case KindStruct:
		return "struct"
	case KindInterface:
		return "interface"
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
	// TypeID is the explicit identifier from typeid=; nil means "hash the
	// canonical identity".
	TypeID binco.Type
	// Typed adds the typed serializer after the base one.
	Typed bool

	// TypeOpts holds the options of a defined type; for a struct they are the
	// defaults of its fields.
	TypeOpts TypeConfig
	// UnderlyingTime marks a struct that wraps time.Time; the bool says whether
	// the directive named a unit in UnderlyingTimeUnit.
	UnderlyingTime     bool
	UnderlyingTimeUnit *gen.TimeUnit

	// Interface, Register, Impls, DefinedImpls and Marshaller describe an
	// interface declaration.
	Interface    bool
	Register     bool
	Impls        []TypeRef
	DefinedImpls []TypeRef
	Marshaller   bool

	// Versioned and Versions describe a versioned type.
	Versioned bool
	Versions  []Version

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

// Version is one entry of a `versions=` list.
type Version struct {
	Type      TypeRef
	Migration string // "" means the current version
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

// checkModeFlags rejects a directive that selects more than one mode.
func checkModeFlags(ps params) error {
	n := 0
	for _, flag := range []string{"stream", "unsafe", "hybrid"} {
		if ps.has(flag) {
			n++
		}
	}
	if n > 1 {
		return fmt.Errorf("stream, unsafe and hybrid are mutually exclusive")
	}
	return nil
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
	for _, v := range ps.getAll("any") {
		for _, item := range splitList(v) {
			ref, err := parseTypeRef(item)
			if err != nil {
				return fmt.Errorf("any: %w", err)
			}
			gc.Any = append(gc.Any, ref)
		}
	}
	for _, v := range ps.getAll("anydefined") {
		for _, item := range splitList(v) {
			ref, err := parseTypeRef(item)
			if err != nil {
				return fmt.Errorf("anydefined: %w", err)
			}
			gc.AnyDefined = append(gc.AnyDefined, ref)
		}
	}
	if v, ok := ps.get("typehash"); ok {
		h, err := gen.ParseTypeHash(v)
		if err != nil {
			return fmt.Errorf("typehash: %w", err)
		}
		if gc.TypeHash != gen.TypeHashDefault && gc.TypeHash != h {
			return fmt.Errorf("conflicting typehash values %s and %s", gc.TypeHash, h)
		}
		gc.TypeHash = h
	}
	return parseTypeConfig(ps, &gc.TypeOpts)
}

// applyTypeParams fills one type declaration. The mode flags are returned so the
// package can hoist and reconcile them.
func applyTypeParams(t *Type, ps params) (stream, unsafe, notUnsafe bool, err error) {
	if err = checkModeFlags(ps); err != nil {
		return false, false, false, err
	}
	stream, unsafe, notUnsafe = ps.has("stream"), ps.has("unsafe"), ps.has("hybrid")
	t.Interface = ps.has("interface")
	t.Versioned = ps.has("versioned")
	t.Typed = ps.has("typed")
	t.Register = ps.has("register")
	t.Marshaller = ps.has("marshaller")
	t.UnderlyingTime = ps.has("underlyingtime")

	switch {
	case t.Interface && t.Versioned:
		return false, false, false, fmt.Errorf("interface and versioned are mutually exclusive")
	case t.Register && !t.Interface:
		return false, false, false, fmt.Errorf("register requires interface")
	case t.Marshaller && !t.Interface:
		return false, false, false, fmt.Errorf("marshaller requires interface")
	}

	if v, ok := ps.get("serializer"); ok {
		if !token.IsIdentifier(v) {
			return false, false, false, fmt.Errorf("serializer: %q is not an identifier", v)
		}
		t.Serializer = v
	}
	if v, ok := ps.get("typeid"); ok {
		id, idErr := binco.TypeFromHex(v)
		if idErr != nil {
			return false, false, false, fmt.Errorf("typeid: %w", idErr)
		}
		t.TypeID = id
	}
	if v, ok := ps.get("underlyingtime"); ok {
		unit, unitErr := parseTimeUnit(v)
		if unitErr != nil {
			return false, false, false, fmt.Errorf("underlyingtime: %w", unitErr)
		}
		t.UnderlyingTime = true
		t.UnderlyingTimeUnit = &unit
	}
	if err = parseTypeConfig(ps, &t.TypeOpts); err != nil {
		return false, false, false, err
	}

	for _, v := range ps.getAll("instances") {
		inst, instErr := parseInstance(v)
		if instErr != nil {
			return false, false, false, fmt.Errorf("instances: %w", instErr)
		}
		t.Instances = append(t.Instances, inst)
	}
	if t.Typed && (t.Kind == KindInterface || t.Versioned) {
		return false, false, false, fmt.Errorf("typed does not apply to %s declarations", t.Kind)
	}

	for _, v := range ps.getAll("impls") {
		for _, item := range splitList(v) {
			ref, refErr := parseTypeRef(item)
			if refErr != nil {
				return false, false, false, fmt.Errorf("impls: %w", refErr)
			}
			t.Impls = append(t.Impls, ref)
		}
	}
	for _, v := range ps.getAll("definedimpls") {
		for _, item := range splitList(v) {
			ref, refErr := parseTypeRef(item)
			if refErr != nil {
				return false, false, false, fmt.Errorf("definedimpls: %w", refErr)
			}
			t.DefinedImpls = append(t.DefinedImpls, ref)
		}
	}
	if len(t.Impls) > 0 && !t.Interface {
		return false, false, false, fmt.Errorf("impls requires interface")
	}
	if len(t.DefinedImpls) > 0 && (!t.Interface || !t.Register) {
		return false, false, false, fmt.Errorf("definedimpls requires interface and register")
	}

	if v, ok := ps.get("versions"); ok {
		if !t.Versioned {
			return false, false, false, fmt.Errorf("versions requires versioned")
		}
		for _, item := range splitList(v) {
			version := Version{}
			if i := strings.LastIndexByte(item, ':'); i >= 0 {
				migration := item[i+1:]
				if !token.IsIdentifier(migration) {
					return false, false, false, fmt.Errorf("versions: %q is not a migration identifier", migration)
				}
				version.Migration = migration
				if ref, refErr := parseTypeRef(item[:i]); refErr != nil {
					return false, false, false, fmt.Errorf("versions: %w", refErr)
				} else {
					version.Type = ref
				}
			} else {
				ref, refErr := parseTypeRef(item)
				if refErr != nil {
					return false, false, false, fmt.Errorf("versions: %w", refErr)
				}
				version.Type = ref
			}
			t.Versions = append(t.Versions, version)
		}
		current := 0
		for _, v := range t.Versions {
			if v.Migration == "" {
				current++
			}
		}
		if current != 1 {
			return false, false, false, fmt.Errorf("versions: exactly one current version is required, got %d", current)
		}
	}
	if len(t.TypeID) > 0 {
		switch {
		case t.Interface:
			return false, false, false, fmt.Errorf("typeid does not apply to an interface declaration")
		case t.Versioned:
			return false, false, false, fmt.Errorf("typeid does not apply to a versioned declaration")
		case len(t.Instances) > 0:
			return false, false, false, fmt.Errorf("typeid cannot be combined with instances")
		}
	}
	return stream, unsafe, notUnsafe, nil
}

// applyFieldParams fills one field's options.
func applyFieldParams(f *Field, ps params) error {
	f.Ignore = ps.has("ignore")
	if f.Ignore && len(ps) > 1 {
		return fmt.Errorf("ignore cannot be combined with other field options")
	}
	return parseTypeConfig(ps, &f.TypeOpts)
}
