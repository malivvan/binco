//go:build fuzz

package emitter_test

import (
	"errors"
	"github.com/malivvan/binco/emitter"
	"testing"
)

// maxFuzzName keeps regexp and recursion work proportional to a small input.
const maxFuzzName = 1 << 12

func FuzzParseDefinedType(f *testing.F) {
	addNameSeeds(f)
	f.Fuzz(func(t *testing.T, name string) {
		if len(name) > maxFuzzName {
			t.Skip()
		}
		emitter.ParseDefinedType[emitter.FullName](emitter.FullName(name))
	})
}

func FuzzParseContainerType(f *testing.F) {
	addNameSeeds(f)
	f.Fuzz(func(t *testing.T, name string) {
		if len(name) > maxFuzzName {
			t.Skip()
		}
		emitter.ParseContainerType[emitter.FullName](emitter.FullName(name))
	})
}

func FuzzParsePrimitive(f *testing.F) {
	addNameSeeds(f)
	f.Fuzz(func(t *testing.T, name string) {
		if len(name) > maxFuzzName {
			t.Skip()
		}
		emitter.ParsePrimitiveType[emitter.FullName](emitter.FullName(name))
	})
}

func FuzzScan(f *testing.F) {
	addNameSeeds(f)
	f.Fuzz(func(t *testing.T, name string) {
		if len(name) > maxFuzzName {
			t.Skip()
		}
		for _, cfg := range []emitter.Config{{}, {WithoutParams: true}} {
			op := &limitedOp{limit: 256}
			// A limit error is expected for deeply nested or very long names;
			// the target only asserts that scanning never panics.
			_ = emitter.Scan(cfg, emitter.FullName(name), op, emitter.TypeOptions{})
		}
	})
}

func addNameSeeds(f *testing.F) {
	for _, seed := range []string{
		"",
		"int",
		"string",
		"pkg.Type",
		"*pkg.Type",
		"[3]int",
		"[]pkg.Type",
		"map[string]int",
		"map[string][]int",
		"any",
		"*any",
		"interface{}",
		"map[string]any",
		"map[[2]int]pkg.A",
		"pkg.Type[pkg.Param]",
		"pkg.Type[pkg.A, pkg.B]",
		"*[4][]byte",
		"pkg.Type[",
		"map[",
		"[]]]",
	} {
		f.Add(seed)
	}
}

var errScanLimit = errors.New("scan event limit reached")

// limitedOp stops the recursive scanner before a pathological name can recurse
// without bound. Only ProcessType can return an error, which unwinds Scan.
type limitedOp struct {
	events int
	limit  int
}

func (o *limitedOp) ProcessType(emitter.TypeInfo[emitter.FullName],
	emitter.TypeOptions,
) error {
	o.events++
	if o.events > o.limit {
		return errScanLimit
	}
	return nil
}

func (o *limitedOp) ProcessLeftSquare()  {}
func (o *limitedOp) ProcessComma()       {}
func (o *limitedOp) ProcessRightSquare() {}
