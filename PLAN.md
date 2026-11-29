# PLAN.md — Deterministic byte-slice type identifiers

**Status:** implementation plan only. No production code has been changed.
**Baseline:** commit `b937430` (tag `v1.0.4`), Go 1.27.3, `github.com/malivvan/xxhash v1.2.1`.
**Audience:** an implementation agent (Reasonix/deepseek-flash). Follow the phases in order and run the verification command after each phase. Do not skip the test migrations: the type change makes many existing tests fail to compile, and that is expected.

## Implementation progress

- [x] Phase 1 — core `binco.Type`
- [x] Phase 2 — runtime codecs, fixtures, fuzz/golden tests
- [ ] Phase 3 — generator deterministic IDs
- [ ] Phase 4 — templates and generated code
- [ ] Phase 5 — CLI and annotations
- [ ] Phase 6 — documentation
- [ ] Phase 7 — full verification

---

## 0. Goal in one paragraph

Replace `type Type uint` in the root `binco` package with `type Type []byte`. A type identifier becomes a digest of the type's canonical identity (`package import path + "." + type name`), computed with `github.com/malivvan/xxhash`. Default to a 64-bit digest; allow 32-, 128- and 256-bit digests selected by the generator API (`gen.GeneratorConfig.TypeHash`) or by a package-level `//binco:typehash=` annotation. On the wire, write the digest as a `varint.PositiveInt` length followed by that many bytes. The generator must fail generation with `binco.ErrDuplicateType` when two registered types resolve to the same identifier. Generated type identifiers become `var` declarations (byte slices cannot be `const`). Remove sequential auto-numbering; every id is deterministic unless explicitly overridden.

---

## 1. Decisions that govern the whole change

These are not open questions for the implementer. Follow them unless a later phase says otherwise.

| ID | Decision |
|----|----------|
| D1 | `binco.Type` is exactly `type Type []byte`. `nil` and an empty slice are the same value (`len == 0`). |
| D2 | The canonical identity hashed is `t.PkgPath() + "." + t.Name()`. For `binco.Type` this is exactly `github.com/malivvan/binco.Type`, matching the requested example. For a type in `values` it is `github.com/malivvan/binco/values.Type`. For a generic instance `Pair[int,string]` in `example.com/app` it is `example.com/app.Pair[int,string]` (because `reflect.Type.Name()` includes the type arguments). For a generic argument that is a named type, reflect renders it with its package qualifier: a foreign argument uses its full import path, a same-package argument uses the package name. That reflect rendering is part of the identity; a package rename changes the id. |
| D3 | The hash input is exactly that identity string, one value, no extra separator. Do not hash the package path and the name as two values; the dot is part of the contract. |
| D4 | Hash widths: 32, 64, 128, 256 bits via `xxhash.Sum32`, `xxhash.Sum64`, `xxhash.Sum128`, `xxhash.Sum256`. 64-bit is the default (zero value of the generator config). |
| D5 | Wire format: `varint.PositiveInt(len(id))` followed by `len(id)` bytes. The length is canonical LEB128 (existing `PositiveInt` rules apply). |
| D6 | `values.TypeID` rejects a zero-length identifier on encode (`Marshal`/`Size` panic with `binco.ErrOverflow`) and on decode (returns `binco.ErrOverflow`). `values.OptionalTypeID` maps a zero-length identifier to/from `nil`, encoded as the single byte `0x00`; that is the nil-interface marker. |
| D7 | Maximum identifier size is `binco.MaxTypeIDSize = 32` bytes (the 256-bit digest). Longer identifiers are rejected on both encode (`ErrTooLargeLength`) and decode (`ErrTooLargeLength`). |
| D8 | Decoding copies the identifier out of the input buffer; `Skip` never allocates on the buffer side and never reads the body on the stream side beyond `DiscardFixed`. |
| D9 | Collision detection is part of `Generator.resolveTypes`, which both `Generate` and `TypeRegistry` call. Two registered types that resolve to the same byte string fail with an error wrapping `binco.ErrDuplicateType`, naming both canonical identities and the identifier. |
| D10 | Sequential auto-numbering is removed. `next`, `explicit`, and the "mix pinned and automatic ids" error are deleted. Explicit overrides in `GeneratorConfig.Types` and computed ids may coexist. |
| D11 | `GeneratorConfig.Types` stays as `map[reflect.Type]binco.Type` but becomes an override map, not a requirement. Values must be 1..`MaxTypeIDSize` bytes. An explicit id does not have to match the configured hash width. |
| D12 | Generated `<Type>Type` identifiers are `var` declarations with `binco.Type{...}` literals, documented as read-only. `values.NewTypedSerializer`, `TypeID()`, and the error constructors/accessors copy the slice at API boundaries. Direct references from package-level initializers are safe because Go initializes referenced variables first. |
| D13 | `xxhash` is imported **only by `gen`** (and by tests). The runtime packages `binco`, `varint`, `scalar`, `values`, `stream` must remain free of it. |
| D14 | The change is a breaking API and stream-format change. HEAD is tagged `v1.0.4`, so either (a) release it as a new major version (`/v2` module path) or (b) the maintainer explicitly accepts breaking v1. **This plan assumes the module path stays `github.com/malivvan/binco`**, matching the requested identity example. See §15 for the v2 variant. |

---

## 2. Canonical identity, hash, and wire examples

### 2.1 Identity function (must be exact)

Add to `gen/typeid.go`:

```go
// TypeIdentity returns the canonical string the generator hashes into a type
// identifier: the package import path, a dot, and the type name.
//
// For a type in package github.com/malivvan/binco named Type the result is
// "github.com/malivvan/binco.Type". Type arguments are included in Name by
// reflect, so a generic instance becomes "example.com/app.Pair[int,string]".
// A named generic argument carries a qualifier: a foreign argument uses its
// full import path, a same-package argument uses the package name. That
// rendering is part of the identity; renaming the package changes the id.
//
// TypeIdentity is deliberately different from TypeCompleteName:
// TypeCompleteName includes the package name a second time and is used for
// generated template names.
func TypeIdentity(t reflect.Type) (string, error) {
	if t == nil {
		return "", fmt.Errorf("gen: nil type has no identity")
	}
	name := t.Name()
	if name == "" {
		return "", fmt.Errorf("gen: type %v has no name", t)
	}
	if pkg := t.PkgPath(); pkg != "" {
		return pkg + "." + name, nil
	}
	return name, nil
}
```

Do **not** use `TypeCompleteName` for the hash. Its output for `binco.Type` is `github.com/malivvan/binco/binco.Type` (package name duplicated), which does not match the requested identity.

### 2.2 Golden hash vectors (pin these in tests)

Exact expected values for a neutral identity, computed with xxhash v1.2.1:

```text
identity: example.com/app.Foo
XXH32                    1f82dd8a
XXH3-64                  e3759a5bb3baf793
XXH3-128                 57f566c50e61b920e7575967224a68ee
HighwayHash-256          0e8f4f451de831cfee3f9354d8fb932dd4e1d20a952e6d5f2390fc4ee0787aec
```

These belong in `gen/typeid_test.go`. They make an accidental hash change fail loudly. If the module path is later changed to `/v2`, these neutral vectors stay valid; only identities containing the module path change.

Keep `github.com/malivvan/xxhash` pinned at `v1.2.1`. Do not upgrade it casually: the digest is part of the stream format, and an upgrade must re-run these vectors and be treated as a deliberate format change. Do not add a seed; the unseeded digest is the contract.

### 2.3 Wire examples

For a 64-bit identifier `e3759a5bb3baf793`:

```text
values.TypeID                  -> [0x08 0xe3 0x75 0x9a 0x5b 0xb3 0xba 0xf7 0x93]
values.OptionalTypeID(nil)     -> [0x00]
```

For a 32-bit identifier `1f82dd8a`:

```text
values.TypeID                  -> [0x04 0x1f 0x82 0xdd 0x8a]
```

A 1-byte explicit identifier `{0x07}`:

```text
values.TypeID                  -> [0x01 0x07]
```

A decoded identifier of length 0 is invalid for `TypeID`; for `OptionalTypeID` it is `nil`.

### 2.4 Collision rule

`resolveTypes` keeps `map[string]seenID` keyed by `string(id)` (binary-safe; do not use `.Hex()` as the key):

```go
type seenID struct {
	name     string
	identity string
}
```

On a duplicate:

```go
return nil, fmt.Errorf("%w: %s (%s) and %s (%s) share identifier %s",
	binco.ErrDuplicateType,
	other.name, other.identity,
	e.FullName, e.Identity,
	id.String())
```

This covers computed-vs-computed, computed-vs-explicit, and explicit-vs-explicit collisions. `Generate` wraps the result with `gen.ErrCodeGenFailed`, so `errors.Is(err, binco.ErrDuplicateType)` still matches.

A true 64-bit hash collision cannot be forced in a test. Test the detection with:

1. two explicit `Types` values that are equal;
2. one explicit id set to the computed hash of a different type (explicit-vs-computed);
3. a unit test of `resolveTypes` with two manual `typeEntry` values sharing an identity (computed-vs-computed path, deterministic because the identity is the same).

### 2.5 Explicit overrides

- Generator API: `gen.GeneratorConfig.Types map[reflect.Type]binco.Type`.
- CLI annotation: `//binco:typeid=<hex>` on a type declaration. Accept an optional `0x`/`0X` prefix, require an even number of hex digits, require 1..32 bytes.
- Explicit ids may coexist with computed ids. Do not reject the mix.
- Explicit ids do not need to match the configured hash width; the length prefix makes mixed widths decodable.
- Reject `typeid` on interface declarations, versioned declarations, and generic declarations with `instances=`; those are ambiguous. Users can pin the individual implementation/version types instead.

---

## 3. Dependency and module changes

### 3.1 `go.mod` / `go.sum`

The user already added:

```text
require github.com/malivvan/xxhash v1.2.1
```

After `gen/typeid.go` imports it, run:

```bash
go mod tidy
```

`go.mod` must show a direct require (no `// indirect`). `go.sum` must be committed. Do not add any other dependency. Do not create `vendor/`.

### 3.2 Project rule change (required)

`AGENTS.md` and `README.md` currently say "No third-party dependencies; no go.sum, no vendor". That is no longer true. Replace the rule with:

- One third-party module: `github.com/malivvan/xxhash`.
- Only `gen` (and `gen`'s tests) imports it. The runtime packages stay stdlib-only.
- No `vendor/` directory.
- `go.sum` is committed and must stay tidy.

Update `Makefile` `deps-check` accordingly:

```make
# The module has exactly one third-party dependency (xxhash, used only by gen).
# There is no vendor directory. The runtime packages must stay stdlib-only.
deps-check:
	@$(GO) mod verify
	@$(GO) mod tidy -diff >/dev/null 2>&1 || { \
		echo "go.mod/go.sum are not tidy; run go mod tidy"; exit 1; }
	@test ! -d vendor || { echo "vendor/ must not exist"; exit 1; }
	@if $(GO) list -deps . ./varint ./scalar ./values ./stream/... \
		| grep -qx 'github.com/malivvan/xxhash'; then \
		echo "the runtime packages must not import xxhash"; exit 1; \
	fi
```

`make offline` still works when the module cache is populated. Update the release checklist to run `go mod download` before `make offline`.

### 3.3 CI

In every `actions/setup-go` step in `.github/workflows/ci.yml`, change:

```yaml
cache-dependency-path: go.mod
```

to:

```yaml
cache-dependency-path: |
  go.mod
  go.sum
```

Use one key with the block scalar; do not repeat the YAML key.

Add a step to the `Test` job:

```yaml
- name: Check module files
  run: make deps-check
```

The module path stays `github.com/malivvan/binco` under the default assumption, so the release job's module check at `.github/workflows/ci.yml` (search for `go.mod declares module`) does not change. See §15 if you choose `/v2`.

### 3.4 Read-only CLI caveat (important)

`cmd/program.go` runs the temporary generator with `go run -mod=readonly` for `-dry-run` and `-check`. The generator imports `binco/gen`, which now imports `xxhash`. A user module whose `go.sum` has never seen `xxhash` will fail with "missing go.sum entry" even though the CLI promises not to write `go.mod`/`go.sum`.

Do **not** switch to `-mod=mod` (that would write files). Instead:

1. Keep `-mod=readonly`.
2. In `runProgram`, when `readOnly` is true and stderr contains `missing go.sum entry` or `updates to go.mod needed`, wrap the error with a hint:
   `run "go mod tidy" once to add github.com/malivvan/xxhash to the module's go.sum, then retry`.
3. Document the caveat in README §7.11 and the troubleshooting table.
4. Add a CLI test asserting the hint is present for a fresh module without `go.sum` (optional but recommended).

---

## 4. Phase 1 — Core `binco.Type`

### 4.1 Files

- Create `type.go` in the repository root (the project's file-name convention: `blobs.go`, `pointer.go`, etc. describe a concern).
- Remove `type Type uint` from `codec.go`.
- Update `binco.go` (errors and package docs).
- Update `pointer_test.go` (`TestTypeUnderlyingIsUint`).
- Add root tests in `type_test.go`.

### 4.2 `type.go`

Implement exactly this surface (doc comments are part of the deliverable):

```go
package binco

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"strings"
)

// MaxTypeIDSize is the widest type identifier the codecs accept.
//
// The generator emits 4 (XXH32), 8 (XXH3-64), 16 (XXH3-128) or 32
// (HighwayHash-256) byte identifiers. Widening this constant is a
// stream-format change.
const MaxTypeIDSize = 32

// Type identifies the type of a payload.
//
// It is the digest of the type's canonical identity, written as a
// length-prefixed byte string in front of the data. The zero value (nil or an
// empty slice) is reserved for a nil interface value and is not a valid
// identifier for values.TypeID.
//
// A Type is a byte slice, so it is not comparable with == and cannot be a map
// key. Use Equal, and key maps by Hex() or string(t) when one is needed. Treat
// a Type returned by an API as read-only; constructors and accessors copy.
type Type []byte

// NewType returns a copy of b as a Type.
func NewType(b []byte) Type {
	if len(b) == 0 {
		return nil
	}
	return append(Type(nil), b...)
}

// TypeFromHex parses a hexadecimal type identifier. It accepts an optional 0x
// or 0X prefix, requires an even number of digits and at least one byte, and
// rejects identifiers longer than MaxTypeIDSize.
func TypeFromHex(s string) (Type, error) {
	s = strings.TrimPrefix(s, "0x")
	s = strings.TrimPrefix(s, "0X")
	if s == "" {
		return nil, fmt.Errorf("%w: empty type identifier", ErrWrongFormat)
	}
	if len(s)%2 != 0 {
		return nil, fmt.Errorf("%w: type identifier %q has an odd number of hex digits", ErrWrongFormat, s)
	}
	b, err := hex.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrWrongFormat, err)
	}
	if len(b) > MaxTypeIDSize {
		return nil, fmt.Errorf("%w: type identifier is %d bytes, maximum is %d",
			ErrTooLargeLength, len(b), MaxTypeIDSize)
	}
	return Type(b), nil
}

// MustTypeFromHex is TypeFromHex, panicking on error.
func MustTypeFromHex(s string) Type {
	t, err := TypeFromHex(s)
	if err != nil {
		panic(err)
	}
	return t
}

// Clone returns a copy of t, or nil when t is empty.
func (t Type) Clone() Type { return NewType(t) }

// Equal reports whether t and u hold the same identifier bytes.
func (t Type) Equal(u Type) bool { return bytes.Equal(t, u) }

// IsZero reports whether t is the reserved empty identifier.
func (t Type) IsZero() bool { return len(t) == 0 }

// Hex returns the lowercase hexadecimal spelling of t, without a prefix.
func (t Type) Hex() string { return hex.EncodeToString(t) }

// String returns "0x" followed by Hex, or "<nil>" for the reserved empty
// identifier.
func (t Type) String() string {
	if len(t) == 0 {
		return "<nil>"
	}
	return "0x" + t.Hex()
}

// GoLiteral returns a Go expression of type binco.Type holding t, such as
// "binco.Type{0x01, 0x02}". The generator uses it for generated identifiers.
func (t Type) GoLiteral() string {
	if len(t) == 0 {
		return "binco.Type(nil)"
	}
	var b strings.Builder
	b.WriteString("binco.Type{")
	for i, c := range t {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "0x%02x", c)
	}
	b.WriteString("}")
	return b.String()
}
```

### 4.3 Errors in `binco.go`

- Update the `ErrDuplicateType` doc: "reports two types that resolve to the same type identifier, or two declarations that would receive the same generated name."
- `UnexpectedTypeError`:
  - store `Type`;
  - `NewUnexpectedTypeError` stores `typ.Clone()`;
  - `TypeID()` returns `e.typ.Clone()`;
  - `Error()` uses `%s` and `e.typ.String()`.
- `WrongTypeError`:
  - `NewWrongTypeError` clones both;
  - `Expected()` / `Actual()` return clones;
  - `Error()` uses `%s`.
- Package doc: say a type identifier is a byte-string digest, not a positive integer.

The resulting error text must be:

```text
binco: unexpected type 0x07
binco: wrong type, expected 0x01, got 0x02
binco: unexpected type <nil>
```

### 4.4 Root tests

Add `type_test.go` (package `binco_test`):

- `TestTypeFromHex`: accepts `"0x01"`, `"0A0b"`, 32-byte string; rejects empty, odd length, non-hex, 33 bytes.
- `TestNewTypeCopies`: mutate the input slice; `NewType` result unchanged.
- `TestTypeCloneCopies`: mutating clone does not mutate original and vice versa.
- `TestTypeEqualAndZero`: nil equals empty; nil is zero; `{0}` is not zero.
- `TestTypeStringAndLiteral`: `{0x01,0xab}` → `0x01ab`, `binco.Type{0x01, 0xab}`; nil → `<nil>`, `binco.Type(nil)`.
- `TestMustTypeFromHexPanics`: panic value wraps `ErrWrongFormat`/`ErrTooLargeLength`.

Replace `pointer_test.go`'s `TestTypeUnderlyingIsUint` with:

```go
func TestTypeUnderlyingIsByteSlice(t *testing.T) {
	typ := reflect.TypeFor[binco.Type]()
	if typ.Kind() != reflect.Slice || typ.Elem().Kind() != reflect.Uint8 {
		t.Fatalf("binco.Type = %v, want []byte", typ)
	}
	var zero binco.Type
	if !zero.IsZero() || zero != nil {
		t.Fatalf("zero Type = %v", zero)
	}
}
```

### 4.5 Verify

```bash
gofmt -l .
go test . -run 'TestType|TestMustType|TestTypeUnderlying'
go vet .
```

At this point the rest of the repository will not compile; that is expected. Do not run `./...` yet. Continue.

---

## 5. Phase 2 — Runtime codecs (`values`, `stream/values`)

### 5.1 `values/type.go`

Rewrite the file. Keep the exported API names (`TypeID`, `OptionalTypeID`, `TypedSerializer`, `NewTypedSerializer`, `TypeID()`, `UnmarshalData`, `SkipData`). Remove `math`.

```go
func checkTypeIDLength(length int) error {
	switch {
	case length <= 0:
		return binco.ErrOverflow
	case length > binco.MaxTypeIDSize:
		return fmt.Errorf("%w: type identifier is %d bytes, maximum is %d",
			binco.ErrTooLargeLength, length, binco.MaxTypeIDSize)
	}
	return nil
}

func checkTypeID(typ binco.Type) error { return checkTypeIDLength(len(typ)) }
```

`typeIDCodec`:

```go
func (s typeIDCodec) Marshal(typ binco.Type, bs []byte) (n int) {
	if err := checkTypeID(typ); err != nil {
		panic(err)
	}
	n = varint.PositiveInt.Marshal(len(typ), bs)
	binco.CheckWrite(bs, n, len(typ))
	return n + copy(bs[n:], typ)
}

func (s typeIDCodec) Unmarshal(bs []byte) (typ binco.Type, n int, err error) {
	length, n, err := varint.PositiveInt.Unmarshal(bs)
	if err != nil {
		return nil, n, err
	}
	if err = checkTypeIDLength(length); err != nil {
		return nil, n, err
	}
	if err = binco.CheckLength(bs, n, length); err != nil {
		return nil, n, err
	}
	typ = make(binco.Type, length)
	copy(typ, bs[n:n+length])
	return typ, n + length, nil
}

func (s typeIDCodec) Size(typ binco.Type) (size int) {
	if err := checkTypeID(typ); err != nil {
		panic(err)
	}
	return varint.PositiveInt.Size(len(typ)) + len(typ)
}

func (s typeIDCodec) Skip(bs []byte) (n int, err error) {
	length, n, err := varint.PositiveInt.Unmarshal(bs)
	if err != nil {
		return n, err
	}
	if err = checkTypeIDLength(length); err != nil {
		return n, err
	}
	if err = binco.CheckLength(bs, n, length); err != nil {
		return n, err
	}
	return n + length, nil
}
```

`optionalTypeIDCodec`:

```go
func (s optionalTypeIDCodec) Marshal(typ binco.Type, bs []byte) (n int) {
	if len(typ) == 0 {
		return varint.PositiveInt.Marshal(0, bs)
	}
	return TypeID.Marshal(typ, bs)
}

func (s optionalTypeIDCodec) Unmarshal(bs []byte) (typ binco.Type, n int, err error) {
	length, n, err := varint.PositiveInt.Unmarshal(bs)
	if err != nil {
		return nil, n, err
	}
	if length == 0 {
		return nil, n, nil
	}
	if err = checkTypeIDLength(length); err != nil {
		return nil, n, err
	}
	if err = binco.CheckLength(bs, n, length); err != nil {
		return nil, n, err
	}
	typ = make(binco.Type, length)
	copy(typ, bs[n:n+length])
	return typ, n + length, nil
}

func (s optionalTypeIDCodec) Size(typ binco.Type) (size int) {
	if len(typ) == 0 {
		return varint.PositiveInt.Size(0)
	}
	return TypeID.Size(typ)
}

func (s optionalTypeIDCodec) Skip(bs []byte) (n int, err error) {
	length, n, err := varint.PositiveInt.Unmarshal(bs)
	if err != nil {
		return n, err
	}
	if length == 0 {
		return n, nil
	}
	if err = checkTypeIDLength(length); err != nil {
		return n, err
	}
	if err = binco.CheckLength(bs, n, length); err != nil {
		return n, err
	}
	return n + length, nil
}
```

`TypedSerializer`:

```go
func NewTypedSerializer[T any](typ binco.Type, serializer binco.Serializer[T]) TypedSerializer[T] {
	return TypedSerializer[T]{typ: typ.Clone(), serializer: serializer}
}

func (d TypedSerializer[T]) TypeID() binco.Type { return d.typ.Clone() }

// in Unmarshal and Skip:
if !typ.Equal(d.typ) {
	err = binco.NewWrongTypeError(d.typ, typ)
	return
}
```

Update doc comments: identifiers are byte strings; zero-length is the nil marker for `OptionalTypeID`; `TypeID` rejects it.

### 5.2 `stream/values/type.go`

Mirror the same rules with the stream API. Use `stream/varint.PositiveInt`, `stream.ReadFixed`, `stream.DiscardFixed`.

```go
func (s typeIDCodec) Marshal(typ binco.Type, w stream.Writer) (n int, err error) {
	if err = checkTypeID(typ); err != nil {
		return 0, err
	}
	n, err = varint.PositiveInt.Marshal(len(typ), w)
	if err != nil {
		return n, err
	}
	var n1 int
	n1, err = w.Write(typ)
	return n + n1, err
}

func (s typeIDCodec) Unmarshal(r stream.Reader) (typ binco.Type, n int, err error) {
	length, n, err := varint.PositiveInt.Unmarshal(r)
	if err != nil {
		return nil, n, err
	}
	if err = checkTypeIDLength(length); err != nil {
		return nil, n, err
	}
	var body []byte
	var n1 int
	body, n1, err = stream.ReadFixed(r, length)
	n += n1
	if err != nil {
		return nil, n, err
	}
	return binco.Type(body), n, nil
}

func (s typeIDCodec) Size(typ binco.Type) (size int) {
	if err := checkTypeID(typ); err != nil {
		panic(err)
	}
	return varint.PositiveInt.Size(len(typ)) + len(typ)
}

func (s typeIDCodec) Skip(r stream.Reader) (n int, err error) {
	length, n, err := varint.PositiveInt.Unmarshal(r)
	if err != nil {
		return n, err
	}
	if err = checkTypeIDLength(length); err != nil {
		return n, err
	}
	var n1 int
	n1, err = stream.DiscardFixed(r, length)
	return n + n1, err
}
```

`OptionalTypeID`:
- `Marshal(nil)` writes `PositiveInt.Marshal(0)`.
- `Unmarshal` returns `nil, n, nil` for length 0.
- `Skip` returns `n, nil` for length 0.
- `Size(nil)` is `PositiveInt.Size(0)` == 1.

`TypedSerializer` mirrors the buffer version; `NewTypedSerializer` clones, `TypeID()` clones, comparisons use `.Equal`.

Remove the `math` import and all `MaxInt64`/host-int checks. They are obsolete: identifiers are byte strings, not host integers.

### 5.3 Test migration — `values/type_test.go`

Rewrite the type-specific tests. Use:

```go
var typeidTyp = binco.Type{0x07}
var typeidOther = binco.Type{0x08}
```

Required cases:

- `TestTypeSerializerRejectsEmptyIdentifiers`: `Marshal(nil, ...)` and `Size(nil)` panic `ErrOverflow`.
- `TestTypeSerializerRejectsBadInput`:
  - `Unmarshal(nil)` → `ErrTruncated`;
  - `Unmarshal([]byte{0})` → `ErrOverflow`;
  - `Unmarshal([]byte{0x21})` (33) → `ErrTooLargeLength`;
  - `Unmarshal([]byte{0x80, 0x00})` → `ErrNonCanonical`;
  - `Unmarshal([]byte{0x04, 0x01, 0x02})` → `ErrTruncated`;
  - `Skip` agrees on every case.
- `TestTypeSerializerMarshalPanicsOnShortBuffer`: `Marshal(typeidTyp, make([]byte, Size-1))` panics `ErrBufferTooSmall`.
- `TestTypeSerializerRejectsOversizedIdentifier`: 33-byte id on Marshal/Size panics `ErrTooLargeLength`.
- `TestOptionalTypeSerializerNilMarker`:
  - `Encode(OptionalTypeID, nil)` is `[0]`;
  - `Size(nil) == 1`;
  - `Unmarshal([0])` returns nil, n=1;
  - `Skip([0])` returns 1.
- `TestOptionalTypeSerializerMatchesTypeSerializer`: for non-empty ids `{0x01}`, `{0x07}`, `{0x01,0x2c}`, 4/8/16/32-byte ids, optional bytes/size equal `TypeID`.
- `TestOptionalTypeSerializerRejectsBadInput`:
  - `nil` → `ErrTruncated`;
  - `{0x80,0x00}` → `ErrNonCanonical`;
  - `{0x21}` → `ErrTooLargeLength`;
  - `{0x04,0x01,0x02}` → `ErrTruncated`;
  - `Skip` agrees.
  - Delete the `strconv.IntSize == 32` branch; identifiers are width-independent now.
- `TestTypeSerializerCopiesOnDecode`: mutate the input after `Unmarshal`, decoded value unchanged.
- `TestNewTypedSerializerCopies`: mutate the id passed to `NewTypedSerializer`, serializer still matches the original.
- `TestTypedSerializerTypeIDReturnsCopy`: mutate the id returned by `TypeID()`, serializer still matches.
- `TestSerializer`:
  - id `{0x07}` + `varint.Int(300)` encodes as `[1, 7, 216, 4]`;
  - `UnmarshalData` starts at `bs[2:]`;
  - `SkipData` consumes 2.
- `TestWrongType`: encode with `{0x08}`, decode with `{0x07}`; `WrongTypeError` expected/actual compare with `.Equal`; `n == 2`.
- `TestTypeSerializer`: round-trip ids of 1, 2, 4, 8, 16, 32 bytes; `Size` equals bytes written; `Skip` agrees.

### 5.4 Test migration — `stream/values/type_test.go`

Mirror §5.3 with the stream API. Required specifics:

- Empty stream → `io.EOF` from `TypeID.Unmarshal`/`Skip`.
- `{0x04, 0x01}` (declared length 4, only 1 byte) → `io.ErrUnexpectedEOF`.
- `OptionalTypeID.Unmarshal` of `[0]` → nil, n=1.
- Oversized length returns `ErrTooLargeLength` without consuming a body.
- `TestSerializer` expected bytes: `[1, 7, 216, 4]` for `{0x07}` + `svarint.Int(300)`; `UnmarshalData(bs[2:])`.
- `TestWrongType` expected/actual `.Equal`; `n == 2`.
- Failing writer tests still pass through the write error from `TypeID.Marshal` (the length write may fail first; assert the same error).

### 5.5 Fuzz targets

`values/fuzz_test.go`:

- `FuzzType`:
  - seeds: `{}`, `{0}`, `{1}`, `{1,0}`, `{4,1,2,3,4}`, `{8,1,2,3,4,5,6,7,8}`, `{0x20}` + 32 bytes, `{0x21}`, `{0x04,1,2}`, `{0x80,0x00}`;
  - for `TypeID`, when `err == nil`: `len(typ) != 0`, `len(typ) <= binco.MaxTypeIDSize`, `Skip` agreement, `Size`/`Marshal` round trip with `bytes.Equal`;
  - for `OptionalTypeID`, zero length is allowed and maps to nil;
  - no panic and no allocation above `MaxTypeIDSize`.
- `FuzzTyped`: `values.NewTypedSerializer[binco.Type](binco.Type{0x07}, values.TypeID)`.

`stream/values/fuzz_test.go`: mirror the same properties with `stream.NewReader`; seeds include a truncated id and an oversized length.

### 5.6 Safety and golden tests

`stream/safety_test.go`:

- `typed := svalues.NewTypedSerializer(binco.Type{0x07}, svarint.Int32)`.
- Optional nil case uses `nil`, not `binco.Type(0)`.
- The existing allocation test must cover the type-id codec: a nine-byte payload declaring `MaxInt64` length must return `ErrTooLargeLength` immediately and allocate less than 8 MiB.
- Add a `typeid` row/case if the table does not already have one.

`stream/golden_test.go`:

- Define `goldenTypeID = binco.MustTypeFromHex("e3759a5bb3baf793")`.
- Replace the two `typeid` rows with:
  - optional nil (`nil` on both sides);
  - optional `goldenTypeID`;
  - plain `values.TypeID` with `goldenTypeID` (new row, to pin the buffer/stream parity and the 8-byte width).
- `decodeBuffer`/`decodeStream` use `reflect.DeepEqual`, so slices compare correctly.

`stream/stream_test.go`:

- `svalues.NewTypedSerializer(binco.Type{0x07}, ...)`.
- `TestTyped`: bytes start with `[1, 7]`; foreign id `{0x08}`; expected/actual `.Equal`.
- `TestGoldenVectorsCrossTheImplementations` typed parity uses `binco.Type{0x07}` on both sides.

### 5.7 Root `codec_test.go` and `pointer_test.go`

`codec_test.go`:

```go
type marshallerTyped struct{ typ binco.Type }

func (m marshallerTyped) MarshalTypedBinco(bs []byte) (n int) {
	n = varint.PositiveInt.Marshal(len(m.typ), bs)
	return n + copy(bs[n:], m.typ)
}
func (m marshallerTyped) SizeTypedBinco() (size int) {
	return varint.PositiveInt.Size(len(m.typ)) + len(m.typ)
}
```

`TestMarshal`: `marshallerTyped{typ: binco.Type{0x03}}` produces `[1, 3]`.

`TestErrors`:

```go
unexpected := binco.NewUnexpectedTypeError(binco.Type{0x07})
// expected text: "binco: unexpected type 0x07"
wrong := binco.NewWrongTypeError(binco.Type{0x01}, binco.Type{0x02})
// expected text: "binco: wrong type, expected 0x01, got 0x02"
```

`pointer_test.go`: see §4.4.

### 5.8 Fixtures: `gen/test/model.go`

- `const SelfSerializedType binco.Type = 42` → `var SelfSerializedType = binco.Type{0x2a}`.
- `const StreamSelfSerializedType binco.Type = 43` → `var StreamSelfSerializedType = binco.Type{0x2b}`.
- `MarshalTypedBinco` → `values.TypeID.Marshal(SelfSerializedType, bs)` followed by the payload; `SizeTypedBinco` → `values.TypeID.Size(SelfSerializedType) + s.SizeBinco()`.
- Stream version → `svalues.TypeID.Marshal(StreamSelfSerializedType, w)` and `svalues.TypeID.Size(...)`.
- Add imports for `values` and `svalues` (or implement length+copy manually; prefer the real codec).

`gen/test/model_test.go` only checks counts/sizes; it should continue to pass.

### 5.9 Verify

```bash
gofmt -w values/type.go stream/values/type.go values/*_test.go stream/values/*_test.go codec_test.go pointer_test.go gen/test/model.go
go test . ./values ./stream/values ./stream ./gen/test -run 'Type|Typed|Safety|Golden' -short
go vet . ./values ./stream/values ./stream ./gen/test
```

Do **not** run `./...` yet: the generator and CLI still fail to compile until Phase 3/4. Keep the test command package-scoped.

---

## 6. Phase 3 — Generator: deterministic IDs

### 6.1 New file `gen/typeid.go`

```go
package gen

import (
	"fmt"
	"reflect"
	"strconv"

	"github.com/malivvan/binco"
	"github.com/malivvan/xxhash"
)

// TypeHash selects the digest used to derive a type identifier.
//
// The zero value is TypeHashDefault, which is the 64-bit XXH3 digest. The
// width is a generator-wide setting; changing it changes every generated
// identifier and is a stream-format change.
type TypeHash int

const (
	// TypeHashDefault selects the 64-bit digest (same as TypeHash64).
	TypeHashDefault TypeHash = iota
	// TypeHash32 selects the 32-bit XXH32 digest.
	TypeHash32
	// TypeHash64 selects the 64-bit XXH3 digest.
	TypeHash64
	// TypeHash128 selects the 128-bit XXH3 digest.
	TypeHash128
	// TypeHash256 selects the 256-bit HighwayHash digest.
	TypeHash256
)

// Bits returns 32, 64, 128 or 256. It returns 0 for an undefined value.
func (h TypeHash) Bits() int {
	switch h {
	case TypeHashDefault, TypeHash64:
		return 64
	case TypeHash32:
		return 32
	case TypeHash128:
		return 128
	case TypeHash256:
		return 256
	default:
		return 0
	}
}

// Size returns the digest size in bytes, or 0 for an undefined value.
func (h TypeHash) Size() int {
	if bits := h.Bits(); bits > 0 {
		return bits / 8
	}
	return 0
}

// Valid reports whether h is a defined width.
func (h TypeHash) Valid() bool { return h.Bits() != 0 }

// String returns the width in bits ("32", "64", "128", "256"), or "0" for an
// undefined value.
func (h TypeHash) String() string { return strconv.Itoa(h.Bits()) }

// Sum returns the digest of identity as a type identifier.
//
// identity is the canonical string from TypeIdentity. Sum panics with
// ErrInvalidTypeHash when h is not a defined width; GeneratorConfig.Validate
// rejects that case before generation.
func (h TypeHash) Sum(identity string) binco.Type {
	switch h {
	case TypeHashDefault, TypeHash64:
		return binco.Type(xxhash.Sum64(identity))
	case TypeHash32:
		return binco.Type(xxhash.Sum32(identity))
	case TypeHash128:
		return binco.Type(xxhash.Sum128(identity))
	case TypeHash256:
		return binco.Type(xxhash.Sum256(identity))
	default:
		panic(NewInvalidTypeHashError(h))
	}
}

// ParseTypeHash parses a CLI/directive spelling: "32", "64", "128" or "256".
func ParseTypeHash(s string) (TypeHash, error) {
	switch s {
	case "32":
		return TypeHash32, nil
	case "64":
		return TypeHash64, nil
	case "128":
		return TypeHash128, nil
	case "256":
		return TypeHash256, nil
	default:
		return TypeHashDefault, fmt.Errorf("%w: %q; use 32, 64, 128 or 256", ErrInvalidTypeHash, s)
	}
}

// TypeIdentity returns the canonical string hashed into a type identifier:
// package import path, a dot, and the type name.
func TypeIdentity(t reflect.Type) (string, error) { /* see §2.1 */ }

// TypeIDFor returns the identifier of t under h.
func TypeIDFor(t reflect.Type, h TypeHash) (binco.Type, error) {
	if !h.Valid() {
		return nil, NewInvalidTypeHashError(h)
	}
	identity, err := TypeIdentity(t)
	if err != nil {
		return nil, err
	}
	return h.Sum(identity), nil
}
```

Add to `gen/errors.go`:

```go
// ErrInvalidTypeHash reports a TypeHash value the generator does not define.
var ErrInvalidTypeHash = errors.New("gen: invalid type hash")

// NewInvalidTypeHashError reports an undefined TypeHash.
func NewInvalidTypeHashError(v TypeHash) error {
	return fmt.Errorf("%w: %d; use gen.TypeHash32, TypeHash64, TypeHash128 or TypeHash256",
		ErrInvalidTypeHash, int(v))
}
```

### 6.2 `gen/config.go`

Add to `GeneratorConfig`:

```go
// TypeHash selects the digest of the generated type identifiers. The zero
// value selects the 64-bit XXH3 digest. Changing it changes every generated
// identifier.
TypeHash TypeHash
```

Update the `Types` doc:

```go
// Types overrides the identifier of a type that is registered as a versioned
// type or as an interface implementation. An entry is optional: every type
// without one gets the digest of its canonical identity. Values must be 1 to
// binco.MaxTypeIDSize bytes and are not required to match TypeHash.Size.
Types map[reflect.Type]binco.Type
```

In `normalize()`:

```go
if !o.TypeHash.Valid() {
	return o, NewInvalidTypeHashError(o.TypeHash)
}
for t, id := range o.Types {
	if IsAny(t) {
		return o, NewUnsupportedTypeTypeError(t)
	}
	if len(id) == 0 {
		return o, binco.ErrOverflow
	}
	if len(id) > binco.MaxTypeIDSize {
		return o, fmt.Errorf("%w: identifier of %v is %d bytes, maximum is %d",
			binco.ErrTooLargeLength, t, len(id), binco.MaxTypeIDSize)
	}
}
```

`NewGeneratorConfig` leaves `TypeHash` at zero.

### 6.3 `gen/gen.go`

#### `typeEntry`

```go
type typeEntry struct {
	Name     string
	FullName FullName
	Identity string // canonical string hashed by TypeHash.Sum
}
```

`entryFor`:

```go
func (g *Generator) entryFor(t reflect.Type) (entry typeEntry, err error) {
	identity, err := TypeIdentity(t)
	if err != nil {
		return typeEntry{}, err
	}
	cname, err := TypeCompleteName(t)
	if err != nil {
		return typeEntry{}, err
	}
	fullName, err := g.converter.ConvertToFullName(cname)
	if err != nil {
		return typeEntry{}, err
	}
	return typeEntry{
		Name:     t.Name(),
		FullName: fullName,
		Identity: identity,
	}, nil
}
```

#### `resolveTypes`

Replace the whole body with:

```go
func (g *Generator) resolveTypes() ([][]typeValue, error) {
	seenNames := map[string]string{}
	type seenID struct{ name, identity string }
	seenIDs := map[string]seenID{}

	allGroups := g.typeGroups
	if len(g.typedTypes) > 0 {
		allGroups = make([][]typeEntry, 0, len(g.typeGroups)+len(g.typedOrder))
		allGroups = append(allGroups, g.typeGroups...)
		for _, name := range g.typedOrder {
			if entry, ok := g.typedTypes[name]; ok {
				allGroups = append(allGroups, []typeEntry{entry})
			}
		}
	}

	groups := make([][]typeValue, 0, len(allGroups))
	resolved := make(map[string]binco.Type, len(g.typeIDs))
	for _, group := range allGroups {
		values := make([]typeValue, 0, len(group))
		for _, e := range group {
			if other, dup := seenNames[e.Name]; dup {
				return nil, fmt.Errorf("%w: %s and %s would both declare %sType",
					binco.ErrDuplicateType, other, e.FullName, e.Name)
			}
			seenNames[e.Name] = string(e.FullName)

			id, pinned := g.typeIDs[string(e.FullName)]
			if !pinned {
				if e.Identity == "" {
					return nil, fmt.Errorf("%w: %s has no type identity", binco.ErrDuplicateType, e.FullName)
				}
				id = g.opts.TypeHash.Sum(e.Identity)
				if got, want := len(id), g.opts.TypeHash.Size(); got != want {
					return nil, fmt.Errorf("%w: %s hashed to %d bytes, want %d",
						binco.ErrDuplicateType, e.FullName, got, want)
				}
			}
			if len(id) == 0 {
				return nil, fmt.Errorf("%w: %s has an empty identifier", binco.ErrDuplicateType, e.FullName)
			}
			if len(id) > binco.MaxTypeIDSize {
				return nil, fmt.Errorf("%w: %s has a %d-byte identifier, maximum is %d",
					binco.ErrDuplicateType, e.FullName, len(id), binco.MaxTypeIDSize)
			}

			key := string(id)
			if other, dup := seenIDs[key]; dup {
				return nil, fmt.Errorf("%w: %s (%s) and %s (%s) share identifier %s",
					binco.ErrDuplicateType,
					other.name, other.identity,
					e.FullName, e.Identity,
					id.String())
			}
			seenIDs[key] = seenID{name: string(e.FullName), identity: e.Identity}

			id = id.Clone()
			resolved[string(e.FullName)] = id
			values = append(values, typeValue{Name: e.Name, ID: id})
		}
		groups = append(groups, values)
	}
	g.resolvedTypes = resolved
	return groups, nil
}
```

Delete the `explicit`, `next`, and `binco.Type(next)` code. `binco.ErrDuplicateType` remains the sentinel for every collision and validation failure in this function.

#### `TypeRegistry`

Clone every value:

```go
out := make(map[string]binco.Type, len(g.resolvedTypes))
for name, id := range g.resolvedTypes {
	out[name] = id.Clone()
}
```

#### `typeIDsFor`

```go
typeIDs = make(map[string]binco.Type, len(settings.Types))
for t, id := range settings.Types {
	if len(id) == 0 {
		return nil, binco.ErrOverflow
	}
	if len(id) > binco.MaxTypeIDSize {
		return nil, fmt.Errorf("%w: identifier of %v is %d bytes, maximum is %d",
			binco.ErrTooLargeLength, t, len(id), binco.MaxTypeIDSize)
	}
	cname, cerr := TypeCompleteName(t)
	if cerr != nil {
		return nil, cerr
	}
	fullName, ferr := converter.ConvertToFullName(cname)
	if ferr != nil {
		return nil, ferr
	}
	typeIDs[string(fullName)] = id.Clone()
}
```

#### Change `gen/res/type_ids.tmpl` now

The generator's type-id tests inspect the rendered identifier declarations, so change the template in this phase, not later: emit a `var` block with `{{ .ID.GoLiteral }}` (the full template is shown in §7.1). Without this, the type-id tests cannot pass.

#### Docs

Update `gen/gen.go` package doc and the `RegisterVersioned`/`RegisterInterface`/`AddTyped` comments: identifiers are deterministic; pin only to override; collisions fail at `Generate` with `ErrDuplicateType`.

### 6.4 `gen/typeid_test.go` (new)

- `TestTypeHashGoldenVectors`: for identity `"example.com/app.Foo"`, assert the four hex values in §2.2.
- `TestTypeHashSizesAndDefault`: `TypeHashDefault.Size()==8`, `Bits()==64`; 32/128/256 sizes; `Valid` for all defined values; `TypeHash(99).Valid()==false`.
- `TestParseTypeHash`: `"32"`, `"64"`, `"128"`, `"256"`; reject `"48"`, `""`, `"xxh64"`.
- `TestTypeIdentity`:
  - `TypeIdentity(reflect.TypeFor[binco.Type]()) == reflect.TypeFor[binco.Type]().PkgPath()+".Type"`;
  - `TypeIdentity(reflect.TypeFor[testdata.StructImpl]()) == PkgPath+".StructImpl"`;
  - unnamed struct (`reflect.TypeFor[struct{ X int }]()`) returns an error;
  - generic fixture (add `Pair[A, B any]` to `gen/test/model.go`) returns `PkgPath+".Pair[int,string]"`.
- `TestTypeIDFor`: default and each width; length equals `Size`; same type + width is stable across calls.
- `TestInvalidTypeHash`: `TypeHash(99).Sum(...)` panics with `ErrInvalidTypeHash`; `NewGenerator` rejects the same config.

### 6.5 `gen/config_test.go`

- Replace `Types` values: `binco.Type{0x03}` etc.; zero becomes `nil`.
- Add cases:
  - `TypeHash: gen.TypeHash(99)` → error;
  - `Types` with a 33-byte id → `ErrTooLargeLength`;
  - valid config with `TypeHash: gen.TypeHash128` and `Types: {intType: binco.Type{0x03}}`.

### 6.6 `gen/internal_test.go`

- Every manual `typeEntry` literal gains `Identity` (e.g. `Identity: "testdata.SimpleStruct"`).
- `g.typeIDs = map[string]binco.Type{"testdata.SimpleStruct": nil}` in the empty-id test.
- `settings.Types` values become `binco.Type{0x01}`, `{0x02}`.
- `TestResolveTypesRejectsNonPositiveIDs` → `TestResolveTypesRejectsEmptyIDs`.

### 6.7 `gen/type_test.go`

Rewrite around deterministic ids. The exact ids are computed, never hardcoded:

```go
func mustContainTypeVar(t *testing.T, src, name string, id binco.Type) {
	t.Helper()
	re := regexp.MustCompile(`(?m)\b` + regexp.QuoteMeta(name) + `\s*=\s*` + regexp.QuoteMeta(id.GoLiteral()))
	if !re.MatchString(src) {
		t.Fatalf("generated source does not declare %s = %s:\n%s", name, id.GoLiteral(), src)
	}
}
```

Required tests:

- `TestComputedTypeIDs`: register `testdata.SimpleStruct`, add a typed serializer; compute `want, _ := gen.TypeIDFor(reflect.TypeFor[testdata.SimpleStruct](), gen.TypeHashDefault)`; `mustContainTypeVar(t, src, "SimpleStructType", want)`; registry value `.Equal(want)`.
- `TestExplicitTypeIDs`: `Types` with `binco.Type{0x2a}` / `{0x07}`; `mustContainTypeVar` for both; registry `.Equal`.
- `TestExplicitAndComputedIDsCoexist`: set one explicit id and leave the other computed; `Generate` succeeds; both ids appear. This replaces `TestMixedTypeIDModesFail`.
- `TestTypeRegistryIsOrderIndependent`: register the same two types in different orders, with default hashes; `reflect.DeepEqual` registries.
- `TestDuplicateExplicitTypeIDFails`: two explicit `binco.Type{0x05}`; `Generate` returns `ErrDuplicateType` and wraps `ErrCodeGenFailed`.
- `TestExplicitCollidesWithComputedIDFails`: set `StructImpl`'s explicit id to `gen.TypeIDFor(DefinedImpl, default)`; `Generate` returns `ErrDuplicateType`; message contains both identities.
- `TestEmptyTypeIDIsRejected`: `Types` value `nil`; `NewGenerator` error (`ErrOverflow`).
- `TestOversizedTypeIDIsRejected`: 33-byte value; error.
- `TestTypeRegistryClonesValues`: mutate the returned id; call `TypeRegistry` again; value unchanged.
- `TestGenerateTypeIDsAreDeterministic`: call `Generate` twice; bytes equal.
- `TestGeneratedTypeIDsForAllWidths`: for each `TypeHash`, generate and assert the id literal has `Size()*2` hex digits in its `binco.Type{...}` literal (regex/`strings.Count`).
- `TestAddTypedDeclaresType`: computed id via `TypeIDFor`.
- `TestAddTypedDoesNotDuplicateType`: count the `Name\s*=\s*binco.Type\{` regex once.

### 6.8 Other generator tests

- `gen/any_test.go`: expected strings change:
  - `case AnyRecordType:` → `case string(AnyRecordType):`
  - `case AnyNumberType:` → `case string(AnyNumberType):`
  - `return values.OptionalTypeID.Marshal(0, bs)` → `...Marshal(nil, bs)`
  - stream variant `Marshal(0, w)` → `Marshal(nil, w)`
  - `case 0:` → `case "":`
  - Type id assertions use `mustContainTypeVar` with computed ids.
- `gen/gen_test.go`: same changes; `case StructImplType:` → `case string(StructImplType):`; id literals computed.
- `gen/nil_test.go`: `Marshal(nil, ...)`, `case ""`.
- `gen/internal_test.go`: see §6.6.
- Any test that constructs `GeneratorConfig{Types: ...}` with integer literals must use `binco.Type{...}`.

### 6.9 Verify

```bash
gofmt -l .
go test ./gen -run 'Test(TypeID|TypeHash|TypeIdentity|Computed|Explicit|TypeRegistry|Duplicate|Empty|Oversized|Resolve|Config)' -short
go vet ./gen
```

Tests that render interface/versioned dispatchers still use the old `switch typ` / `case 0:` templates until Phase 4. Run the full `go test ./gen -short` after Phase 4; do not try to make those tests pass in Phase 3.

---

## 7. Phase 4 — Templates and generated code

### 7.1 `gen/res/type_ids.tmpl` (changed in Phase 3; verify here)

Byte slices cannot be constants. Emit variables (if you followed §6.3, this is already done):

```gotmpl
{{/* []gen.typeValue */}}
var (
  {{- range . }}
    {{ .Name }}Type = {{ .ID.GoLiteral }}
  {{- end }}
)
```

`gofmt` aligns the `=`. Generated code looks like:

```go
var (
	PersonType = binco.Type{0x37, 0x2f, 0x8a, 0xea, 0xb8, 0x59, 0xcf, 0x47}
)
```

Do not emit `const` and do not emit a function. Direct references from other package-level variables are safe: Go initializes a referenced package-level variable before the variable that references it.

### 7.2 Interface templates

`gen/res/interface_unmarshal.tmpl`:

```gotmpl
switch string(typ) {
	case "":
		// The writer stored a nil interface value.
		return nil, n, nil
{{- range $e := .Impls }}
	case string({{ Serializer.TypeIDVar $e }}):
		{{ $v }}, n1, err = {{ Serializer.TypedSerializerVar $e }}.UnmarshalData({{ $ulp }})
{{- end }}
	default:
		err = binco.NewUnexpectedTypeError(typ)
		return
}
```

`gen/res/interface_skip.tmpl`:

```gotmpl
switch string(typ) {
	case "":
		return n, nil
{{- range $e := .Impls }}
	case string({{ Serializer.TypeIDVar $e }}):
		n1, err = {{ Serializer.TypedSerializerVar $e }}.SkipData({{ $ulp }})
{{- end }}
	default:
		err = binco.NewUnexpectedTypeError(typ)
		return
}
```

`gen/res/versioned_unmarshal.tmpl` and `versioned_skip.tmpl`:

```gotmpl
switch string(typ) {
{{- range $i, $e := .Versions }}
	case string({{ Serializer.TypeIDVar $e }}):
		...
{{- end }}
	default:
		err = binco.NewUnexpectedTypeError(typ)
		return
}
```

Why `switch string(typ)`: an expression switch on a slice does not compile because `case` values are compared with `==`. `string(typ)` is comparable, is cheap, and `case string(FooType)` is a valid non-constant case expression. The empty string is the nil marker.

### 7.3 Nil-interface helper

`gen/templates.go`:

```go
func (f TemplateFns) NilInterfaceMarshal(opts GeneratorConfig) string {
	return "return values.OptionalTypeID.Marshal(nil, " +
		f.MarshalLastParam(true, opts) + ")"
}
```

`NilInterfaceSize()` stays `"1"` (zero-length id = one length byte).

### 7.4 Fixtures and hand-written typed codecs

- `gen/test/model.go`: see §5.8.
- `codec_test.go` `marshallerTyped`: see §5.7.
- Search for any other `Marshal(0` / `TypeID.Marshal(int` / `case 0` in templates or fixtures:

```bash
grep -rn 'OptionalTypeID.Marshal(0\|case 0:\|TypeID.Marshal(int\|SizeTypedBinco.*int(' \
  --include='*.go' --include='*.tmpl' .
```

### 7.5 Generated-code compile test

`gen`'s `TestGeneratedCodeCompilesAndRuns` (skipped by `-short`) must pass. It runs the real `go` tool in a temporary module, so it catches the var/literal/switch changes. Do not weaken it.

Add a focused test in `gen` that generates source for safe, unsafe, stream and `any`/versioned fixtures and asserts the presence of:

- `var (` in the type-id block;
- `binco.Type{` literals;
- `case string(` in dispatchers;
- no `const` declaration with `binco.Type`;
- no `case 0:` / `Marshal(0`.

### 7.6 Verify

```bash
gofmt -l .
go test ./gen -short
go test ./gen -run TestGeneratedCodeCompilesAndRuns -count=1
```

---

## 8. Phase 5 — CLI and annotations

### 8.1 Directive keys (`cmd/directive.go`)

- `allowedKeys[scopePackage]`: add `"typehash": true`.
- `allowedKeys[scopeType]`: remove `"type"`, add `"typeid": true`.
- `repeatableKeys`: no change (`typehash` and `typeid` are single-value).
- `keyAliases`: no change.

### 8.2 `cmd/spec.go`

Imports: add `github.com/malivvan/binco`.

```go
// GenConfig
type GenConfig struct {
	...
	TypeHash gen.TypeHash
}

// Type
type Type struct {
	...
	// TypeID is the explicit identifier from typeid=; nil means "hash the
	// canonical identity".
	TypeID binco.Type
}
```

`applyGenParams` (after `checkModeFlags`):

```go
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
```

`applyTypeParams`:

```go
if v, ok := ps.get("typeid"); ok {
	id, err := binco.TypeFromHex(v)
	if err != nil {
		return false, false, false, fmt.Errorf("typeid: %w", err)
	}
	t.TypeID = id
}
```

After the flags are parsed and before returning:

```go
if len(t.TypeID) > 0 {
	switch {
	case t.Interface:
		return false, false, false, fmt.Errorf("typeid does not apply to an interface declaration")
	case t.Versioned:
		return false, false, false, fmt.Errorf("typeid does not apply to a versioned declaration")
	}
}
// after the instances loop:
if len(t.TypeID) > 0 && len(t.Instances) > 0 {
	return false, false, false, fmt.Errorf("typeid cannot be combined with instances")
}
```

`validateGenericDecl` in `cmd/scan.go`: change `if ty.Type != 0` to `if len(ty.TypeID) > 0`, and update the message from `type=` to `typeid=`.

### 8.3 `cmd/render.go`

`genOptLines`:

```go
if r.pkg.Gen.TypeHash != gen.TypeHashDefault {
	out = append(out, "TypeHash: gen.TypeHash"+r.pkg.Gen.TypeHash.String())
}
```

`pinned` block:

```go
for _, ty := range r.pkg.Types {
	if len(ty.Instances) > 0 || len(ty.TypeID) == 0 {
		continue
	}
	pinned = append(pinned, fmt.Sprintf("reflect.TypeFor[%s](): %s",
		r.typeExpr(ty.Ref), ty.TypeID.GoLiteral()))
}
if len(pinned) > 0 {
	r.needBinco = true
	out = append(out, "Types: map[reflect.Type]binco.Type{"+strings.Join(pinned, ", ")+"}")
}
```

The generated program then contains:

```go
TypeHash: gen.TypeHash32,
Types: map[reflect.Type]binco.Type{reflect.TypeFor[pkg.Person](): binco.Type{0x1f, 0x82, 0xdd, 0x8a}},
```

### 8.4 `cmd/root.go` help text

Replace the `type=<positive int>` line with:

```text
  typeid=<hex>               gen.GeneratorConfig.Types: an explicit identifier
                             instead of the hash of the type's canonical name;
                             1 to 32 bytes, even number of hex digits, optional
                             0x prefix
```

Add to package scope:

```text
  typehash=<bits>            gen.GeneratorConfig.TypeHash: 32, 64 (default),
                             128 or 256
```

Remove `type=1` from the example; use:

```text
  //binco:typed;validator=validatePerson
```

Add a paragraph after the scope tables:

```text
TYPE IDENTIFIERS

Type identifiers are deterministic. The generator hashes the type's canonical
identity, "package import path + '.' + type name", with XXH32 (32 bits),
XXH3-64 (64 bits, the default), XXH3-128 (128 bits) or HighwayHash-256
(256 bits). Use package-scope typehash=<bits> to select a width. Use
typeid=<hex> on a type to override the computed identifier. Two types in one
run that resolve to the same identifier fail generation with
binco.ErrDuplicateType; generation also fails when an explicit identifier is
empty, longer than 32 bytes, or collides with a computed one.
```

### 8.5 CLI tests

`cmd/directive_test.go`:

- Update the generic `type=3` parse examples to `typeid=03`.
- Add validation cases:
  - package `typehash=32|64|128|256` accepted;
  - package `typehash=48` rejected;
  - type `typeid=00112233` accepted;
  - type `typeid=0x00112233` accepted;
  - type `typeid=123` (odd) rejected;
  - type `typeid=zz` rejected;
  - type `type=3` rejected as unknown.

`cmd/spec_test.go`:

- Replace `type=3` in the versioned test with `typeid=03`; assert `ty.TypeID.Equal(binco.MustTypeFromHex("03"))`; format errors with `%s`/`.Hex()`.
- Replace invalid `type=0`/`type=x` cases with `typeid=`, `typeid=123`, `typeid=zz`, `typeid=` + 33 bytes.
- Add `TestApplyGenParamsTypeHash`: `typehash=32` sets `gc.TypeHash`; `typehash=48` errors; two directives with different values error.

`cmd/scan_test.go`:

- Replace every `//binco:type=N` fixture directive with `//binco:typeid=0N` where the test inspects the id, otherwise with `//binco:typed` (or `num=fixed`).
- `pkg.Types[0].Type != 4` → `!pkg.Types[0].TypeID.Equal(binco.MustTypeFromHex("04"))`.
- Add a two-file `typehash` conflict test (`32` vs `64`) expecting "conflicting typehash".
- Add `typeid`-with-`instances` rejection.

`cmd/render_test.go`:

- `TestRenderGeneratorConfig`: `TypeID: binco.MustTypeFromHex("03")`; expect `reflect.TypeFor[pkg.Person](): binco.Type{0x03}`.
- Add `TestRenderTypeHash`: `Gen: GenConfig{TypeHash: gen.TypeHash128}`; expect `TypeHash: gen.TypeHash128`.
- Ensure `Types` line absent when no explicit id.

`cmd/help_test.go`:

- Add `"typehash=<bits>"`, `"typeid=<hex>"`, `"deterministic"`, `"binco.ErrDuplicateType"` (already present), `"32, 64"`.
- Ensure `"type=<positive int>"` is no longer expected (it is not in the current test, but check).

`cmd/e2e_test.go`:

- Fixture: remove `type=1` / `type=2`; use `//binco:typed;validator=validatePerson` and `//binco:num=fixed`.
- Keep the `PersonType`/`PersonTypedBinco` assertions; add a regexp that `PersonType` is a `var` with an 8-byte literal.
- Add `TestEndToEndTypeHash32`: package directive `//binco:stream;typehash=32`; generated source contains a 4-byte `binco.Type{...}` literal for each id; `go build` succeeds.
- Add `TestEndToEndTypeCollision`: two types with the same `//binco:typeid=00112233`; `runGenerate` returns an error containing `duplicate type` and both type names; no `binco.gen.go` is written.
- Add `TestEndToEndReadOnlyMissingSumHint` (optional): a fresh module with no `go.sum`; `runGenerate` with `Check: true` returns the "run go mod tidy" hint.

`cmd/program.go`: add the read-only hint described in §3.4.

### 8.6 Verify

```bash
gofmt -l .
go test ./cmd -short
go vet ./cmd
cd cmd && go test ./...
cd cmd && go vet ./...
```

---

## 9. Phase 6 — Documentation

Documentation is part of the definition of done. `make doc-check` checks every `package.Symbol` in README/AGENTS against `go doc`, and `make examples` compiles/runs every complete README program.

### 9.1 README

Update these sections (search by heading; line numbers move):

1. **§2 Install and requirements**
   - Replace "No third-party dependencies" with the one-dependency rule (§3.2).
   - If the maintainer chooses v2, update `go get`/`go install` paths.

2. **§6.9 / §6.10 / §6.11 / §6.14 type-id and protocol examples**
   - Replace `FooType binco.Type = iota + 1` groups with `var (FooType = binco.MustTypeFromHex("..."))` or literal `binco.Type{...}`.
   - Replace `binco.Type(99)` with `binco.MustTypeFromHex("63")` or `binco.Type{0x63}`.
   - Replace `map[binco.Type]` prose with `switch string(typ)` or a map keyed by `typ.Hex()`.
   - Update expected output `unexpected type 99 (Type 99)` → `unexpected type 0x63`.

3. **§7.1 / §7.2 / §7.3 / §7.4**
   - Naming: `<Type>Type` is an identifier **variable**, not a constant.
   - Config table: add `TypeHash`; change `Types` to "optional explicit override".
   - Example `Types: map[...]: 7` → `binco.MustTypeFromHex("07")`.
   - Generated code sample: `var PersonType = binco.Type{...}`.
   - Add a short paragraph: deterministic identity, widths, collision error.

4. **§7.6 Interfaces / §7.7 Versioned types**
   - Nil is the zero-length identifier, not "identifier 0".
   - Dispatchers use `switch string(typ)`.
   - Remove "pin the identifiers or they renumber"; replace with "ids are deterministic; pin only to override; collisions fail generation".
   - Show `case string(LoginType)`.

5. **§7.10 / §7.11 CLI**
   - Package keys: add `typehash=<bits>`.
   - Type keys: remove `type=<n>`; add `typeid=<hex>`.
   - Complete example: remove `type=1`; optionally show `typeid=...`.
   - Read-only modes: add the `go.sum`/`xxhash` caveat (§3.4).
   - Troubleshooting: add "missing go.sum entry for xxhash" → `go mod tidy`.

6. **§8.1 binco**
   - Replace `type Type uint` and its paragraph with the byte-slice description and helpers.
   - Document `NewType`, `TypeFromHex`, `MustTypeFromHex`, `MaxTypeIDSize`, `Clone`, `Equal`, `IsZero`, `Hex`, `String`, `GoLiteral`.
   - State the wire format and the 4/8/16/32 widths.

7. **§8.5 type identifiers**
   - `values.TypeID` rejects a zero-length id (`ErrOverflow`).
   - `values.OptionalTypeID` accepts zero length as the nil marker, encoded as `0x00`.
   - Both agree on every non-empty identifier.
   - Document `TypedSerializer` copy semantics.

8. **§10 Error reference**
   - `ErrDuplicateType`: "the generator assigned the same identifier to two types, or two generated names collide".
   - `ErrOverflow`: include "an empty type identifier".
   - `ErrTooLargeLength`: include "a type identifier longer than `binco.MaxTypeIDSize`".
   - `UnexpectedTypeError`/`WrongTypeError`: show hex formatting.

9. **§13.10 Type identifiers**
   Rewrite the section:
   - identity = `package import path + "." + type name`;
   - widths 32/64/128/256, default 64;
   - wire format length + digest;
   - example `[0x08 0xe3 0x75 0x9a 0x5b 0xb3 0xba 0xf7 0x93]`;
   - `switch string(typ)` dispatch;
   - collision detection at generation;
   - explicit overrides;
   - 32-bit collision caveat;
   - moving/renaming a package or type changes its id;
   - changing the hash width is a format change.

10. **§13.12 Compatibility rules**
    - Reusing an identifier for different data is breaking.
    - Changing the hash width, the identity string (package path/type name), or the wire encoding is breaking.
    - Moving a type to another package changes its id.
    - 32-bit ids are only suitable for small closed sets.

Do **not** add new numbered headings unless you also update the table of contents and keep §7's subsection numbering sequential (`make doc-check` enforces both).

### 9.2 AGENTS.md

- §1 rule 1: one dependency, only `gen`; no vendor; `go.sum` committed; runtime packages stdlib-only.
- §2 commands: `make deps-check` now verifies the one dependency and module tidiness; `make offline` needs `go mod download` first.
- §3 repository map: add `type.go` and `gen/typeid.go`.
- §4 architecture: `binco.Type` is `[]byte`; `gen` owns `TypeHash`, `TypeIdentity`, `TypeIDFor`; `binco` never imports xxhash.
- §4.5 limits: add `MaxTypeIDSize`.
- §5 errors: update `ErrDuplicateType`, `ErrOverflow`, `ErrTooLargeLength`.
- §6 stream format: identifiers are length-prefixed digests; widths; collision rule; changing width/identity is a format change; generated `<Type>Type` are vars.
- §7 pipeline table: add `typeid.go` (identity, hash widths, parsing, `TypeIDFor`).
- §7 "Adding a generator feature": mention the new config field if you add one.
- §9 testing: add `gen/typeid_test.go`, `values/type_test.go`, stream type tests, collision tests; update fuzz seeds.
- §11 style: no hidden state; the hash is a pure function.
- §12 CI: `go.sum` cache, `make deps-check`.
- §13 easy-to-miss: deterministic ids; `typeid`/`typehash`; no `type=`; `case ""` for nil; generated vars are read-only.
- Replace "preparing 1.0.0" claims with the actual release status and the breaking-change note.

### 9.3 `main.go` doc-check

Add a retired name so old wording cannot come back:

```go
"Type uint": "binco.Type is a byte slice; the generator derives it from a hash",
```

`retiredNames` matches whole words, so this catches `Type uint` in README/AGENTS. Do not add `type=<n>` (the regex would be unreliable around punctuation).

Ensure every newly documented symbol exists and is exported: `binco.Type`, `binco.NewType`, `binco.TypeFromHex`, `binco.MustTypeFromHex`, `binco.MaxTypeIDSize`, `gen.TypeHash`, `gen.TypeHashDefault`, `gen.TypeHash32`, `gen.TypeHash64`, `gen.TypeHash128`, `gen.TypeHash256`, `gen.ParseTypeHash`, `gen.TypeIdentity`, `gen.TypeIDFor`, `gen.ErrInvalidTypeHash`.

### 9.4 Release notes draft

Include a "Breaking changes" block:

```text
binco.Type is now []byte (a digest), not uint.
Type identifiers on the wire are now length-prefixed digest bytes.
Generated <Type>Type identifiers are variables, not constants.
The //binco:type=<int> directive is removed; use //binco:typeid=<hex> for an
explicit id, or //binco:typehash=<32|64|128|256> to choose the digest width.
Identifiers are deterministic: the digest of "package import path + '.' + type
name". Changing the package path or type name changes the id.
```

### 9.5 Verify

```bash
make doc-check
make examples
```

---

## 10. Phase 7 — Full verification

Run from the repository root, in this order:

```bash
gofmt -l .                                   # must print nothing
go vet ./...
go test -short ./...
go test ./...
go test -race ./...
GOARCH=386 go test ./...
go test -tags=fuzz -run='^$' ./...           # type-check fuzz targets
go test -tags=fuzz -run='^$' -fuzz=FuzzType -fuzztime=30s ./values
go test -tags=fuzz -run='^$' -fuzz=FuzzType -fuzztime=30s ./stream/values
make cover
make cross-quick
make lint
make doc-check
make examples
make cli-vet cli-test cli-race cli-lint cli-cross
make deps-check offline
go mod tidy -diff                            # must print nothing
```

Before a release, also run `make cross` (every `go tool dist list` target). xxhash has SIMD assembly and generic fallbacks; the representative cross-builds already pass for `js/wasm`, `wasip1/wasm`, `plan9/amd64`, `aix/ppc64`, `linux/{386,s390x,mips,mips64,ppc64}`, `windows/386`, `darwin/arm64`, `freebsd/amd64`.

Big-endian note: `gen/typeid_test.go`'s golden vectors are host-independent. Run them on a big-endian host (or under qemu) when one is available; otherwise rely on xxhash's own tests and the compile-only `make cross` matrix.

---

## 11. Acceptance criteria

The change is done only when all of these are true:

- [ ] `grep -rn 'type Type uint'` returns nothing; `binco.Type` is `[]byte`.
- [ ] `grep -rn 'github.com/malivvan/xxhash' --include='*.go' .` shows only `gen/typeid.go` and generator tests.
- [ ] `values.TypeID` encodes `[length, id...]`; `OptionalTypeID(nil)` encodes `[0]`.
- [ ] `binco.MaxTypeIDSize == 32`; empty and >32-byte ids are rejected with `ErrOverflow` / `ErrTooLargeLength`.
- [ ] `gen.TypeHash` implements 32/64/128/256 with 64 default; golden vectors pass.
- [ ] `gen.TypeIdentity` returns `PkgPath + "." + Name`; `binco.Type` → `github.com/malivvan/binco.Type`.
- [ ] No sequential ids remain; explicit overrides coexist with computed ids.
- [ ] `Generate` fails with `binco.ErrDuplicateType` on computed/explicit collisions; the message names both identities and the id.
- [ ] CLI supports `typehash=32|64|128|256` (package) and `typeid=<hex>` (type); `type=<int>` is rejected.
- [ ] Generated code compiles for safe, unsafe, stream, `any`, and versioned modes.
- [ ] Generated `<Type>Type` are `var` with `binco.Type{...}` literals; dispatchers use `switch string(typ)` and `case ""`.
- [ ] No `case 0:` / `Marshal(0` remains in generated output.
- [ ] README/AGENTS describe the new type, wire format, widths, collision rule, and dependency; `make doc-check` and `make examples` pass.
- [ ] `go.mod` has one direct require; `go.sum` is committed; no `vendor/`; `make deps-check` passes.
- [ ] `go test`, `-race`, `GOARCH=386`, fuzz type-check, `make cross-quick`, `make lint`, CLI targets pass.
- [ ] No generated files are committed; `PLAN.md` is the only non-code document added by the plan itself.

---

## 12. Test migration appendix — old → new

Run these greps and fix every hit:

```bash
grep -rn 'binco\.Type(' --include='*.go' .
grep -rn 'const .*binco\.Type\|binco\.Type =' --include='*.go' .
grep -rn 'OptionalTypeID.Marshal(0\|case 0:\|Marshal(0,' --include='*.go' --include='*.tmpl' .
grep -rn 'map\[binco\.Type\]' --include='*.go' --include='*.md' .
grep -rn 'binco\.Type.*%d\|%d.*binco\.Type' --include='*.go' .
grep -rn 'TypedSerializer.*typ !=' --include='*.go' .
```

| Old | New |
|-----|-----|
| `binco.Type(7)` | `binco.Type{0x07}` or `binco.MustTypeFromHex("07")` |
| `const FooType binco.Type = 1` | `var FooType = binco.Type{0x01}` |
| `typ != other` | `!typ.Equal(other)` |
| `%d` with a `Type` | `%s` (uses `String()`) or `%v` |
| `map[binco.Type]T` | `map[string]T` keyed by `typ.Hex()` (or `string(typ)`), or a switch |
| `case 0:` (nil interface) | `case "":` on `switch string(typ)` |
| `values.OptionalTypeID.Marshal(0, ...)` | `values.OptionalTypeID.Marshal(nil, ...)` |
| `varint.PositiveInt.Marshal(int(SelfSerializedType), ...)` | `values.TypeID.Marshal(SelfSerializedType, ...)` |
| `type=3` directive | `typeid=03` (explicit) or omit it |
| `type=<positive int>` help | `typeid=<hex>` + `typehash=<bits>` |

Compile errors are your checklist: `==`, `!=`, `switch`, map keys, `byte(slice)`, and `const` with slices all fail loudly.

---

## 13. Golden vectors and expected bytes

Runtime tests:

```text
id {0x07} + varint.Int(300)       -> [1, 7, 216, 4]
id {0x08} (foreign)               -> [1, 8]
nil optional id                   -> [0]
8-byte id e3759a5bb3baf793        -> [8, 0xe3, 0x75, 0x9a, 0x5b, 0xb3, 0xba, 0xf7, 0x93]
4-byte id 1f82dd8a                -> [4, 0x1f, 0x82, 0xdd, 0x8a]
```

Generator hash vectors:

```text
example.com/app.Foo  32  1f82dd8a
example.com/app.Foo  64  e3759a5bb3baf793
example.com/app.Foo  128 57f566c50e61b920e7575967224a68ee
example.com/app.Foo  256 0e8f4f451de831cfee3f9354d8fb932dd4e1d20a952e6d5f2390fc4ee0787aec
```

When the module path is the default (no `/v2`), the root type identity is `github.com/malivvan/binco.Type`. Its 64-bit digest is `30160eea026dcf73`; use it only in documentation examples, not in tests that should survive a module-path change.

---

## 14. Common pitfalls (read before coding)

1. **Slices are not comparable.** `typ == other`, `switch typ`, and `map[binco.Type]` do not compile. Use `Equal`, `switch string(typ)`, and `map[string]`.
2. **Slices cannot be constants.** `const FooType binco.Type = ...` is invalid. Emit `var` with a `binco.Type{...}` literal.
3. **`case 0:` is now wrong twice.** It does not compile on a slice switch, and the nil marker is a zero-length identifier, not the integer 0. Use `case "":` on `switch string(typ)`.
4. **`Marshal(0, ...)` no longer compiles.** Untyped `0` is not assignable to `[]byte`. Use `nil`.
5. **Do not hash `TypeCompleteName`.** It duplicates the package name (`.../binco/binco.Type`). Use `TypeIdentity` (`PkgPath + "." + Name`).
6. **Do not keep sequential numbering.** The old `next`/`explicit` logic must go; otherwise a type without an explicit id still renumbers.
7. **Do not reject mixed explicit/computed ids.** The old "pin every type or none" rule is removed.
8. **Do not use `id.Hex()` as the collision map key.** Use `string(id)`; hex is for messages.
9. **Do not alias caller memory in `Unmarshal` (buffer side).** Copy the id; the caller may reuse the buffer. `NewTypedSerializer`, `TypeID()`, and error accessors must copy too.
10. **Do not allocate from a decoded length before bounding it.** Check `length <= MaxTypeIDSize` and `CheckLength`/`ReadFixed` before making a slice. The stream safety test enforces the allocation bound.
11. **`Skip` must apply the same checks as `Unmarshal`.** A value `Unmarshal` rejects must not be silently skipped. Buffer `Skip` should not allocate; stream `Skip` uses `DiscardFixed`.
12. **`OptionalTypeID` and `TypeID` must agree on every non-empty id.** Only length 0 differs.
13. **The generator's `typeEntry.Identity` is required.** Manual entries in `gen/internal_test.go` must set it; `resolveTypes` errors if empty.
14. **`TypeRegistry` returns slices; clone them.** Otherwise a caller can mutate the generator's state.
15. **`go vet` checks printf verbs.** All `%d` uses on `binco.Type` must become `%s`/`%v`, or vet/lint fails.
16. **Generated variable init order is safe only for direct references.** Go initializes a referenced package-level variable first. Do not introduce a helper function that hides the reference and is called from another package-level var initializer unless you also use a literal-returning function.
17. **The CLI `-mod=readonly` guarantee now has a prerequisite.** The user's `go.sum` must contain xxhash; document `go mod tidy` and add the hint.
18. **`make deps-check` must change.** It currently fails if `go.sum` exists. Update it before running the full suite.
19. **`make doc-check` checks symbols.** Every `package.Symbol` you mention in README/AGENTS must be exported and documented.
20. **Do not add generated files to the repo.** The generated-code test builds them in a temporary module.

---

## 15. Appendix — optional `/v2` module path

If the maintainer decides this must be semver-compatible with the published `v1.0.4`, do this **before** implementing the hash (the identity includes the module path, so every id changes):

1. `go mod edit -module=github.com/malivvan/binco/v2`.
2. Rewrite every import:
   ```bash
   grep -rl 'github.com/malivvan/binco' --include='*.go' . \
     | xargs sed -i 's#github.com/malivvan/binco#github.com/malivvan/binco/v2#g'
   ```
   Do this once; verify no `binco/v2/v2` occurred.
3. Update README/AGENTS install and example paths.
4. Update `cmd/e2e_test.go` `repoRoot` to accept `github.com/malivvan/binco/v2`, and the `newTestModule` require/replace paths.
5. Update the release job's module check in `.github/workflows/ci.yml` (search `go.mod declares module`).
6. Compute the root identity as `github.com/malivvan/binco/v2.Type` in documentation (its 64-bit digest is `0dfe6ee814eeb441`, but prefer deriving it).
7. Tag `v2.0.0`; release notes describe the breaking change.

If the module path stays `github.com/malivvan/binco`, skip this appendix and make the breaking-change warning in the release notes explicit.
