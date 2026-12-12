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

// SkipLastParam is the argument a Skip call passes on.
func (f TemplateFns) SkipLastParam(opts GeneratorConfig) string {
	if opts.Wire {
		return "r"
	}
	return "bs[n:]"
}

// SkipSignatureLastParam is the last parameter of a Skip signature.
func (f TemplateFns) SkipSignatureLastParam(opts GeneratorConfig) string {
	if opts.Wire {
		return "r wire.Reader"
	}
	return "bs []byte"
}

// UnmarshalLastParam is the argument an Unmarshal call passes on.
func (f TemplateFns) UnmarshalLastParam(first bool, opts GeneratorConfig) string {
	if opts.Wire {
		return "r"
	}
	if first {
		return "bs"
	}
	return "bs[n:]"
}

// UnmarshalSignatureLastParam is the last parameter of an Unmarshal signature.
func (f TemplateFns) UnmarshalSignatureLastParam(opts GeneratorConfig) string {
	if opts.Wire {
		return "r wire.Reader"
	}
	return "bs []byte"
}

// MarshalLastParam is the argument a Marshal call passes on.
func (f TemplateFns) MarshalLastParam(first bool, opts GeneratorConfig) string {
	if opts.Wire {
		return "w"
	}
	if first {
		return "bs"
	}
	return "bs[n:]"
}

// MarshalSignatureLastParam is the last parameter of a Marshal signature.
func (f TemplateFns) MarshalSignatureLastParam(opts GeneratorConfig) string {
	if opts.Wire {
		return "w wire.Writer"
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
func (f TemplateFns) TimeSerializer(topts TypeConfig) string {
	if topts.TimeUnit == TimeUnitUndefined {
		return defaultTimeSerializer
	}
	return topts.TimeUnit.Serializer()
}

// Minus subtracts b from a, for templates that must compare indices.
func (f TemplateFns) Minus(a int, b int) int {
	return a - b
}

// PtrType reports whether a type name is a pointer.
func (f TemplateFns) PtrType(name FullName) (ok bool) {
	return ptrRe.MatchString(string(name))
}

// FieldTemplateData is the data passed to the field templates.
type FieldTemplateData struct {
	Val         string
	FieldsCount int
	Field       FieldType
	Index       int
	Tops        TypeConfig
	Gops        GeneratorConfig
}

// The patterns used to recognize pointer and array type names inside the templates.
const (
	ptrPattern = `(^\*)(.+$)`
)

// ptrRe matches a pointer type name.
var ptrRe = regexp.MustCompile(ptrPattern)

// The names of the embedded templates.
//
// A template is named after the Go declaration it renders: <subject>_serializer
// for a whole serializer, <subject>_<method> for one method of one, and
// <file-part> for the pieces of the generated file itself.
const (
	packageTmpl           = "package.tmpl"
	importsTmpl           = "imports.tmpl"
	anonSerializersTmpl   = "anon_serializers.tmpl"
	definedSerializerTmpl = "defined_serializer.tmpl"
	structSerializerTmpl  = "struct_serializer.tmpl"
	definedStringTmpl     = "defined_string.tmpl"
	structStringTmpl      = "struct_string.tmpl"
	hashTmpl              = "hash.tmpl"
)
