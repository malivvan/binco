// Package internal holds the shared implementation details of the module:
// little-endian byte and stream coding, the bulk-copy decision, bounded stream
// reads, generated-import pruning and module-path validation.
//
// Nothing here is public API, and nothing outside this module may import it.
package internal

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io"
	"path"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
	"unsafe"

	"github.com/malivvan/binco"
)

// Put64 writes t as eight little-endian bytes and reports the size.
func Put64[T binco.Integer64](bs []byte, t T) int {
	binco.CheckWrite(bs, 0, binco.Num64RawSize)
	binary.LittleEndian.PutUint64(bs, uint64(t))
	return binco.Num64RawSize
}

// Put32 writes t as four little-endian bytes and reports the size.
func Put32[T binco.Integer32](bs []byte, t T) int {
	binco.CheckWrite(bs, 0, binco.Num32RawSize)
	binary.LittleEndian.PutUint32(bs, uint32(t))
	return binco.Num32RawSize
}

// Put16 writes t as two little-endian bytes and reports the size.
func Put16[T binco.Integer16](bs []byte, t T) int {
	binco.CheckWrite(bs, 0, binco.Num16RawSize)
	binary.LittleEndian.PutUint16(bs, uint16(t))
	return binco.Num16RawSize
}

// Put8 writes t as one byte and reports the size.
func Put8[T binco.Integer8](bs []byte, t T) int {
	binco.CheckWrite(bs, 0, binco.Num8RawSize)
	bs[0] = byte(t)
	return binco.Num8RawSize
}

// Get64 reads eight little-endian bytes.
func Get64[T binco.Integer64](bs []byte) (t T, n int, err error) {
	if len(bs) < binco.Num64RawSize {
		return t, 0, binco.ErrTruncated
	}
	return T(binary.LittleEndian.Uint64(bs)), binco.Num64RawSize, nil
}

// Get32 reads four little-endian bytes.
func Get32[T binco.Integer32](bs []byte) (t T, n int, err error) {
	if len(bs) < binco.Num32RawSize {
		return t, 0, binco.ErrTruncated
	}
	return T(binary.LittleEndian.Uint32(bs)), binco.Num32RawSize, nil
}

// Get16 reads two little-endian bytes.
func Get16[T binco.Integer16](bs []byte) (t T, n int, err error) {
	if len(bs) < binco.Num16RawSize {
		return t, 0, binco.ErrTruncated
	}
	return T(binary.LittleEndian.Uint16(bs)), binco.Num16RawSize, nil
}

// Get8 reads one byte.
func Get8[T binco.Integer8](bs []byte) (t T, n int, err error) {
	if len(bs) < binco.Num8RawSize {
		return t, 0, binco.ErrTruncated
	}
	return T(bs[0]), binco.Num8RawSize, nil
}

// Skip64 advances over eight bytes.
func Skip64(bs []byte) (int, error) { return skipBytes(bs, binco.Num64RawSize) }

// Skip32 advances over four bytes.
func Skip32(bs []byte) (int, error) { return skipBytes(bs, binco.Num32RawSize) }

// Skip16 advances over two bytes.
func Skip16(bs []byte) (int, error) { return skipBytes(bs, binco.Num16RawSize) }

// Skip8 advances over one byte.
func Skip8(bs []byte) (int, error) { return skipBytes(bs, binco.Num8RawSize) }

func skipBytes(bs []byte, size int) (int, error) {
	if len(bs) < size {
		return 0, binco.ErrTruncated
	}
	return size, nil
}

// PutWord writes an int in the wire word width, which is always 64 bits.
func PutWord(bs []byte, v int) int {
	return Put64(bs, int64(v))
}

// GetWord reads an int of the wire word width, reporting ErrOverflow when the
// host int is narrower than the values.
func GetWord(bs []byte) (int, int, error) {
	raw, n, err := Get64[int64](bs)
	if err != nil {
		return 0, n, err
	}
	v, err := binco.WordInt(raw, strconv.IntSize)
	return v, n, err
}

// SkipWord advances over an int of the wire word width.
//
// It reads the value, so a host that cannot hold it reports the same
// ErrOverflow that Unmarshal does.
func SkipWord(bs []byte) (int, error) {
	_, n, err := GetWord(bs)
	return n, err
}

// PutWordUnsigned writes a uint in the wire word width.
func PutWordUnsigned(bs []byte, v uint) int {
	return Put64(bs, uint64(v))
}

// GetWordUnsigned reads a uint of the wire word width, reporting ErrOverflow
// when the host uint is narrower than the values.
func GetWordUnsigned(bs []byte) (uint, int, error) {
	raw, n, err := Get64[uint64](bs)
	if err != nil {
		return 0, n, err
	}
	v, err := binco.WordUint(raw, strconv.IntSize)
	return v, n, err
}

// SkipWordUnsigned advances over a uint of the wire word width.
func SkipWordUnsigned(bs []byte) (int, error) {
	_, n, err := GetWordUnsigned(bs)
	return n, err
}

// Write64 writes t as eight little-endian bytes.
func Write64[T binco.Integer64](w io.Writer, t T) (int, error) {
	var buf [binco.Num64RawSize]byte
	binary.LittleEndian.PutUint64(buf[:], uint64(t))
	return w.Write(buf[:])
}

// Write32 writes t as four little-endian bytes.
func Write32[T binco.Integer32](w io.Writer, t T) (int, error) {
	var buf [binco.Num32RawSize]byte
	binary.LittleEndian.PutUint32(buf[:], uint32(t))
	return w.Write(buf[:])
}

// Write16 writes t as two little-endian bytes.
func Write16[T binco.Integer16](w io.Writer, t T) (int, error) {
	var buf [binco.Num16RawSize]byte
	binary.LittleEndian.PutUint16(buf[:], uint16(t))
	return w.Write(buf[:])
}

// Write8 writes t as one byte.
func Write8[T binco.Integer8](w io.Writer, t T) (int, error) {
	var buf [binco.Num8RawSize]byte
	buf[0] = byte(t)
	return w.Write(buf[:])
}

// Read64 reads eight little-endian bytes.
func Read64[T binco.Integer64](r io.Reader) (t T, n int, err error) {
	var buf [binco.Num64RawSize]byte
	n, err = ReadFull(r, buf[:])
	if err != nil {
		return
	}
	return T(binary.LittleEndian.Uint64(buf[:])), n, nil
}

// Read32 reads four little-endian bytes.
func Read32[T binco.Integer32](r io.Reader) (t T, n int, err error) {
	var buf [binco.Num32RawSize]byte
	n, err = ReadFull(r, buf[:])
	if err != nil {
		return
	}
	return T(binary.LittleEndian.Uint32(buf[:])), n, nil
}

// Read16 reads two little-endian bytes.
func Read16[T binco.Integer16](r io.Reader) (t T, n int, err error) {
	var buf [binco.Num16RawSize]byte
	n, err = ReadFull(r, buf[:])
	if err != nil {
		return
	}
	return T(binary.LittleEndian.Uint16(buf[:])), n, nil
}

// Read8 reads one byte.
func Read8[T binco.Integer8](r io.Reader) (t T, n int, err error) {
	var buf [binco.Num8RawSize]byte
	n, err = ReadFull(r, buf[:])
	if err != nil {
		return
	}
	return T(buf[0]), n, nil
}

// Skip64 advances over eight bytes.
func SkipStream64(r io.Reader) (int, error) { return skipStream(r, binco.Num64RawSize) }

// Skip32 advances over four bytes.
func SkipStream32(r io.Reader) (int, error) { return skipStream(r, binco.Num32RawSize) }

// Skip16 advances over two bytes.
func SkipStream16(r io.Reader) (int, error) { return skipStream(r, binco.Num16RawSize) }

// Skip8 advances over one byte.
func SkipStream8(r io.Reader) (int, error) { return skipStream(r, binco.Num8RawSize) }

func skipStream(r io.Reader, size int) (int, error) {
	n, err := CopyN(io.Discard, r, int64(size))
	return int(n), err
}

// WriteWord writes an int in the wire word width, which is always 64 bits.
func WriteWord(w io.Writer, v int) (int, error) {
	return Write64(w, int64(v))
}

// ReadWord reads an int of the wire word width, reporting ErrOverflow when the
// host int is narrower than the values.
func ReadWord(r io.Reader) (int, int, error) {
	raw, n, err := Read64[int64](r)
	if err != nil {
		return 0, n, err
	}
	v, err := binco.WordInt(raw, strconv.IntSize)
	return v, n, err
}

// SkipWord advances over an int of the wire word width.
//
// It reads the value, so a host that cannot hold it reports the same
// ErrOverflow that Unmarshal does.
func SkipStreamWord(r io.Reader) (int, error) {
	_, n, err := ReadWord(r)
	return n, err
}

// WriteWordUnsigned writes a uint in the wire word width.
func WriteWordUnsigned(w io.Writer, v uint) (int, error) {
	return Write64(w, uint64(v))
}

// ReadWordUnsigned reads a uint of the wire word width, reporting ErrOverflow
// when the host uint is narrower than the values.
func ReadWordUnsigned(r io.Reader) (uint, int, error) {
	raw, n, err := Read64[uint64](r)
	if err != nil {
		return 0, n, err
	}
	v, err := binco.WordUint(raw, strconv.IntSize)
	return v, n, err
}

// SkipWordUnsigned advances over a uint of the wire word width.
func SkipStreamWordUnsigned(r io.Reader) (int, error) {
	_, n, err := ReadWordUnsigned(r)
	return n, err
}

// Of reports the encoded width of one value when serializer writes raw
// little-endian values of exactly the size of T.
func Of[T any](serializer any) (width int, ok bool) {
	fixed, isFixed := serializer.(binco.FixedWidth)
	if !isFixed || !binco.HostLittleEndian {
		return 0, false
	}
	width = fixed.FixedWidth()
	if width <= 0 || int(unsafe.Sizeof(*new(T))) != width {
		return 0, false
	}
	return width, true
}

// maxEmptyReads is the number of consecutive (0, nil) reads a stream may make
// before it is considered stalled. It is the bound io.ReadAll uses.
const maxEmptyReads = 100

// errNegativeRead reports a reader that returned a negative count.
var errNegativeRead = errors.New("streamio: reader returned a negative count")

// CopyN copies exactly n bytes from src to dst.
//
// written is the number of bytes copied, which is smaller than n when the stream
// ends early (io.ErrUnexpectedEOF) or stalls (io.ErrNoProgress).
func CopyN(dst io.Writer, src io.Reader, n int64) (written int64, err error) {
	var buf [4096]byte
	empty := 0
	for written < n {
		if empty >= maxEmptyReads {
			return written, io.ErrNoProgress
		}
		want := int64(len(buf))
		if remaining := n - written; remaining < want {
			want = remaining
		}
		m, rerr := src.Read(buf[:want])
		if m < 0 {
			return written, errNegativeRead
		}
		if m > 0 {
			empty = 0
			w, werr := dst.Write(buf[:m])
			written += int64(w)
			if werr != nil {
				return written, werr
			}
			if w != m {
				return written, io.ErrShortWrite
			}
		} else if rerr == nil {
			empty++
		}
		if rerr != nil {
			if rerr == io.EOF {
				// The same distinction as io.ReadFull: nothing read is a clean
				// end of stream, a partial value is a truncation. Callers that
				// have already consumed part of the value (the blob decoders,
				// which read a length first) map io.EOF themselves.
				if written > 0 && written < n {
					return written, io.ErrUnexpectedEOF
				}
				if written >= n {
					return written, nil
				}
				return written, io.EOF
			}
			return written, rerr
		}
	}
	return written, nil
}

// ReadFull reads exactly len(buf) bytes, with the same stall guard as CopyN.
func ReadFull(r io.Reader, buf []byte) (n int, err error) {
	if len(buf) == 0 {
		return 0, nil
	}
	var n1 int64
	n1, err = CopyN(&sliceWriter{buf: buf}, r, int64(len(buf)))
	return int(n1), err
}

// sliceWriter writes into a fixed buffer without allocating.
type sliceWriter struct {
	buf []byte
	n   int
}

func (w *sliceWriter) Write(p []byte) (int, error) {
	n := copy(w.buf[w.n:], p)
	w.n += n
	return n, nil
}

// ReadFixed reads exactly length bytes. It returns the bytes plus the number
// read, which is smaller than length on a truncated stream.
func ReadFixed(r io.Reader, length int) (body []byte, n int, err error) {
	if length == 0 {
		return []byte{}, 0, nil
	}
	var buf bytes.Buffer
	n1, err := CopyN(&buf, r, int64(length))
	if err != nil {
		if err == io.EOF {
			// The length was already read, so the stream ends inside the values.
			err = io.ErrUnexpectedEOF
		}
		return nil, int(n1), err
	}
	return buf.Bytes(), int(n1), nil
}

// DiscardFixed skips exactly length bytes.
func DiscardFixed(r io.Reader, length int) (n int, err error) {
	if length == 0 {
		return 0, nil
	}
	n1, err := CopyN(io.Discard, r, int64(length))
	if err == io.EOF {
		err = io.ErrUnexpectedEOF
	}
	return int(n1), err
}

// Process prunes the unused imports of src and returns gofmt-formatted source.
func Process(src []byte) ([]byte, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "generated.go", src, parser.ParseComments)
	if err != nil {
		return src, err
	}
	specs := prune(collectImports(file), usedQualifiers(file))
	return format.Source(rewrite(fset, src, file, specs))
}

// importSpec is one import of the generated file.
type importSpec struct {
	// alias is the explicit import name, empty when the import is plain.
	alias string
	path  string
}

// collectImports returns the imports of file in source order.
func collectImports(file *ast.File) (specs []importSpec) {
	for _, spec := range file.Imports {
		// The parser rejected every literal it could not decode, so Unquote
		// cannot fail here.
		path, _ := strconv.Unquote(spec.Path.Value)
		var alias string
		if spec.Name != nil {
			alias = spec.Name.Name
		}
		specs = append(specs, importSpec{alias: alias, path: path})
	}
	return specs
}

// usedQualifiers returns the identifiers that appear before a selector, which is
// how a generated file refers to an imported package ("varint.Int").
//
// The check is syntactic: a local variable that happens to share a package name
// would keep an import that is not needed. Generated code does not do that, and
// erring towards keeping an import only costs a compile error that the caller
// sees immediately, while dropping a used one would be a silent break.
func usedQualifiers(file *ast.File) map[string]struct{} {
	used := make(map[string]struct{})
	ast.Inspect(file, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if ident, ok := sel.X.(*ast.Ident); ok {
			used[ident.Name] = struct{}{}
		}
		return true
	})
	return used
}

// prune drops the imports whose qualifier is unused and the duplicate imports of
// one path.
func prune(specs []importSpec, used map[string]struct{}) (kept []importSpec) {
	byPath := make(map[string]int, len(specs))
	for _, spec := range specs {
		name := spec.alias
		if name == "" {
			name = path.Base(spec.path)
		}
		// A blank or dot import has side effects, so it is never unused.
		if name != "_" && name != "." {
			if _, ok := used[name]; !ok {
				continue
			}
		}
		if i, dup := byPath[spec.path]; dup {
			// Prefer the explicit alias: it is the one the generated code
			// refers to when the package name differs from the path.
			if kept[i].alias == "" && spec.alias != "" {
				kept[i] = spec
			}
			continue
		}
		byPath[spec.path] = len(kept)
		kept = append(kept, spec)
	}
	return kept
}

// rewrite replaces the import declaration of src with specs, or removes it when
// nothing is left. It returns src unchanged when the file has no import
// declaration and none is needed.
func rewrite(fset *token.FileSet, src []byte, file *ast.File, specs []importSpec) []byte {
	decl := importDecl(file)
	if decl == nil {
		// Every spec comes from an import declaration, so there is nothing to
		// rewrite and nothing to add.
		return src
	}
	start := fset.Position(decl.Pos()).Offset
	end := fset.Position(decl.End()).Offset
	replacement := ""
	if len(specs) > 0 {
		replacement = render(specs)
	}
	out := make([]byte, 0, len(src)+len(replacement))
	out = append(out, src[:start]...)
	out = append(out, replacement...)
	rest := src[end:]
	// Removing the declaration must not leave the blank lines it occupied.
	if replacement == "" {
		out = bytes.TrimRight(out, "\n")
		rest = bytes.TrimLeft(rest, "\n")
		out = append(out, '\n', '\n')
	}
	out = append(out, rest...)
	return out
}

// importDecl returns the import declaration of file, if it has one.
func importDecl(file *ast.File) *ast.GenDecl {
	for _, decl := range file.Decls {
		if gen, ok := decl.(*ast.GenDecl); ok && gen.Tok == token.IMPORT {
			return gen
		}
	}
	return nil
}

// render writes an import block with the standard library first and one entry
// per line, which is what gofmt would produce.
func render(specs []importSpec) string {
	sorted := make([]importSpec, len(specs))
	copy(sorted, specs)
	sort.SliceStable(sorted, func(i, j int) bool {
		si, sj := isStdlib(sorted[i].path), isStdlib(sorted[j].path)
		if si != sj {
			return si
		}
		return sorted[i].path < sorted[j].path
	})
	var b strings.Builder
	b.WriteString("import (\n")
	for i, spec := range sorted {
		if i > 0 && isStdlib(sorted[i-1].path) && !isStdlib(spec.path) {
			b.WriteByte('\n')
		}
		b.WriteByte('\t')
		if spec.alias != "" {
			b.WriteString(spec.alias)
			b.WriteByte(' ')
		}
		b.WriteString(strconv.Quote(spec.path))
		b.WriteByte('\n')
	}
	b.WriteString(")")
	return b.String()
}

// isStdlib reports whether an import path belongs to the standard library. The
// convention the Go toolchain uses is that the first element has no dot.
func isStdlib(importPath string) bool {
	first := importPath
	if i := strings.IndexByte(first, '/'); i >= 0 {
		first = first[:i]
	}
	return !strings.Contains(first, ".")
}

// kind selects the character set and the extra rules of a path.
type kind int

const (
	// moduleKind is used for module paths: the first element is a domain name
	// and the last one may carry a major-version suffix.
	moduleKind kind = iota
	// importKind is used for import paths: a superset of the module characters
	// (it also allows '+'), with no domain or version-suffix rules.
	importKind
)

// CheckImportPath reports whether path is a valid import path.
func CheckImportPath(path string) error {
	if err := checkPath(path, importKind); err != nil {
		return fmt.Errorf("invalid import path %q: %w", path, err)
	}
	return nil
}

// CheckPath reports whether path is a valid module path.
//
// A module path is an import path whose first element looks like a domain name
// (lower-case letters, digits, dots and dashes, at least one dot, no leading
// dash) and whose final element is not a malformed major-version suffix such as
// "/v1" or "/v2.0".
func CheckPath(path string) error {
	if err := checkPath(path, moduleKind); err != nil {
		return fmt.Errorf("invalid module path %q: %w", path, err)
	}
	first := path
	if i := strings.IndexByte(first, '/'); i >= 0 {
		first = first[:i]
	}
	// checkPath has already rejected an empty first element and a leading dash,
	// so only the domain-name rule is left to check here.
	if !strings.Contains(first, ".") {
		return fmt.Errorf("invalid module path %q: missing dot in first path element", path)
	}
	for _, r := range first {
		if !firstElementOK(r) {
			return fmt.Errorf("invalid module path %q: invalid character %q in first path element", path, r)
		}
	}
	if !validVersionSuffix(path) {
		return fmt.Errorf("invalid module path %q: invalid version suffix", path)
	}
	return nil
}

// checkPath applies the rules shared by both kinds: valid UTF-8, no empty
// elements, no leading or trailing slash and no double slash.
func checkPath(path string, k kind) error {
	if !utf8.ValidString(path) {
		return fmt.Errorf("invalid UTF-8")
	}
	if path == "" {
		return fmt.Errorf("empty path")
	}
	if path[0] == '-' {
		return fmt.Errorf("leading dash")
	}
	if strings.Contains(path, "//") {
		return fmt.Errorf("double slash")
	}
	if path[len(path)-1] == '/' {
		return fmt.Errorf("trailing slash")
	}
	start := 0
	for i, r := range path {
		if r != '/' {
			continue
		}
		if err := checkElem(path[start:i], k); err != nil {
			return err
		}
		start = i + 1
	}
	return checkElem(path[start:], k)
}

// checkElem applies the rules of one path element.
func checkElem(elem string, k kind) error {
	if elem == "" {
		return fmt.Errorf("empty path element")
	}
	if strings.Count(elem, ".") == len(elem) {
		return fmt.Errorf("invalid path element %q", elem)
	}
	if elem[0] == '.' && k == moduleKind {
		return fmt.Errorf("leading dot in path element")
	}
	if elem[len(elem)-1] == '.' {
		return fmt.Errorf("trailing dot in path element")
	}
	for _, r := range elem {
		if !elementRuneOK(r, k) {
			return fmt.Errorf("invalid character %q in path element %q", r, elem)
		}
	}
	// The prefix before the first dot must not be a reserved file name on
	// Windows, and the element must not look like a Windows short name
	// ("PROGRA~1"), so that a path stays usable as a file path there.
	short := elem
	if i := strings.IndexByte(short, '.'); i >= 0 {
		short = short[:i]
	}
	for _, reserved := range badWindowsNames {
		if strings.EqualFold(reserved, short) {
			return fmt.Errorf("%q is a reserved name on Windows", short)
		}
	}
	if tilde := strings.LastIndexByte(short, '~'); tilde >= 0 && tilde < len(short)-1 {
		if allDigits(short[tilde+1:]) {
			return fmt.Errorf("trailing tilde and digits in path element %q", elem)
		}
	}
	return nil
}

// validVersionSuffix reports whether the last element of a module path is not a
// malformed major-version suffix.
//
// A suffix of the form "/vN" is allowed for N >= 2 only: "/v1" is implicit in
// the path and "/v2.0" or "/v02" are ambiguous with a real package name.
// gopkg.in uses ".vN" instead and requires it on every path.
func validVersionSuffix(path string) bool {
	if strings.HasPrefix(path, "gopkg.in/") {
		return validGopkgInSuffix(path)
	}
	i := len(path)
	dotted := false
	for i > 0 && (isDigit(path[i-1]) || path[i-1] == '.') {
		if path[i-1] == '.' {
			dotted = true
		}
		i--
	}
	if i <= 1 || i == len(path) || path[i-1] != 'v' || path[i-2] != '/' {
		return true
	}
	major := path[i-2:]
	return !dotted && len(major) > 2 && major[2] != '0' && major != "/v1"
}

// validGopkgInSuffix applies the gopkg.in naming convention: every path ends in
// ".vN", with an optional "-unstable" suffix, and N is not zero-padded.
func validGopkgInSuffix(path string) bool {
	i := len(path)
	if strings.HasSuffix(path, "-unstable") {
		i -= len("-unstable")
	}
	for i > 0 && isDigit(path[i-1]) {
		i--
	}
	if i <= 1 || path[i-1] != 'v' || path[i-2] != '.' {
		return false
	}
	major := path[i-2:]
	return len(major) > 2 && (major[2] != '0' || major == ".v0")
}

// firstElementOK reports whether r may appear in the first element of a module
// path, which by convention is a domain name.
func firstElementOK(r rune) bool {
	return r == '-' || r == '.' || '0' <= r && r <= '9' || 'a' <= r && r <= 'z'
}

// elementRuneOK reports whether r may appear in a path element of the given
// kind.
func elementRuneOK(r rune, k kind) bool {
	if k == importKind && r == '+' {
		return true
	}
	return r == '-' || r == '.' || r == '_' || r == '~' ||
		'0' <= r && r <= '9' || 'A' <= r && r <= 'Z' || 'a' <= r && r <= 'z'
}

func isDigit(b byte) bool {
	return '0' <= b && b <= '9'
}

func allDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isDigit(s[i]) {
			return false
		}
	}
	return s != ""
}

// badWindowsNames are the file names Windows reserves in every directory.
var badWindowsNames = []string{
	"CON", "PRN", "AUX", "NUL",
	"COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9",
	"LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9",
}
