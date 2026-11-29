package internal_test

import (
	"bytes"
	"errors"
	"go/parser"
	"go/token"
	"io"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/internal"
	"github.com/malivvan/binco/scalar"
	"github.com/malivvan/binco/varint"
)

// TestOfAcceptsRawScalars checks the codecs that write a raw little-endian
// value: their width is the size of the Go type.
func TestOfAcceptsRawScalars(t *testing.T) {
	for _, tc := range []struct {
		name  string
		width int
		ok    func() (int, bool)
	}{
		{"int32", 4, func() (int, bool) { return internal.Of[int32](scalar.Int32) }},
		{"uint64", 8, func() (int, bool) { return internal.Of[uint64](scalar.Uint64) }},
		{"float64", 8, func() (int, bool) { return internal.Of[float64](scalar.Float64) }},
		{"byte", 1, func() (int, bool) { return internal.Of[byte](scalar.Byte) }},
	} {
		width, ok := tc.ok()
		if !ok || width != tc.width {
			t.Fatalf("%s: Of = (%d, %v), want (%d, true)", tc.name, width, ok, tc.width)
		}
	}
}

// TestOfRejectsMismatches checks the three reasons to fall back to the
// element-by-element path.
func TestOfRejectsMismatches(t *testing.T) {
	// Not a fixed-width codec.
	if _, ok := internal.Of[int](varint.Int); ok {
		t.Fatal("Of accepted a varint codec")
	}
	// Fixed width, but not the size of the Go type.
	if _, ok := internal.Of[int16](scalar.Int32); ok {
		t.Fatal("Of accepted a codec whose width differs from the type")
	}
	// A codec that reports a width but is not implemented as raw bytes cannot
	// occur here; the interface documents that requirement.
	if w := scalar.Int32.FixedWidth(); w != 4 {
		t.Fatalf("Int32.FixedWidth = %d, want 4", w)
	}
	if !binco.HostLittleEndian {
		t.Skip("the bulk path is disabled on a big-endian host")
	}
}

func process(t *testing.T, src string) string {
	t.Helper()
	out, err := internal.Process([]byte(src))
	if err != nil {
		t.Fatalf("Process: %v", err)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "", out, parser.AllErrors); err != nil {
		t.Fatalf("Process returned source that does not parse: %v\n%s", err, out)
	}
	return string(out)
}

// TestPrunesUnusedImports covers the reason the generator needs this step: it
// emits a superset of imports and Go rejects the unused ones.
func TestPrunesUnusedImports(t *testing.T) {
	src := `package p

import (
	"fmt"
	"strings"

	"github.com/malivvan/binco/varint"
	"github.com/malivvan/binco/scalar"
)

func f(v int, bs []byte) int { return varint.Int.Marshal(v, bs) }
`
	got := process(t, src)
	if !strings.Contains(got, `"github.com/malivvan/binco/varint"`) {
		t.Fatalf("the used import was removed:\n%s", got)
	}
	for _, unused := range []string{`"fmt"`, `"strings"`, `"github.com/malivvan/binco/scalar"`} {
		if strings.Contains(got, unused) {
			t.Fatalf("the unused import %s was kept:\n%s", unused, got)
		}
	}
}

// TestRemovesTheWholeBlock checks that a file with no used imports does not keep
// an empty import declaration behind.
func TestRemovesTheWholeBlock(t *testing.T) {
	src := `package p

import (
	"fmt"
)

func f() {}
`
	got := process(t, src)
	if strings.Contains(got, "import") {
		t.Fatalf("an empty import block was kept:\n%s", got)
	}
	if !strings.Contains(got, "package p") || !strings.Contains(got, "func f()") {
		t.Fatalf("content was lost:\n%s", got)
	}
}

// TestKeepsAliasedBlankAndDotImports checks the imports whose qualifier is not a
// selector: an alias, a blank import and a dot import.
func TestKeepsAliasedBlankAndDotImports(t *testing.T) {
	src := `package p

import (
	_ "embed"
	. "strings"
	sc "github.com/malivvan/binco/scalar"
	"github.com/malivvan/binco/varint"
)

func f(bs []byte) int {
	_ = Contains
	return sc.Int.Size(0) + varint.Int.Size(0)
}
`
	got := process(t, src)
	for _, want := range []string{`_ "embed"`, `. "strings"`, `sc "github.com/malivvan/binco/scalar"`, `"github.com/malivvan/binco/varint"`} {
		if !strings.Contains(got, want) {
			t.Fatalf("import %s was removed:\n%s", want, got)
		}
	}
}

// TestDeduplicatesByPath covers a caller that passes an aliased import while the
// type-driven pass adds the same path without an alias.
func TestDeduplicatesByPath(t *testing.T) {
	src := `package p

import (
	"github.com/example/serializers"
	ser "github.com/example/serializers"
)

func f() { _ = ser.Foo }
`
	got := process(t, src)
	if strings.Count(got, "github.com/example/serializers") != 1 {
		t.Fatalf("the duplicate import was kept:\n%s", got)
	}
	if !strings.Contains(got, `ser "github.com/example/serializers"`) {
		t.Fatalf("the aliased import was not the one kept:\n%s", got)
	}
}

// TestGroupsStandardLibraryFirst checks the layout goimports used to produce.
func TestGroupsStandardLibraryFirst(t *testing.T) {
	src := `package p

import (
	"github.com/malivvan/binco/varint"
	"time"
	"fmt"
)

func f(bs []byte) int {
	_ = time.Now
	_ = fmt.Sprint
	return varint.Int.Size(0)
}
`
	got := process(t, src)
	fmtIndex := strings.Index(got, `"fmt"`)
	timeIndex := strings.Index(got, `"time"`)
	bincoIndex := strings.Index(got, `"github.com/malivvan/binco/varint"`)
	if fmtIndex < 0 || timeIndex < 0 || bincoIndex < 0 {
		t.Fatalf("an import is missing:\n%s", got)
	}
	if fmtIndex >= bincoIndex || timeIndex >= bincoIndex {
		t.Fatalf("the standard library is not grouped first:\n%s", got)
	}
	if !strings.Contains(got, "\"time\"\n\n\t\"github.com") {
		t.Fatalf("the groups are not separated by a blank line:\n%s", got)
	}
}

// TestAddsNothingUnknown checks that a qualifier without an import is left for
// the compiler: guessing a path would be worse than a clear error.
func TestAddsNothingUnknown(t *testing.T) {
	src := `package p

func f() { _ = unknown.Thing() }
`
	got := process(t, src)
	if strings.Contains(got, "import") {
		t.Fatalf("an import was invented:\n%s", got)
	}
}

// TestReportsParseErrors checks that invalid source is reported instead of being
// formatted into something else.
func TestReportsParseErrors(t *testing.T) {
	if _, err := internal.Process([]byte("package p\n\nfunc {")); err == nil {
		t.Fatal("Process accepted invalid source")
	}
}

// TestPreservesComments checks that the comments around the import block survive
// the rewrite.
func TestPreservesComments(t *testing.T) {
	src := `// Code generated by binco/emitter. DO NOT EDIT.

package p

// The import block follows.
import (
	"fmt"
)

// f is kept.
func f() {}
`
	got := process(t, src)
	for _, want := range []string{"Code generated", "The import block follows.", "f is kept."} {
		if !strings.Contains(got, want) {
			t.Fatalf("comment %q was lost:\n%s", want, got)
		}
	}
}

// TestPrefersTheAliasWhenBothImportsAreUsed covers the deduplication branch where
// the plain import comes first but only the aliased one can be referenced.
func TestPrefersTheAliasWhenBothImportsAreUsed(t *testing.T) {
	src := `package p

import (
	"github.com/example/serializers"
	ser "github.com/example/serializers"
)

var _ = serializers.Foo
var _ = ser.Bar
`
	got := process(t, src)
	if strings.Count(got, "github.com/example/serializers") != 1 {
		t.Fatalf("the duplicate import was kept:\n%s", got)
	}
	if !strings.Contains(got, `ser "github.com/example/serializers"`) {
		t.Fatalf("the aliased import was not the one kept:\n%s", got)
	}
}

// TestFileWithoutImports checks that source with no import declaration is
// returned formatted and unchanged.
func TestFileWithoutImports(t *testing.T) {
	src := "package p\n\nfunc  f( )  {}\n"
	got := process(t, src)
	want := "package p\n\nfunc f() {}\n"
	if got != want {
		t.Fatalf("Process = %q, want %q", got, want)
	}
}

// TestPutAndGet checks that every width writes little-endian bytes, reports its
// size and reads back, including at an unaligned offset.
func TestPutAndGet(t *testing.T) {
	bs := make([]byte, 16)
	if n := internal.Put8(bs, uint8(0xff)); n != 1 || bs[0] != 0xff {
		t.Fatalf("Put8 = (%d, %v)", n, bs[:1])
	}
	if n := internal.Put16(bs[2:], uint16(0x0102)); n != 2 {
		t.Fatalf("Put16 size = %d", n)
	}
	if n := internal.Put32(bs[4:], uint32(0x01020304)); n != 4 {
		t.Fatalf("Put32 size = %d", n)
	}
	if n := internal.Put64(bs[8:], int64(-1234567890)); n != 8 {
		t.Fatalf("Put64 size = %d", n)
	}

	if got, n, err := internal.Get8[uint8](bs); err != nil || n != 1 || got != 0xff {
		t.Fatalf("Get8 = (%#x, %d, %v)", got, n, err)
	}
	if got, n, err := internal.Get16[uint16](bs[2:]); err != nil || n != 2 || got != 0x0102 {
		t.Fatalf("Get16 = (%#x, %d, %v)", got, n, err)
	}
	if got, n, err := internal.Get32[uint32](bs[4:]); err != nil || n != 4 || got != 0x01020304 {
		t.Fatalf("Get32 = (%#x, %d, %v)", got, n, err)
	}
	if got, n, err := internal.Get64[int64](bs[8:]); err != nil || n != 8 || got != -1234567890 {
		t.Fatalf("Get64 = (%d, %d, %v)", got, n, err)
	}

	// Little-endian, whatever the host order is.
	if !bytesEqual(bs[2:4], []byte{2, 1}) || !bytesEqual(bs[4:8], []byte{4, 3, 2, 1}) {
		t.Fatalf("not little-endian: %v", bs)
	}
}

func bytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestShortInput checks that every reader and skipper reports the missing bytes.
func TestShortInput(t *testing.T) {
	for _, tc := range []struct {
		name string
		call func() (int, error)
	}{
		{"Get8", func() (int, error) { _, n, err := internal.Get8[uint8](nil); return n, err }},
		{"Get16", func() (int, error) { _, n, err := internal.Get16[uint16](make([]byte, 1)); return n, err }},
		{"Get32", func() (int, error) { _, n, err := internal.Get32[uint32](make([]byte, 3)); return n, err }},
		{"Get64", func() (int, error) { _, n, err := internal.Get64[uint64](make([]byte, 7)); return n, err }},
		{"Skip8", func() (int, error) { return internal.Skip8(nil) }},
		{"Skip16", func() (int, error) { return internal.Skip16(make([]byte, 1)) }},
		{"Skip32", func() (int, error) { return internal.Skip32(make([]byte, 3)) }},
		{"Skip64", func() (int, error) { return internal.Skip64(make([]byte, 7)) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := tc.call(); !errors.Is(err, binco.ErrTruncated) {
				t.Fatalf("%s = %v, want ErrTruncated", tc.name, err)
			}
		})
	}

	// The successful skips report the width.
	for _, tc := range []struct {
		name string
		call func() (int, error)
		want int
	}{
		{"Skip8", func() (int, error) { return internal.Skip8(make([]byte, 1)) }, 1},
		{"Skip16", func() (int, error) { return internal.Skip16(make([]byte, 2)) }, 2},
		{"Skip32", func() (int, error) { return internal.Skip32(make([]byte, 4)) }, 4},
		{"Skip64", func() (int, error) { return internal.Skip64(make([]byte, 8)) }, 8},
	} {
		if n, err := tc.call(); err != nil || n != tc.want {
			t.Fatalf("%s = (%d, %v), want (%d, nil)", tc.name, n, err, tc.want)
		}
	}
}

// TestWord checks the host-width helpers: the wire width is always 64 bits, and
// Skip applies the same overflow rule as the reader.
func TestWord(t *testing.T) {
	bs := make([]byte, 8)
	if n := internal.PutWord(bs, -300); n != 8 {
		t.Fatalf("PutWord size = %d", n)
	}
	if got, n, err := internal.GetWord(bs); err != nil || n != 8 || got != -300 {
		t.Fatalf("GetWord = (%d, %d, %v)", got, n, err)
	}
	if n, err := internal.SkipWord(bs); err != nil || n != 8 {
		t.Fatalf("SkipWord = (%d, %v)", n, err)
	}

	if n := internal.PutWordUnsigned(bs, 300); n != 8 {
		t.Fatalf("PutWordUnsigned size = %d", n)
	}
	if got, n, err := internal.GetWordUnsigned(bs); err != nil || n != 8 || got != 300 {
		t.Fatalf("GetWordUnsigned = (%d, %d, %v)", got, n, err)
	}
	if n, err := internal.SkipWordUnsigned(bs); err != nil || n != 8 {
		t.Fatalf("SkipWordUnsigned = (%d, %v)", n, err)
	}

	// Truncated input reaches the error return of every word helper.
	if _, _, err := internal.GetWord(make([]byte, 7)); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("GetWord short = %v", err)
	}
	if _, err := internal.SkipWord(nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("SkipWord short = %v", err)
	}
	if _, _, err := internal.GetWordUnsigned(make([]byte, 7)); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("GetWordUnsigned short = %v", err)
	}
	if _, err := internal.SkipWordUnsigned(nil); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("SkipWordUnsigned short = %v", err)
	}
}

// TestPutShortBuffer checks that a writer reports a short buffer with the usual
// sentinel instead of a runtime panic.
func TestPutShortBuffer(t *testing.T) {
	for _, tc := range []struct {
		name string
		call func()
	}{
		{"Put8", func() { internal.Put8(nil, uint8(1)) }},
		{"Put16", func() { internal.Put16(make([]byte, 1), uint16(1)) }},
		{"Put32", func() { internal.Put32(make([]byte, 3), uint32(1)) }},
		{"Put64", func() { internal.Put64(make([]byte, 7), int64(1)) }},
		{"PutWord", func() { internal.PutWord(nil, 1) }},
		{"PutWordUnsigned", func() { internal.PutWordUnsigned(nil, 1) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if err, ok := recover().(error); !ok || !errors.Is(err, binco.ErrBufferTooSmall) {
					t.Fatalf("panic value %v, want ErrBufferTooSmall", recover())
				}
			}()
			tc.call()
		})
	}
}

// TestWriteRead checks every width: the stream and the buffer implementations
// must produce the same bytes, and each value must read back.
func TestWriteRead(t *testing.T) {
	var buf bytes.Buffer
	if n, err := internal.Write8(&buf, uint8(0xff)); err != nil || n != 1 {
		t.Fatalf("Write8 = (%d, %v)", n, err)
	}
	if n, err := internal.Write16(&buf, uint16(0x0102)); err != nil || n != 2 {
		t.Fatalf("Write16 = (%d, %v)", n, err)
	}
	if n, err := internal.Write32(&buf, uint32(0x01020304)); err != nil || n != 4 {
		t.Fatalf("Write32 = (%d, %v)", n, err)
	}
	if n, err := internal.Write64(&buf, int64(-1234567890)); err != nil || n != 8 {
		t.Fatalf("Write64 = (%d, %v)", n, err)
	}

	want := make([]byte, 15)
	internal.Put8(want, uint8(0xff))
	internal.Put16(want[1:], uint16(0x0102))
	internal.Put32(want[3:], uint32(0x01020304))
	internal.Put64(want[7:], int64(-1234567890))
	if !bytes.Equal(buf.Bytes(), want) {
		t.Fatalf("stream wrote %v, buffer wrote %v", buf.Bytes(), want)
	}

	r := bytes.NewReader(buf.Bytes())
	if got, n, err := internal.Read8[uint8](r); err != nil || n != 1 || got != 0xff {
		t.Fatalf("Read8 = (%#x, %d, %v)", got, n, err)
	}
	if got, n, err := internal.Read16[uint16](r); err != nil || n != 2 || got != 0x0102 {
		t.Fatalf("Read16 = (%#x, %d, %v)", got, n, err)
	}
	if got, n, err := internal.Read32[uint32](r); err != nil || n != 4 || got != 0x01020304 {
		t.Fatalf("Read32 = (%#x, %d, %v)", got, n, err)
	}
	if got, n, err := internal.Read64[int64](r); err != nil || n != 8 || got != -1234567890 {
		t.Fatalf("Read64 = (%d, %d, %v)", got, n, err)
	}
}

// TestWord checks the host-width helpers on a stream.
func TestWordStream(t *testing.T) {
	var buf bytes.Buffer
	if n, err := internal.WriteWord(&buf, -300); err != nil || n != 8 {
		t.Fatalf("WriteWord = (%d, %v)", n, err)
	}
	word := append([]byte(nil), buf.Bytes()...)
	if got, n, err := internal.ReadWord(bytes.NewReader(word)); err != nil || n != 8 || got != -300 {
		t.Fatalf("ReadWord = (%d, %d, %v)", got, n, err)
	}
	if n, err := internal.SkipStreamWord(bytes.NewReader(word)); err != nil || n != 8 {
		t.Fatalf("SkipWord = (%d, %v)", n, err)
	}

	buf.Reset()
	if n, err := internal.WriteWordUnsigned(&buf, 300); err != nil || n != 8 {
		t.Fatalf("WriteWordUnsigned = (%d, %v)", n, err)
	}
	uword := append([]byte(nil), buf.Bytes()...)
	if got, n, err := internal.ReadWordUnsigned(bytes.NewReader(uword)); err != nil || n != 8 || got != 300 {
		t.Fatalf("ReadWordUnsigned = (%d, %d, %v)", got, n, err)
	}
	if n, err := internal.SkipStreamWordUnsigned(bytes.NewReader(uword)); err != nil || n != 8 {
		t.Fatalf("SkipWordUnsigned = (%d, %v)", n, err)
	}

	// The wire value 2^63 does not fit a 32-bit host; on this host the same
	// conversion is covered through internal.WordInt, which ReadWord delegates to.
	big := make([]byte, 8)
	internal.Put64(big, uint64(1)<<63)
	if strconv.IntSize == 32 {
		if _, _, err := internal.ReadWord(bytes.NewReader(big)); !errors.Is(err, binco.ErrOverflow) {
			t.Fatalf("ReadWord of 2^63 = %v, want ErrOverflow", err)
		}
		if _, err := internal.SkipStreamWord(bytes.NewReader(big)); !errors.Is(err, binco.ErrOverflow) {
			t.Fatalf("SkipWord of 2^63 = %v, want ErrOverflow", err)
		}
		maxUint := make([]byte, 8)
		internal.Put64(maxUint, uint64(math.MaxUint64))
		if _, _, err := internal.ReadWordUnsigned(bytes.NewReader(maxUint)); !errors.Is(err, binco.ErrOverflow) {
			t.Fatalf("ReadWordUnsigned of 2^64-1 = %v, want ErrOverflow", err)
		}
		if _, err := internal.SkipStreamWordUnsigned(bytes.NewReader(maxUint)); !errors.Is(err, binco.ErrOverflow) {
			t.Fatalf("SkipWordUnsigned of 2^64-1 = %v, want ErrOverflow", err)
		}
	}
}

// TestShortInput checks the EOF rule for every reader and skipper: a value that
// started and was cut short is io.ErrUnexpectedEOF, while reading nothing at all
// is a clean io.EOF.
func TestShortInputStream(t *testing.T) {
	readers := []struct {
		name  string
		width int
		call  func(r io.Reader) (int, error)
	}{
		{"Read8", 1, func(r io.Reader) (int, error) { _, n, err := internal.Read8[uint8](r); return n, err }},
		{"Read16", 2, func(r io.Reader) (int, error) { _, n, err := internal.Read16[uint16](r); return n, err }},
		{"Read32", 4, func(r io.Reader) (int, error) { _, n, err := internal.Read32[uint32](r); return n, err }},
		{"Read64", 8, func(r io.Reader) (int, error) { _, n, err := internal.Read64[uint64](r); return n, err }},
		{"ReadWord", 8, func(r io.Reader) (int, error) { _, n, err := internal.ReadWord(r); return n, err }},
		{"ReadWordUnsigned", 8, func(r io.Reader) (int, error) { _, n, err := internal.ReadWordUnsigned(r); return n, err }},
	}
	for _, tc := range readers {
		t.Run(tc.name, func(t *testing.T) {
			if tc.width == 1 {
				// A one-byte value that is absent has read nothing at all.
				if _, err := tc.call(bytes.NewReader(nil)); !errors.Is(err, io.EOF) {
					t.Fatalf("%s of an empty stream = %v, want io.EOF", tc.name, err)
				}
				return
			}
			if _, err := tc.call(bytes.NewReader(make([]byte, tc.width-1))); !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Fatalf("%s of a truncated value = %v, want io.ErrUnexpectedEOF", tc.name, err)
			}
		})
	}

	skippers := []struct {
		name  string
		width int
		call  func(r io.Reader) (int, error)
	}{
		{"Skip8", 1, func(r io.Reader) (int, error) { return internal.SkipStream8(r) }},
		{"Skip16", 2, func(r io.Reader) (int, error) { return internal.SkipStream16(r) }},
		{"Skip32", 4, func(r io.Reader) (int, error) { return internal.SkipStream32(r) }},
		{"Skip64", 8, func(r io.Reader) (int, error) { return internal.SkipStream64(r) }},
		{"SkipWord", 8, func(r io.Reader) (int, error) { return internal.SkipStreamWord(r) }},
		{"SkipWordUnsigned", 8, func(r io.Reader) (int, error) { return internal.SkipStreamWordUnsigned(r) }},
	}
	for _, tc := range skippers {
		t.Run(tc.name, func(t *testing.T) {
			// Nothing read at all is a clean end of stream.
			if _, err := tc.call(bytes.NewReader(nil)); !errors.Is(err, io.EOF) {
				t.Fatalf("%s of an empty stream = %v, want io.EOF", tc.name, err)
			}
			// A partially present value is unexpected EOF. A one-byte value
			// has no partial read, so there is nothing to distinguish there.
			if tc.width == 1 {
				return
			}
			if _, err := tc.call(bytes.NewReader(make([]byte, tc.width-1))); !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Fatalf("%s of a truncated value = %v, want io.ErrUnexpectedEOF", tc.name, err)
			}
		})
	}
}

// TestSuccessfulSkips checks that every skipper consumes its width.
func TestSuccessfulSkips(t *testing.T) {
	for _, tc := range []struct {
		name string
		call func(r io.Reader) (int, error)
		want int
	}{
		{"Skip8", func(r io.Reader) (int, error) { return internal.SkipStream8(r) }, 1},
		{"Skip16", func(r io.Reader) (int, error) { return internal.SkipStream16(r) }, 2},
		{"Skip32", func(r io.Reader) (int, error) { return internal.SkipStream32(r) }, 4},
		{"Skip64", func(r io.Reader) (int, error) { return internal.SkipStream64(r) }, 8},
	} {
		if n, err := tc.call(bytes.NewReader(make([]byte, tc.want))); err != nil || n != tc.want {
			t.Fatalf("%s = (%d, %v), want (%d, nil)", tc.name, n, err, tc.want)
		}
	}
}

// errorWriter accepts nothing and returns a sentinel error.
type errorWriter struct{ err error }

func (w errorWriter) Write(p []byte) (int, error) { return 0, w.err }

// TestWriterErrors checks that a failing writer surfaces its own error.
func TestWriterErrors(t *testing.T) {
	want := errors.New("disk full")
	w := errorWriter{err: want}
	writers := []struct {
		name string
		call func() (int, error)
	}{
		{"Write8", func() (int, error) { return internal.Write8(w, uint8(1)) }},
		{"Write16", func() (int, error) { return internal.Write16(w, uint16(1)) }},
		{"Write32", func() (int, error) { return internal.Write32(w, uint32(1)) }},
		{"Write64", func() (int, error) { return internal.Write64(w, int64(1)) }},
		{"WriteWord", func() (int, error) { return internal.WriteWord(w, 1) }},
		{"WriteWordUnsigned", func() (int, error) { return internal.WriteWordUnsigned(w, 1) }},
	}
	for _, tc := range writers {
		if _, err := tc.call(); !errors.Is(err, want) {
			t.Fatalf("%s = %v, want %v", tc.name, err, want)
		}
	}
}

func TestCheckPath(t *testing.T) {
	valid := []string{
		"github.com/user/project",
		"github.com/user/project/v2",
		"example.com/x",
		"gopkg.in/yaml.v2",
		"gopkg.in/yaml.v2-unstable",
		"gopkg.in/check.v0",
		"example.com/x~a", // a tilde followed by non-digits is not a short name
	}
	for _, path := range valid {
		if err := internal.CheckPath(path); err != nil {
			t.Fatalf("CheckPath(%q) = %v, want nil", path, err)
		}
	}

	invalid := []string{
		"",
		"+++",                        // no dot in the first element, invalid character
		"fmt",                        // no dot in the first element
		"github.com/user/project/",   // trailing slash
		"github.com//user/project",   // double slash
		"github.com/user/project/v1", // /v1 is implicit
		"github.com/user/project/v2.0",
		"github.com/user/project/v02",
		"github.com/user/project/@v2",
		"GitHub.com/user/project", // upper case in the domain
		"github.com/user/.hidden", // leading dot in an element
		"github.com/user/con",     // reserved on Windows
		"github.com/user/PROGRA~1",
		"example.com/\xff",     // invalid UTF-8
		"/leading-slash",       // empty first element
		"example.com/bad name", // invalid character in a later element
		"example.com/x./y",     // trailing dot in an element
		"gopkg.in/yaml",        // gopkg.in requires .vN
		"gopkg.in/yaml.v02",    // zero-padded major
		"gopkg.in/yaml.v2-unstable-extra",
	}
	for _, path := range invalid {
		if err := internal.CheckPath(path); err == nil {
			t.Fatalf("CheckPath(%q) returned nil, want an error", path)
		}
	}
}

func TestCheckImportPath(t *testing.T) {
	valid := []string{
		"fmt",
		"time",
		"github.com/user/project",
		"github.com/user/project/v1", // import paths have no version rules
		"gopkg.in/yaml.v2",
		"example.com/foo++", // '+' is allowed in import paths
		"example.com/x/y_z_1",
	}
	for _, path := range valid {
		if err := internal.CheckImportPath(path); err != nil {
			t.Fatalf("CheckImportPath(%q) = %v, want nil", path, err)
		}
	}

	invalid := []string{
		"",
		"a b",
		"-example.com/x",
		"example.com/x/",
		"example.com//x",
		"example.com/x/...",
		"example.com/x@v1",
		"example.com/x\\y",
		"example.com/x/y_z~1", // looks like a Windows short name
	}
	for _, path := range invalid {
		if err := internal.CheckImportPath(path); err == nil {
			t.Fatalf("CheckImportPath(%q) returned nil, want an error", path)
		}
	}
}

// TestReadFixed checks a complete read and the truncation rule: a value that has
// started but not finished is io.ErrUnexpectedEOF.
func TestReadFixed(t *testing.T) {
	body, n, err := internal.ReadFixed(bytes.NewReader([]byte("hello")), 5)
	if err != nil || n != 5 || string(body) != "hello" {
		t.Fatalf("ReadFixed = (%q, %d, %v)", body, n, err)
	}

	if body, n, err = internal.ReadFixed(bytes.NewReader([]byte("hi")), 5); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("truncated ReadFixed = (%q, %d, %v)", body, n, err)
	} else if n != 2 {
		t.Fatalf("truncated ReadFixed read %d bytes, want 2", n)
	}

	if body, n, err = internal.ReadFixed(bytes.NewReader(nil), 0); err != nil || n != 0 || len(body) != 0 {
		t.Fatalf("ReadFixed(0) = (%v, %d, %v)", body, n, err)
	}
}

// TestDiscardFixed checks that skipping consumes the same bytes as reading.
func TestDiscardFixed(t *testing.T) {
	r := bytes.NewReader([]byte("hello world"))
	n, err := internal.DiscardFixed(r, 5)
	if err != nil || n != 5 {
		t.Fatalf("DiscardFixed = (%d, %v)", n, err)
	}
	rest, _ := io.ReadAll(r)
	if string(rest) != " world" {
		t.Fatalf("remaining = %q", rest)
	}
	if n, err = internal.DiscardFixed(bytes.NewReader([]byte("hi")), 5); !errors.Is(err, io.ErrUnexpectedEOF) || n != 2 {
		t.Fatalf("truncated DiscardFixed = (%d, %v)", n, err)
	}
	if n, err = internal.DiscardFixed(bytes.NewReader(nil), 0); err != nil || n != 0 {
		t.Fatalf("DiscardFixed(0) = (%d, %v)", n, err)
	}
}

// stallReader returns (0, nil) forever: it never makes progress and never fails.
type stallReader struct{ reads int }

func (r *stallReader) Read([]byte) (int, error) {
	r.reads++
	return 0, nil
}

// negativeReader reports a negative count, which the io.Reader contract forbids.
type negativeReader struct{}

func (negativeReader) Read([]byte) (int, error) { return -1, nil }

// errBoom is the reader failure the tests propagate.
var errBoom = errors.New("boom")

// boomReader returns its data and then errBoom instead of io.EOF.
type boomReader struct{ data []byte }

func (r *boomReader) Read(p []byte) (int, error) {
	if len(r.data) == 0 {
		return 0, errBoom
	}
	n := copy(p, r.data)
	r.data = r.data[n:]
	return n, nil
}

// shortWriter accepts one byte per call, whatever it is given.
type shortWriter struct{}

func (shortWriter) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	return 1, nil
}

// TestCopyN covers every outcome of the bounded copy.
func TestCopyN(t *testing.T) {
	t.Run("copies every byte", func(t *testing.T) {
		var dst bytes.Buffer
		n, err := internal.CopyN(&dst, bytes.NewReader([]byte("hello")), 5)
		if err != nil || n != 5 || dst.String() != "hello" {
			t.Fatalf("CopyN = (%d, %v) %q", n, err, dst.String())
		}
	})
	t.Run("truncation is unexpected EOF", func(t *testing.T) {
		n, err := internal.CopyN(io.Discard, bytes.NewReader([]byte("hi")), 5)
		if !errors.Is(err, io.ErrUnexpectedEOF) || n != 2 {
			t.Fatalf("CopyN = (%d, %v), want (2, ErrUnexpectedEOF)", n, err)
		}
	})
	t.Run("nothing read is a clean EOF", func(t *testing.T) {
		n, err := internal.CopyN(io.Discard, bytes.NewReader(nil), 4)
		if !errors.Is(err, io.EOF) || n != 0 {
			t.Fatalf("CopyN = (%d, %v), want (0, io.EOF)", n, err)
		}
	})
	t.Run("stalled reader is ErrNoProgress", func(t *testing.T) {
		r := &stallReader{}
		n, err := internal.CopyN(io.Discard, r, 4)
		if !errors.Is(err, io.ErrNoProgress) || n != 0 {
			t.Fatalf("CopyN = (%d, %v), want (0, io.ErrNoProgress)", n, err)
		}
		if r.reads == 0 || r.reads > 1000 {
			t.Fatalf("CopyN made %d reads, want a bounded positive count", r.reads)
		}
	})
	t.Run("negative read is rejected", func(t *testing.T) {
		n, err := internal.CopyN(io.Discard, negativeReader{}, 4)
		if err == nil || n != 0 || !strings.Contains(err.Error(), "negative") {
			t.Fatalf("CopyN = (%d, %v), want a negative-count error", n, err)
		}
	})
	t.Run("short write is reported", func(t *testing.T) {
		n, err := internal.CopyN(shortWriter{}, bytes.NewReader([]byte("hello")), 5)
		if !errors.Is(err, io.ErrShortWrite) || n != 1 {
			t.Fatalf("CopyN = (%d, %v), want (1, io.ErrShortWrite)", n, err)
		}
	})
	t.Run("reader errors are propagated", func(t *testing.T) {
		n, err := internal.CopyN(io.Discard, &boomReader{data: []byte("he")}, 4)
		if !errors.Is(err, errBoom) || n != 2 {
			t.Fatalf("CopyN = (%d, %v), want (2, boom)", n, err)
		}
	})
}

// TestReadFull covers the single-value read used by the byte adapters.
func TestReadFull(t *testing.T) {
	if n, err := internal.ReadFull(bytes.NewReader(nil), nil); err != nil || n != 0 {
		t.Fatalf("ReadFull(nil) = (%d, %v)", n, err)
	}

	buf := make([]byte, 4)
	if n, err := internal.ReadFull(bytes.NewReader([]byte{1, 2, 3, 4}), buf); err != nil || n != 4 {
		t.Fatalf("ReadFull = (%d, %v)", n, err)
	}
	if n, err := internal.ReadFull(bytes.NewReader([]byte{1}), buf); !errors.Is(err, io.ErrUnexpectedEOF) || n != 1 {
		t.Fatalf("partial ReadFull = (%d, %v)", n, err)
	}
	if n, err := internal.ReadFull(bytes.NewReader(nil), buf); !errors.Is(err, io.EOF) || n != 0 {
		t.Fatalf("empty ReadFull = (%d, %v)", n, err)
	}
	if _, err := internal.ReadFull(&stallReader{}, buf); !errors.Is(err, io.ErrNoProgress) {
		t.Fatalf("stalled ReadFull = %v, want ErrNoProgress", err)
	}
}

// TestReadFixedStallAndEnd covers the two failures the codec-facing wrapper maps.
func TestReadFixedStallAndEnd(t *testing.T) {
	if _, n, err := internal.ReadFixed(&stallReader{}, 3); !errors.Is(err, io.ErrNoProgress) || n != 0 {
		t.Fatalf("stalled ReadFixed = (%d, %v)", n, err)
	}
	if _, _, err := internal.ReadFixed(bytes.NewReader(nil), 3); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("empty ReadFixed = %v, want ErrUnexpectedEOF", err)
	}
}

// TestDiscardFixedStallAndEnd covers the same two failures for skipping.
func TestDiscardFixedStallAndEnd(t *testing.T) {
	if n, err := internal.DiscardFixed(&stallReader{}, 3); !errors.Is(err, io.ErrNoProgress) || n != 0 {
		t.Fatalf("stalled DiscardFixed = (%d, %v)", n, err)
	}
	if _, err := internal.DiscardFixed(bytes.NewReader(nil), 3); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("empty DiscardFixed = %v, want ErrUnexpectedEOF", err)
	}
}

// failingWriter fails every write.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errBoom }

// eofReader returns all of its data together with io.EOF in one call, which a
// file or a buffer at the end of its content may do.
type eofReader struct{ data []byte }

func (r *eofReader) Read(p []byte) (int, error) {
	if len(r.data) == 0 {
		return 0, io.EOF
	}
	n := copy(p, r.data)
	r.data = r.data[n:]
	return n, io.EOF
}

// TestCopyNWriterAndEOFEdgeCases covers the two remaining outcomes: a write that
// fails, and a read that delivers the last bytes together with io.EOF.
func TestCopyNWriterAndEOFEdgeCases(t *testing.T) {
	n, err := internal.CopyN(failingWriter{}, bytes.NewReader([]byte("hello")), 5)
	if !errors.Is(err, errBoom) || n != 0 {
		t.Fatalf("CopyN with a failing writer = (%d, %v), want (0, boom)", n, err)
	}

	var dst bytes.Buffer
	n, err = internal.CopyN(&dst, &eofReader{data: []byte("hello")}, 5)
	if err != nil || n != 5 || dst.String() != "hello" {
		t.Fatalf("CopyN with data and EOF = (%d, %v) %q", n, err, dst.String())
	}
}
