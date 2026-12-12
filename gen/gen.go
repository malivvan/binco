// Package gen writes serializer code for user types.
//
// The generator inspects types through reflect and emits the code a person would
// write by hand: one method each for Marshal, Unmarshal, Size and Skip, with the
// codecs of this module inlined. The output depends on the gen.GeneratorConfig
// given to NewGenerator: the codecs that work on every host by default, the
// zero-copy ones with ModeUnsafe or ModeHybrid, the wire signatures with Wire,
// and a String() string method with String.
//
// Add types with AddDefinedType and AddStruct, then call Generate and write the
// returned bytes to a file.
//
// The generator reports problems instead of panicking: a malformed validator
// expression, an unexported field of a foreign struct and two types that would
// receive the same name all fail the Add* call or Generate with an error that
// wraps ErrCodeGenFailed or ErrNameCollision. Every generated struct also
// carries a <Type>Hash constant, a hash of its field names and types that
// makes a positional schema change visible.
//
// The generated import block is derived from the packages of the types the
// generator resolved, then pruned of unused entries and gofmt-formatted. A
// package that only appears inside a validator expression has no
// type to derive it from, so that one still has to be listed in
// gen.GeneratorConfig.Imports.
//
// NewGenerator takes a GeneratorConfig, AddDefinedType takes a TypeConfig and
// AddStruct takes a StructConfig. Each call takes the config of its own kind,
// so the compiler rejects one passed to the wrong call.
//
// The stages the generator runs are in this package too: the type predicates
// (IsStruct, IsDefined, ...), the name scanner, the name converter, the builder
// that turns reflect types into the specifications the templates render, and the
// templates themselves.
//
// A Generator is not safe for concurrent use.
package gen

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"reflect"
	"text/template"
)

// Generator collects the types to generate code for and renders the result.
//
// A Generator is not safe for concurrent use: it records the types it renders
// and the packages it has seen. Create one per generation run.
type Generator struct {
	rootTmpl     *template.Template
	builder      Builder
	converter    TypeNameConverter
	foreignTypes map[FullName]struct{}
	registered   map[FullName]struct{}
	autoDefined  map[FullName]struct{}
	serializers  SerializerFns
	anonTypes    map[AnonSerializerName]AnonType
	queue        []queuedTemplate
	opts         GeneratorConfig
}

func (g *Generator) isForeign(t reflect.Type) bool {
	return t.PkgPath() != string(g.opts.PkgPath)
}

func (g *Generator) markForeign(t reflect.Type, fullName FullName) {
	if g.isForeign(t) {
		g.foreignTypes[fullName] = struct{}{}
	}
}

// markRegistered records that the generator emits a serializer for fullName.
func (g *Generator) markRegistered(fullName FullName) {
	if g.registered != nil {
		g.registered[fullName] = struct{}{}
	}
}

// renderAll writes the whole file into one buffer.
func (g *Generator) renderAll(buf *bytes.Buffer) (err error) {
	if err = g.rootTmpl.ExecuteTemplate(buf, packageTmpl, g.opts); err != nil {
		return fmt.Errorf("package: %w", err)
	}
	// The import block starts as the caller's imports plus everything the
	// templates can name; processImports drops what the output does not use.
	importOpts := g.opts
	importOpts.Imports = g.templateImports()
	if err = g.rootTmpl.ExecuteTemplate(buf, importsTmpl, importOpts); err != nil {
		return fmt.Errorf("imports: %w", err)
	}
	for _, wire := range g.opts.formats() {
		if err = g.rootTmpl.ExecuteTemplate(buf, anonSerializersTmpl, struct {
			Map map[AnonSerializerName]AnonType
			Ops GeneratorConfig
		}{
			Map: g.anonTypes,
			Ops: g.opts.withFormat(wire),
		}); err != nil {
			return fmt.Errorf("anonymous serializers: %w", err)
		}
	}
	for _, item := range g.queue {
		if err = g.rootTmpl.ExecuteTemplate(buf, item.fileName, item.typeData); err != nil {
			return fmt.Errorf("serializers: %w", err)
		}
	}
	return nil
}

// formatSpec returns spec with the codec format of one pass.
func formatSpec(spec any, opts GeneratorConfig) any {
	switch t := spec.(type) {
	case StructType:
		t.Gops = opts
		return t
	case DefinedType:
		t.Gops = opts
		return t
	default:
		return spec
	}
}

// appendFormats queues one serializer template per requested codec format.
func (g *Generator) appendFormats(fileName string, spec any) {
	for _, wire := range g.opts.formats() {
		g.queue = append(g.queue, queuedTemplate{
			fileName: fileName,
			typeData: formatSpec(spec, g.opts.withFormat(wire)),
		})
	}
}

func (g *Generator) addStructUnderlyingTime(t reflect.Type, sops StructConfig) (
	err error,
) {
	definedType, err := g.builder.BuildTimeType(t, sops)
	if err != nil {
		return
	}
	if g.opts.String {
		if err = g.builder.checkStringTarget(t, definedType.FullName); err != nil {
			return
		}
	}
	g.markForeign(t, definedType.FullName)
	g.markRegistered(definedType.FullName)
	g.appendFormats(definedSerializerTmpl, definedType)
	if g.opts.String {
		g.queue = append(g.queue, queuedTemplate{
			fileName: definedStringTmpl,
			typeData: formatSpec(definedType, g.opts.withFormat(false)),
		})
	}
	return
}

// Generate renders the collected types and returns the formatted source.
//
// Errors from the templates, from imports.Process and from the syntax check are
// wrapped with %w around ErrCodeGenFailed, so the cause survives; the previous
// implementation replaced it with the generic sentinel.
func (g *Generator) Generate() (scratch []byte, err error) {
	var buf bytes.Buffer
	if err = g.renderAll(&buf); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrCodeGenFailed, err)
	}
	tmp := buf.Bytes()
	scratch, err = processImports(tmp)
	if err != nil {
		return tmp, fmt.Errorf("%w: %v", ErrCodeGenFailed, err)
	}
	return scratch, nil
}

// templateImports returns the import lines for the imports template: the ones
// the caller configured plus the packages of every type the generator resolved.
//
// A package whose name differs from the last element of its path, as with the
// /vN suffix of a major version, is imported under its package name explicitly.
func (g *Generator) templateImports() []Import {
	imports := append([]Import(nil), g.opts.Imports...)
	return append(imports, g.converter.Imports()...)
}

// AddStruct generates the serializer for the struct t.
//
// Field options are positional: StructConfig.Fields holds one entry per field,
// including the ignored ones. Set StructConfig.UnderlyingTime for a type that
// wraps time.Time.
func (g *Generator) AddStruct(t reflect.Type, sops StructConfig) (err error) {
	if sops.UnderlyingTime != nil {
		return g.addStructUnderlyingTime(t, sops)
	}
	structType, err := g.builder.BuildStructType(t, sops)
	if err != nil {
		return
	}
	if g.opts.String {
		if err = g.builder.checkStringTarget(t, structType.FullName); err != nil {
			return
		}
		for _, f := range structType.Fields {
			if f.FieldName == "String" {
				return fmt.Errorf("%w: %s has a field named String, which cannot share its name with the generated String method", ErrNameCollision, structType.FullName)
			}
		}
	}
	for _, fd := range structType.SerializedFields() {
		var tops TypeConfig
		if len(sops.Fields) > 0 && fd.Index < len(sops.Fields) {
			tops = sops.Fields[fd.Index].typeConfig()
		}
		if err = g.ensureStdlibDefined(fd.FullName, t.Field(fd.Index).Type); err != nil {
			return
		}
		if t.Field(fd.Index).Type.Kind() != reflect.Interface {
			if err = g.serializers.Validate(fd.FullName, tops); err != nil {
				return fmt.Errorf("field %s of %s: %w", fd.FieldName, structType.FullName, err)
			}
		}
		if err = g.builder.CollectAnonTypes(fd.FullName, g.anonTypes, tops); err != nil {
			return
		}
	}
	g.markForeign(t, structType.FullName)
	g.markRegistered(structType.FullName)
	if g.opts.Hash {
		g.queue = append(g.queue, queuedTemplate{
			fileName: hashTmpl,
			typeData: formatSpec(structType, g.opts.withFormat(false)),
		})
	}
	g.appendFormats(structSerializerTmpl, structType)
	if g.opts.String {
		g.queue = append(g.queue, queuedTemplate{
			fileName: structStringTmpl,
			typeData: formatSpec(structType, g.opts.withFormat(false)),
		})
	}
	return
}

// ensureStdlibDefined adds a serializer for a standard-library defined type
// the first time a field refers to it. The generated serializer converts the
// defined value to its underlying type, which a raw field expression cannot do.
func (g *Generator) ensureStdlibDefined(name FullName, ft reflect.Type) error {
	if _, ok := stdlibDefinedTypes[string(name)]; !ok {
		return nil
	}
	if _, ok := g.autoDefined[name]; ok {
		return nil
	}
	g.autoDefined[name] = struct{}{}
	return g.addDefinedType(ft, TypeConfig{}, false)
}

// AddDefinedType generates the serializer for a defined type whose underlying
// type is a number, string, array, slice, map or pointer.
func (g *Generator) AddDefinedType(t reflect.Type, tops TypeConfig) (err error) {
	return g.addDefinedType(t, tops, g.opts.String)
}

// addDefinedType builds one defined type. withString says whether the generated
// String method belongs to this type: the standard-library defined types the
// generator adds automatically for a field are never candidates, because the
// method would have to live in the standard library.
func (g *Generator) addDefinedType(t reflect.Type, tops TypeConfig, withString bool) (err error) {
	definedType, err := g.builder.BuildDefinedType(t, tops)
	if err != nil {
		return
	}
	if withString {
		if err = g.builder.checkStringTarget(t, definedType.FullName); err != nil {
			return
		}
		if IsPtr(t) {
			return fmt.Errorf("cannot generate String for %v: Go forbids methods on a defined pointer type", t)
		}
	}
	g.markForeign(t, definedType.FullName)
	g.markRegistered(definedType.FullName)
	if err = g.serializers.Validate(definedType.UnderlyingTypeName, tops); err != nil {
		return fmt.Errorf("underlying type of %s: %w", definedType.FullName, err)
	}
	if err = g.builder.CollectAnonTypes(definedType.UnderlyingTypeName,
		g.anonTypes, tops); err != nil {
		return
	}
	g.appendFormats(definedSerializerTmpl, definedType)
	if withString {
		g.queue = append(g.queue, queuedTemplate{
			fileName: definedStringTmpl,
			typeData: formatSpec(definedType, g.opts.withFormat(false)),
		})
	}
	return
}

// NewGenerator returns a Generator configured by conf. Only GeneratorConfig.PkgPath
// is required; the package name is derived from it when it is empty, and a nil
// conf selects every default.
func NewGenerator(conf *GeneratorConfig) (g *Generator, err error) {
	cfg, err := configOf(conf).normalize()
	if err != nil {
		return nil, err
	}
	var (
		foreignTypes = map[FullName]struct{}{}
		registered   = map[FullName]struct{}{}
		converter    = NewTypeNameConverter(&cfg)
		builder      = NewBuilder(converter, &cfg)
	)
	rootTmpl := template.New("base")
	serializerFns, err := registerFns(builder, converter, foreignTypes, registered, rootTmpl, cfg)
	if err != nil {
		return nil, err
	}
	if err = registerTemplates(rootTmpl); err != nil {
		return nil, err
	}
	g = &Generator{
		rootTmpl:     rootTmpl,
		builder:      builder,
		converter:    converter,
		foreignTypes: foreignTypes,
		registered:   registered,
		autoDefined:  map[FullName]struct{}{},
		serializers:  serializerFns,
		anonTypes:    map[AnonSerializerName]AnonType{},
		queue:        []queuedTemplate{},
		opts:         cfg,
	}
	return
}

// queuedTemplate is one planned template execution: a template name and its data.
type queuedTemplate struct {
	fileName string
	typeData any
}

// templatesFS holds the template files compiled into the binary.
//
//go:embed assets/*.tmpl
var templatesFS embed.FS

// registerFns installs the template helper functions.
func registerFns(builder Builder, converter TypeNameConverter,
	foreignTypes map[FullName]struct{},
	registered map[FullName]struct{},
	tmpl *template.Template,
	gopts GeneratorConfig,
) (SerializerFns, error) {
	tmplFns := TemplateFns{tmpl: tmpl}
	serializerFns, err := newSerializerFns(converter, builder, foreignTypes, registered, tmplFns, gopts)
	if err != nil {
		return SerializerFns{}, err
	}
	m := map[string]any{}
	m["Tmpl"] = func() TemplateFns {
		return tmplFns
	}
	m["Serializer"] = func() SerializerFns {
		return serializerFns
	}
	tmpl.Funcs(m)
	return serializerFns, nil
}

// registerTemplates parses the embedded templates.
func registerTemplates(tmpl *template.Template) (err error) {
	subFS, _ := fs.Sub(templatesFS, "assets")
	_, err = tmpl.ParseFS(subFS, "*.tmpl")
	return
}
