package emitter

import (
	genopts "github.com/malivvan/binco/emitter/config/gen"
	tpopts "github.com/malivvan/binco/emitter/config/type"
)

// The package names the generated code refers to.
const (
	VarintPkg          = "varint"
	ScalarPkg          = "scalar"
	ValuePkg           = "values"
	DefTimeSerializer  = "TimeUnixUTC"
	TimeSerializerRule = "time_serializer"
)

// codecRef names the codec of one Go type in one generator mode: the package
// the generated code refers to, and the codec's name when the mode picks one
// that the Go type does not spell. Only the zero-copy string and byte-slice
// codecs need a name, because their type is encoded by the plain one too.
type codecRef struct {
	pkg  string
	name string
}

// stdlibDefinedTypes maps a defined standard-library type to the underlying
// type whose codec is wire-compatible with it. The mapping is deliberately
// small: a user-defined type keeps the generated <Type>Binco convention, and a
// standard-library type that is not listed is rejected by SerializerFns.Validate
// instead of producing a dangling reference.
var stdlibDefinedTypes = map[string]string{
	"time.Duration": "int64",
	"time.Month":    "int",
	"time.Weekday":  "int",
	"os.FileMode":   "uint32",
	"fs.FileMode":   "uint32",
}

// portableRules maps a Go type to the package that encodes it in safe mode.
func portableRules(tops tpopts.Options) map[string]codecRef {
	var (
		m              = make(map[string]codecRef)
		numPkg         = VarintPkg
		timeSerializer = DefTimeSerializer
	)
	if tops.NumEncoding != tpopts.NumEncodingUndefined {
		numPkg = tops.NumEncoding.Package()
	}
	if tops.TimeUnit != tpopts.TimeUnitUndefined {
		timeSerializer = tops.TimeUnit.Serializer()
	}
	m["int"] = codecRef{pkg: numPkg}
	m["int64"] = codecRef{pkg: numPkg}
	m["int32"] = codecRef{pkg: numPkg}
	m["int16"] = codecRef{pkg: numPkg}
	m["uint"] = codecRef{pkg: numPkg}
	m["uint64"] = codecRef{pkg: numPkg}
	m["uint32"] = codecRef{pkg: numPkg}
	m["uint16"] = codecRef{pkg: numPkg}

	m["int8"] = codecRef{pkg: ScalarPkg}
	m["uint8"] = codecRef{pkg: ScalarPkg}
	m["float64"] = codecRef{pkg: ScalarPkg}
	m["float32"] = codecRef{pkg: ScalarPkg}
	m["complex64"] = codecRef{pkg: ScalarPkg}
	m["complex128"] = codecRef{pkg: ScalarPkg}
	m["byte"] = codecRef{pkg: ScalarPkg}
	m["time.Time"] = codecRef{pkg: ScalarPkg, name: timeSerializer}

	m["bool"] = codecRef{pkg: ValuePkg}
	m["string"] = codecRef{pkg: ValuePkg}
	m["[]byte"] = codecRef{pkg: ValuePkg}
	m["[]uint8"] = codecRef{pkg: ValuePkg}

	m[TimeSerializerRule] = codecRef{pkg: ScalarPkg, name: timeSerializer}
	return m
}

// nativeRules maps a Go type to the codec that encodes it in unsafe mode.
//
// The buffer tree has a zero-copy codec for strings and byte slices, so the
// unsafe mode names StringView and ByteSliceView. A wire cannot hand out bytes
// it has not read yet, so the wire rules keep the copying codec of wire/values.
func nativeRules(tops tpopts.Options, opts genopts.Options) map[string]codecRef {
	var (
		m              = make(map[string]codecRef)
		numPkg         = ScalarPkg
		timeSerializer = DefTimeSerializer
		stringRef      = codecRef{pkg: ValuePkg, name: "StringView"}
		byteSliceRef   = codecRef{pkg: ValuePkg, name: "ByteSliceView"}
	)
	if tops.NumEncoding != tpopts.NumEncodingUndefined {
		numPkg = tops.NumEncoding.Package()
	}
	if tops.TimeUnit != tpopts.TimeUnitUndefined {
		timeSerializer = tops.TimeUnit.Serializer()
	}
	if opts.Wire {
		stringRef = codecRef{pkg: ValuePkg}
		byteSliceRef = codecRef{pkg: ValuePkg}
	}
	m["int"] = codecRef{pkg: numPkg}
	m["int64"] = codecRef{pkg: numPkg}
	m["int32"] = codecRef{pkg: numPkg}
	m["int16"] = codecRef{pkg: numPkg}
	m["uint"] = codecRef{pkg: numPkg}
	m["uint64"] = codecRef{pkg: numPkg}
	m["uint32"] = codecRef{pkg: numPkg}
	m["uint16"] = codecRef{pkg: numPkg}

	m["int8"] = codecRef{pkg: ScalarPkg}
	m["uint8"] = codecRef{pkg: ScalarPkg}
	m["float64"] = codecRef{pkg: ScalarPkg}
	m["float32"] = codecRef{pkg: ScalarPkg}
	m["complex64"] = codecRef{pkg: ScalarPkg}
	m["complex128"] = codecRef{pkg: ScalarPkg}
	m["time.Time"] = codecRef{pkg: ScalarPkg, name: timeSerializer}
	m["byte"] = codecRef{pkg: ScalarPkg}
	m["bool"] = codecRef{pkg: ValuePkg}
	m["string"] = stringRef

	m["[]byte"] = byteSliceRef
	m["[]uint8"] = byteSliceRef

	m[TimeSerializerRule] = codecRef{pkg: ScalarPkg, name: timeSerializer}
	return m
}

// hybridRules is nativeRules, except that strings keep the portable codec.
func hybridRules(tops tpopts.Options, opts genopts.Options) map[string]codecRef {
	m := nativeRules(tops, opts)
	m["string"] = codecRef{pkg: ValuePkg}
	return m
}
