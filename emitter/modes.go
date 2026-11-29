package emitter

import (
	genopts "github.com/malivvan/binco/emitter/config/gen"
	tpopts "github.com/malivvan/binco/emitter/config/type"
)

// The package names the generated code refers to.
const (
	VarnumPkg          = "varnum"
	ScalarPkg          = "scalar"
	ValuePkg           = "values"
	DirectPkg          = "direct"
	DefTimeSerializer  = "TimeUnixUTC"
	TimeSerializerRule = "time_serializer"
)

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
func portableRules(tops tpopts.Options) map[string]string {
	var (
		m              = make(map[string]string)
		numPkg         = VarnumPkg
		timeSerializer = DefTimeSerializer
	)
	if tops.NumEncoding != tpopts.NumEncodingUndefined {
		numPkg = tops.NumEncoding.Package()
	}
	if tops.TimeUnit != tpopts.TimeUnitUndefined {
		timeSerializer = tops.TimeUnit.Serializer()
	}
	m["int"] = numPkg
	m["int64"] = numPkg
	m["int32"] = numPkg
	m["int16"] = numPkg
	m["uint"] = numPkg
	m["uint64"] = numPkg
	m["uint32"] = numPkg
	m["uint16"] = numPkg

	m["int8"] = ScalarPkg
	m["uint8"] = ScalarPkg
	m["float64"] = ScalarPkg
	m["float32"] = ScalarPkg
	m["complex64"] = ScalarPkg
	m["complex128"] = ScalarPkg
	m["byte"] = ScalarPkg
	m["time.Time"] = ScalarPkg

	m["bool"] = ValuePkg
	m["string"] = ValuePkg
	m["[]byte"] = ValuePkg
	m["[]uint8"] = ValuePkg

	m[TimeSerializerRule] = timeSerializer
	return m
}

// nativeRules maps a Go type to the package that encodes it in unsafe mode.
func nativeRules(tops tpopts.Options, opts genopts.Options) map[string]string {
	var (
		m              = make(map[string]string)
		numPkg         = DirectPkg
		byteSlicePkg   = DirectPkg
		timeSerializer = DefTimeSerializer
	)
	if tops.NumEncoding != tpopts.NumEncodingUndefined {
		numPkg = tops.NumEncoding.Package()
	}
	if tops.TimeUnit != tpopts.TimeUnitUndefined {
		timeSerializer = tops.TimeUnit.Serializer()
	}
	if opts.Stream {
		byteSlicePkg = ValuePkg
	}
	m["int"] = numPkg
	m["int64"] = numPkg
	m["int32"] = numPkg
	m["int16"] = numPkg
	m["uint"] = numPkg
	m["uint64"] = numPkg
	m["uint32"] = numPkg
	m["uint16"] = numPkg

	m["int8"] = DirectPkg
	m["uint8"] = DirectPkg
	m["float64"] = DirectPkg
	m["float32"] = DirectPkg
	m["complex64"] = DirectPkg
	m["complex128"] = DirectPkg
	m["time.Time"] = DirectPkg
	m["byte"] = DirectPkg
	m["bool"] = DirectPkg
	m["string"] = DirectPkg

	m["[]byte"] = byteSlicePkg
	m["[]uint8"] = byteSlicePkg

	m[TimeSerializerRule] = timeSerializer
	return m
}

// hybridRules is nativeRules, except that strings keep the portable codec.
func hybridRules(tops tpopts.Options, opts genopts.Options) map[string]string {
	m := nativeRules(tops, opts)
	m["string"] = ValuePkg
	return m
}
