package gen

import (
	"bytes"
	"regexp"
	"text/template"
)

// TemplateFns holds the helpers that build the signatures and the option lists of the generated code.
type TemplateFns struct {
	tmpl *template.Template
}

// ModImportName is the package name of the API a template targets: binco or stream.
func (f TemplateFns) ModImportName(opts GeneratorOptions) string {
	if opts.Stream {
		return "stream"
	}
	return "binco"
}

// SkipLastParam is the argument a Skip call passes on.
func (f TemplateFns) SkipLastParam(opts GeneratorOptions) string {
	if opts.Stream {
		return "r"
	}
	return "bs[n:]"
}

// SkipSignatureLastParam is the last parameter of a Skip signature.
func (f TemplateFns) SkipSignatureLastParam(opts GeneratorOptions) string {
	if opts.Stream {
		return "r stream.Reader"
	}
	return "bs []byte"
}

// UnmarshalLastParam is the argument an Unmarshal call passes on.
func (f TemplateFns) UnmarshalLastParam(first bool, opts GeneratorOptions) string {
	if opts.Stream {
		return "r"
	}
	if first {
		return "bs"
	}
	return "bs[n:]"
}

// UnmarshalSignatureLastParam is the last parameter of an Unmarshal signature.
func (f TemplateFns) UnmarshalSignatureLastParam(opts GeneratorOptions) string {
	if opts.Stream {
		return "r stream.Reader"
	}
	return "bs []byte"
}

// MarshalLastParam is the argument a Marshal call passes on.
func (f TemplateFns) MarshalLastParam(first bool, opts GeneratorOptions) string {
	if opts.Stream {
		return "w"
	}
	if first {
		return "bs"
	}
	return "bs[n:]"
}

// MarshalSignatureLastParam is the last parameter of a Marshal signature.
func (f TemplateFns) MarshalSignatureLastParam(opts GeneratorOptions) string {
	if opts.Stream {
		return "w stream.Writer"
	}
	return "bs []byte"
}

// Include renders another template into the current one.
func (f TemplateFns) Include(name string, pipeline any) (str string, err error) {
	var buf bytes.Buffer
	if err = f.tmpl.ExecuteTemplate(&buf, name, pipeline); err != nil {
		return
	}
	str = buf.String()
	return
}

// TimeSerializer is the name of the time codec a template should use.
//
// An undefined unit means the default codec, the same rule the mode tables
// apply; calling the unit's own Serializer with the zero value would panic.
func (f TemplateFns) TimeSerializer(topts TypeOptions) string {
	if topts.TimeUnit == TimeUnitUndefined {
		return defaultTimeSerializer
	}
	return topts.TimeUnit.Serializer()
}

// ByteSliceStream reports whether byte slices need the stream codec.
func (f TemplateFns) ByteSliceStream(name FullName,
	gopts GeneratorOptions) bool {
	return gopts.Stream && (name == "[]byte" || name == "[]uint8")
}

// Minus subtracts b from a, for templates that must compare indices.
func (f TemplateFns) Minus(a int, b int) int {
	return a - b
}

// WithComma prefixes a non-empty option list with a comma and a space.
func (f TemplateFns) WithComma(str string) string {
	if str == "" {
		return str
	}
	return ", " + str
}

// ArrayType reports whether a type name is an array.
func (f TemplateFns) ArrayType(name FullName) (ok bool) {
	return arrayRe.MatchString(string(name))
}

// PtrType reports whether a type name is a pointer.
func (f TemplateFns) PtrType(name FullName) (ok bool) {
	return ptrRe.MatchString(string(name))
}

// NilInterfaceMarshal is the statement that writes the reserved zero type
// identifier, which stands for a nil interface value.
//
// The write goes through OptionalTypeSerializer so that the writer and the
// reader of the marker cannot drift, and so that a short buffer panics with
// binco.ErrBufferTooSmall instead of a runtime index error.
func (f TemplateFns) NilInterfaceMarshal(opts GeneratorOptions) string {
	return "return values.OptionalTypeID.Marshal(0, " +
		f.MarshalLastParam(true, opts) + ")"
}

// NilInterfaceSize is the encoded size of a nil interface value.
func (f TemplateFns) NilInterfaceSize() string {
	return "1"
}

// FieldTemplateData is the data passed to the field templates.
type FieldTemplateData struct {
	Val         string
	FieldsCount int
	Field       FieldType
	Index       int
	Tops        TypeOptions
	Gops        GeneratorOptions
}

// The patterns used to recognize pointer and array type names inside the templates.
const (
	ptrPattern = `(^\*)(.+$)`
	// tmplArrayPattern is anchored on purpose: an unanchored character class
	// matches "int32" and "Foo1Bar" as if they were arrays, which misclassifies
	// field types.
	tmplArrayPattern = `^\*?\[\d+\]`
)

// ptrRe matches a pointer type name.
var (
	ptrRe   = regexp.MustCompile(ptrPattern)
	arrayRe = regexp.MustCompile(tmplArrayPattern)
)

// The names of the embedded templates.
//
// A template is named after the Go declaration it renders: <subject>_serializer
// for a whole serializer, <subject>_<method> for one method of one, and
// <file-part> for the pieces of the generated file itself.
const (
	packageTmpl             = "package.tmpl"
	importsTmpl             = "imports.tmpl"
	typeIDsTmpl             = "type_ids.tmpl"
	anonSerializersTmpl     = "anon_serializers.tmpl"
	definedSerializerTmpl   = "defined_serializer.tmpl"
	structSerializerTmpl    = "struct_serializer.tmpl"
	typedSerializerTmpl     = "typed_serializer.tmpl"
	interfaceSerializerTmpl = "interface_serializer.tmpl"
	versionedSerializerTmpl = "versioned_serializer.tmpl"
)
