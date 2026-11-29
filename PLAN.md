# binco v1.0.0 — Implementation Plan

> This document is the implementation plan for every task that was listed in
> `RELEASE.md`. It replaces that file: once this plan is in the repository,
> `RELEASE.md` is removed.
>
> Audience: a coding agent (Reasonix / deepseek-flash) working in this
> repository. Every task below is written to be implementable on its own, with
> concrete files, semantics, tests, documentation and acceptance commands.
>
> The repository's `AGENTS.md` is the standing engineering contract. Read it
> before starting. The rules that matter on every task are repeated here so a
> worker that starts from this plan does not miss them.

---

## 0. How to use this plan

1. Read `AGENTS.md` §1 (ground rules), §2 (commands), §4 (architecture), §6
   (wire format), §7 (generator), §9 (testing) and §13 (traps).
2. Pick one task section. Each section is a complete unit of work: code, tests,
   docs and a CHANGELOG entry.
3. Work on a branch and commit per task. Do not mix unrelated tasks in one
   commit unless the plan explicitly says they share a prerequisite.
4. Run the task's **Acceptance** commands before moving on.
5. Keep scratch files under `$TMPDIR`, never in the repository. `coverage.out`,
   `*.test`, `cmd/cmd` and `dist/` are generated and must not be committed.
6. When a task changes a public symbol, a command, a limit or a default, update
   both `README.md` and `AGENTS.md`. `make doc-check` must stay green.

### Non-negotiable repository rules

* The library and the CLI have **no third-party dependencies**. `go.mod`
  requires nothing, there is no `go.sum`, and `cmd/go.mod` has no third-party
  requirements either. Never add `golang.org/x/...` or any other module.
* Every codec exists twice: a buffer flavour and a `stream/...` flavour. The
  bytes must be identical. A change to one is a change to both.
* `Marshal` panics only with `binco.ErrBufferTooSmall` for a short buffer (and,
  after this plan, with the documented contract errors). Decoding returns
  errors; it never panics on malformed data.
* Streaming decoders never read past the value they decode, never turn a
  decoded length into an upfront allocation, and fail with `io.ErrNoProgress`
  for a reader that stops making progress.
* New exported package-level identifiers need doc comments.
* Tests are deterministic: no sleeps, no network, no map-order assumptions.
* The wire format is little-endian on every host; never reinterpret host memory
  without the `HostLittleEndian` guard.
* `gofmt -l .` must print nothing; `go vet ./...` must pass.
* The `cmd/` module is nested. Use `make cli-*` targets or run commands inside
  `cmd/`; root `./...` does not see it.
* Update `CHANGELOG.md` under `Unreleased` for every user-visible change.

### Baseline commands

Run these before starting and after each task:

```bash
gofmt -l .
go build ./...
go test ./...
go vet ./...
GOARCH=386 go test ./...
make doc-check
make cli-vet cli-test
```

Before a release (or after a large change), also run:

```bash
go test -race ./...
make portable-quick
make cli-race cli-lint
golangci-lint run --build-tags=fuzz
```

### Recommended work order

The tasks have soft dependencies. This order keeps the tree compiling and the
generator usable while the runtime work lands:

| Order | Task | Why here |
|------:|------|----------|
| 1 | REL-05, REL-07, REL-06 | Stop the generator from emitting uncompilable code; add the standard-library rules that make REL-05 practical. |
| 2 | REL-08 | Add compile tests for every generator mode before changing templates deeply. |
| 3 | REL-04 | Add the interface/`any` recursion guard; generated code changes. |
| 4 | REL-11 | Make the `Size`/`Marshal` contract consistent before adding budget plumbing. |
| 5 | REL-01 | Add the per-decode budget; touches the container codecs and generated templates. |
| 6 | REL-10, REL-18 | Complete the stream helpers and the type-coverage claim. |
| 7 | REL-02, REL-09 | CLI generics and the CI-oriented `-check` mode. |
| 8 | REL-12, REL-13, REL-14, REL-17 | Test, documentation and CI coverage. |
| 9 | REL-16, REL-03, REL-15 | API-freeze cleanup and release mechanics. |

If parallel work is possible, keep REL-05/06/07 together (they share the
`emitter` field-resolution path), and keep REL-01's library and generated-code
parts in the same branch.

### Shared conventions used by several tasks

* **New sentinel errors** live in `errors.go`, start with `binco: `, are
  documented in README §10 and AGENTS §5, and are compared with `errors.Is`.
* **Optional interfaces** are used where a new capability must not break custom
  serializers. A codec that does not implement the optional interface keeps
  working; the feature simply does not cross it. Document that boundary.
* **Generated code changes** must be tested by `TestGeneratedCodeCompilesAndRuns`
  in every mode affected (see REL-08). A fragment-only test is not enough.
* **Golden vectors**: when a codec's bytes change (they should not, except for
  new opt-in codecs in REL-16/REL-18), update root `golden_test.go`,
  `stream/golden_test.go` and `endianness_test.go` together.
* **Docs map**: README §4.4/§4.5 (errors/contracts), §6.12 (validation), §7
  (generator), §8 (package guide), §9 (cheat sheet), §10 (errors), §11
  (guarantees), §12 (performance), §13 (wire format), §14 (FAQ); AGENTS §4.5
  (limits), §5 (errors), §7 (generator), §9 (testing), §12 (CI/release), §13
  (traps). Update the sections named in each task, not only one.

---

## REL-01 — Aggregate decode budgets

### Goal

Add an opt-in, per-decode budget that caps the **total number of decoded bytes**
and the **total number of decoded container elements**. The budget is shared by
all nested codecs of one decode, works in the buffer and streaming trees, and
returns a new error instead of allowing an amplification attack through many
small nested containers.

This is distinct from REL-04: REL-04 bounds *stack depth*; REL-01 bounds total
work/memory.

### Current behaviour and evidence

* `binco.CheckLength`/`CheckLengthElem` bound one length against the remaining
  input; `binco.AllocHint` caps one allocation. Neither is cumulative.
* `binco.MaxZeroSizeElements` caps one container whose elements consume no
  bytes.
* README §6.12 explicitly says validation "cannot bound the total size of
  nested containers (each level is checked independently)".
* `value.UnmarshalSlice`, `value.dictCodec.unmarshalPairs`, `value.blobCodec`,
  and their `stream/value` twins are the places that decode lengths.

### Chosen design

Use a caller-owned `*binco.Budget` and an **optional interface** so the base
`Serializer[T]` contract does not change:

```go
// errors.go
var ErrBudgetExceeded = errors.New(binco.ErrorPrefix + "budget exceeded")

// budget.go
type Budget struct {
    maxBytes int64
    maxElems int64
    bytes    int64
    elems    int64
}

func NewBudget(maxBytes, maxElems int64) *Budget
func (b *Budget) Reset()
func (b *Budget) AddBytes(n int) error
func (b *Budget) AddElems(n int) error
func (b *Budget) Bytes() int64
func (b *Budget) Elems() int64
```

Semantics:

* `maxBytes <= 0` means no byte limit; `maxElems <= 0` means no element limit.
* A `nil` budget means no accounting at all. `DecodeBudget(s, bs, nil)` is
  exactly `binco.Decode`.
* `AddBytes(n)`/`AddElems(n)` add to the running total and return an error
  wrapping `ErrBudgetExceeded` when the new total is over the limit. A negative
  `n` returns `ErrNegativeLength` (it is a programming error).
* A budget is **not safe for concurrent use**. Create one per decode or use one
  per goroutine. Document this in the type comment.
* The budget counts:
  * every decoded string and byte-slice body: `AddBytes(length)`;
  * every decoded slice/array: `AddElems(length)`;
  * every decoded map: `AddElems(length)` (one per entry; document it);
  * fixed-width containers additionally `AddBytes(length * width)` so a
    budget can bound raw bytes even before elements are read.
  * `Skip` charges exactly the same amounts as `Unmarshal`, so the two agree.
* `Marshal`/`Size` never charge a budget: validation happens on decode, like
  validators.

Optional interfaces and helpers in package `binco`:

```go
type BudgetUnmarshaler[T any] interface {
    Serializer[T]
    UnmarshalBudget(bs []byte, budget *Budget) (T, int, error)
}

type BudgetSkipper interface {
    SkipBudget(bs []byte, budget *Budget) (int, error)
}

func UnmarshalBudget[T any](s Serializer[T], bs []byte, budget *Budget) (T, int, error)
func SkipBudget[T any](s Serializer[T], bs []byte, budget *Budget) (int, error)
func DecodeBudget[T any](s Serializer[T], bs []byte, budget *Budget) (T, error)
```

`UnmarshalBudget` type-asserts `s` to `BudgetUnmarshaler[T]`; if the codec does
not implement it, the helper falls back to `s.Unmarshal(bs)` and the budget
does not cross that codec. The same fallback applies to `SkipBudget`.

Streaming twins in package `stream`:

```go
type BudgetUnmarshaler[T any] interface {
    Serializer[T]
    UnmarshalBudget(r Reader, budget *binco.Budget) (T, int, error)
}

type BudgetSkipper interface {
    SkipBudget(r Reader, budget *binco.Budget) (int, error)
}

func UnmarshalBudget[T any](s Serializer[T], r Reader, budget *binco.Budget) (T, int, error)
func SkipBudget[T any](s Serializer[T], r Reader, budget *binco.Budget) (int, error)
func DecodeBudget[T any](s Serializer[T], r io.Reader, budget *binco.Budget) (T, int, error)
```

Generated codecs: add `UnmarshalBudget`/`SkipBudget` methods to generated
structs, defined types, interfaces, versioned types and typed serializers, and
make their field calls use the helpers above. This is required so a budget
crosses a generated struct into its container fields. See step 7.

### Implementation steps

1. **`errors.go`** — add `ErrBudgetExceeded` with a doc comment. Add a short
   note to README §10 and AGENTS §5.
2. **`budget.go`** (new) — implement `Budget`, `NewBudget`, `Reset`,
   `AddBytes`, `AddElems`, `Bytes`, `Elems`. Use `int64` totals; convert from
   `int` with an overflow check (`if n < 0 || int64(n) > math.MaxInt64-total`).
   Add `budget_test.go`: unlimited/nil, byte limit, element limit, reset,
   negative input, exact-boundary acceptance.
3. **`codec.go`** — add the optional interfaces and the exported
   `UnmarshalBudget`, `SkipBudget`, `DecodeBudget` helpers. Keep them small;
   they only type-assert and delegate.
4. **`value/blobs.go`** — add a private `unmarshalBudget(bs, budget)` to
   `textCodec`, `blobCodec`, `checkedText`, `checkedBlob`; public `Unmarshal`
   calls it with `nil`, `UnmarshalBudget` calls it with the budget. Charge
   `AddBytes(length)` after `CheckLength`/validator and before allocation.
   Add `SkipBudget` to the codec types and make `SkipString`/`SkipByteSlice`
   take an optional budget internally (or add private helpers).
5. **`value/list.go`** — add `UnmarshalBudget`/`SkipBudget` methods to
   `listCodec` and `checkedList`. Move the body of `UnmarshalSlice` into a
   private `unmarshalSlice(bs, elem, lenSer, budget)`. Charge
   `AddElems(length)` after the length check. For the fixed-width path, charge
   `AddBytes(length*width)` after `CheckLengthElem`; use `CheckLengthElem` to
   avoid overflow. For the loop path, call `binco.UnmarshalBudget` on each
   element instead of `elemSerializer.Unmarshal` so nested containers share the
   budget. Keep `UnmarshalSlice`/`UnmarshalValidSlice` as wrappers with `nil`.
   Do the same for `SkipSlice`/`SkipBudget`.
6. **`value/dict.go`** — add budget to `dictCodec`, `checkedDict`,
   `sortedDictCodec`. Charge `AddElems(length)` after the length check; decode
   keys/values through the budget helpers. `sortedDictCodec.UnmarshalBudget`
   delegates to its `serializer` (which is budget-aware); `SkipBudget` too.
   Keep the no-progress rule for zero-byte pairs.
7. **`direct/text.go`, `direct/array.go`** — add budget variants for the
   aliasing string/blob codecs and the array codec. The string/blob codecs
   charge `AddBytes(length)` before returning a view. The array codec charges
   `AddElems(length)` and, when the element codec is fixed-width, `AddBytes`.
   Nested elements use `binco.UnmarshalBudget`. Add `UnmarshalBudget`/`SkipBudget`
   to `textView`, `checkedText`, `blobView`, `checkedBlob`, `arrayView`.
8. **Streaming tree** — add `stream/budget.go` with the interfaces and helpers.
   Mirror steps 4–7 in `stream/value/blobs.go`, `stream/value/list.go`,
   `stream/value/dict.go`, `stream/direct/text.go`, `stream/direct/array.go`.
   Charge bytes only after the length is known to be non-negative and before
   `streamio.ReadFixed`/`DiscardFixed` allocates/walks. Keep the same accounting
   as the buffer side so `Skip` and `Unmarshal` agree.
9. **Generated code** —
   * Add a budget-aware field variant. The simplest implementation is a new
     template helper/flag on `emitter.FieldTmplPipe` (for example
     `Budget bool`) and a branch in `field_unmarshal.tmpl`/`field_skip.tmpl`:
     `binco.UnmarshalBudget(<serializer>, <input>, budget)` in the buffer tree
     and `stream.UnmarshalBudget(<serializer>, <input>, budget)` in the stream
     tree. The normal methods keep the existing direct calls.
   * Add `UnmarshalBudget`/`SkipBudget` methods to
     `serializer_struct.tmpl`, `serializer_defined_type.tmpl`,
     `serializer_interface.tmpl`, `serializer_versioned.tmpl` and
     `serializer_typed.tmpl`. For a generated struct, the budget method walks
     `SerializedFields` with the budget-aware field template. For a defined
     type, delegate to `binco.UnmarshalBudget` on the underlying serializer
     expression. For an interface, read the DTM and call
     `typeid.Serializer.UnmarshalDataBudget`/`SkipDataBudget` (add those
     methods in `typeid/typeid.go` and `stream/typeid/typeid.go`), or dispatch
     through the typed serializer's budget method.
   * `typeid.Serializer` needs `UnmarshalDataBudget`, `UnmarshalBudget`,
     `SkipDataBudget`, `SkipBudget` (buffer and stream) that read the
     identifier exactly as today and delegate the payload with the budget.
   * The generated `Unmarshal`/`Skip` must continue to behave exactly as before
     when no budget is used.
10. **Tests** —
    * `budget_test.go` (root): accounting and errors.
    * `value/budget_test.go`: nested `[][]string` with `maxElems` below the
      total; a `[]string` with `maxBytes` below the total; a map of blobs;
      budget reset; zero budget; `Skip` charges identically; a nil budget is a
      no-op; a custom element codec that does not implement the interface is
      documented as unbudgeted.
    * `direct/budget_test.go`: strings/blobs/arrays; aliasing results are still
      views.
    * `stream/value/budget_test.go`, `stream/direct/budget_test.go`: same
      cases through `bytes.Reader`/`bufio.Reader` and `stream.SliceWriter`;
      assert no read-ahead by checking the next byte after a successful decode.
    * Extend `emitter/generator_test.go` and the compiled generated-code test
      (REL-08) with a generated struct holding `[]string`, `map[string][]byte`
      and `any`; decode under `binco.DecodeBudget`/`stream.DecodeBudget` and
      assert `ErrBudgetExceeded` for a small budget and success for a large one.
    * Add a case to `stream/safety_test.go` or a new `budget` table row so the
      hostile-length tests exercise the budget path.
11. **Docs** — replace the "What validation cannot do" paragraph in README
    §6.12 with a description of `binco.NewBudget`, `DecodeBudget`,
    `stream.DecodeBudget`, the optional interface and the generated-code
    support. Add a short example. Update §8.4/§8.9 package guides, §10 error
    table, §11 guarantees, AGENTS §4.5 limits table and §7 generator notes, and
    `CHANGELOG.md` (Unreleased → Added).

### Acceptance

```bash
go test ./... -run 'Budget|TestGeneratedCodeCompilesAndRuns' -count=1
GOARCH=386 go test ./... -run Budget
make doc-check
```

* A nested value whose total elements/bytes exceed the budget returns
  `binco.ErrBudgetExceeded` in both trees, with a helpful message.
* `Reset` makes the budget reusable for the next decode.
* A nil budget preserves the old behaviour byte for byte.
* Generated code compiles in all modes and the budget crosses a generated
  struct into its container fields.

### Risks

* Do not add mutable state to codecs; the budget must stay caller-owned so
  serializers remain safe for concurrent use.
* Do not count the length prefix itself as a "byte" of the budget; document
  that the unit is the decoded body/element, not the encoded size.
* The generated template change is the largest part. Keep the non-budget
  method output unchanged so existing generated files differ only by the new
  methods, and update the expected fragments in tests deliberately.

---

## REL-02 — Support concrete generic instantiations in the CLI

### Goal

Let a `//binco:` type directive request serializers for one or more concrete
instantiations of a generic type declaration, e.g. `Pair[int,string]` and
`Pair[float64,bool]`, instead of rejecting every generic declaration.

### Chosen design

Add a repeatable type-scope key `instances`:

```go
//binco:instances=Pair[int,string]:PairIntString
//binco:instances=Pair[float64,bool]:PairFloatBool
type Pair[A, B any] struct {
    First  A
    Second B
}
```

* One `instances=` entry per concrete instantiation. The key is repeatable
  (`repeatableKeys`).
* The value is a type reference (local or foreign, with optional generic
  arguments) optionally followed by `:<SerializerName>`. Split on the **last**
  `:`; a `SerializerName` must be a valid Go identifier.
* A generic declaration with no `instances=` is an error with an explicit
  message. A non-generic declaration with `instances=` is an error.
* Every instance name must equal the declared type name; every instance must
  provide exactly as many arguments as the declaration has type parameters;
  arguments must not be the declaration's type-parameter names (they must be
  concrete).
* Generic `interface` and `versioned` declarations are rejected with a clear
  error in this task (the generator can register concrete implementations, but
  a generic interface dispatcher needs a separate design). Generic structs and
  defined types (including `type List[T any] []T`) are supported.
* `dtm=` on a generic declaration is rejected: one DTM for several instances is
  ambiguous. Use `typed` without `dtm` (auto-numbered) or declare concrete
  aliases when pinning is required.
* `serializer=` on a generic declaration is allowed only when there is exactly
  one instance; with several instances, use the per-instance
  `:<SerializerName>` suffix.

### Implementation steps

1. **`cmd/directive.go`** — add `"instances": true` to
   `allowedKeys[scopeType]` and to `repeatableKeys`. Do not add it to the
   package/field scopes.
2. **`cmd/spec.go`** — add:
   ```go
   type Instance struct {
       Ref        TypeRef
       Serializer string // "" means derive/use the declaration serializer
   }
   // Type gains:
   Instances []Instance
   ```
   Add `parseInstance(value string) (Instance, error)`:
   * split on the last `:`; the left part goes through `parseTypeRef`;
   * validate the right part with `token.IsIdentifier` when non-empty;
   * reject an empty reference.
3. **`cmd/scan.go`** — in `scanType`:
   * Remove the unconditional `ts.TypeParams != nil` error.
   * After `applyTypeParams`, if `ts.TypeParams` is non-empty:
     * require `len(ty.Instances) > 0`;
     * reject `ty.Interface`/`ty.Versioned` with a message that generic
       interfaces/versioned types are not supported yet;
     * reject `ty.DTM != 0`;
     * reject `ty.Serializer != "" && len(ty.Instances) > 1`;
     * for each instance: `inst.Ref.Name == ts.Name.Name`,
       `len(inst.Ref.Args) == len(ts.TypeParams.List)`, `inst.Ref.ImportPath == ""`,
       and no argument name matches a declared type parameter. (Walk nested
       args recursively; reject a type parameter at any depth.)
     * keep `scanFields` for the declaration; field directives are shared by
       every instance and remain positional.
   * If `ts.TypeParams` is empty and `len(ty.Instances) > 0`, return an error.
4. **`cmd/render.go`** —
   * `collectImports`: walk `ty.Instances[i].Ref` (and its `Args`) in the same
     `walk` function used for impls/versions.
   * `typeCalls(ty)`: if `ty.Instances` is non-empty, emit one
     `structCall`/`definedCall` per instance, using the instance's `Ref` as the
     expression. Do not use `ty.Ref` (which has no args).
   * `genOptLines`: for each instance with a non-empty `Serializer`, emit
     `genopts.WithSerializer(reflect.TypeFor[<instanceExpr>](), "<name>")`.
     If there is one instance and `ty.Serializer` is set, emit the existing
     declaration-level option. If `ty.Typed` is set, emit one `AddTyped` per
     instance (inside `typeCalls`).
   * `typeExpr` already renders `Args`; reuse it.
   * Keep the `dtm` rejection in `scan.go`; no renderer change is needed for it.
5. **`cmd/root.go`** (usage text) — document `instances=<TypeRef>[:<Name>]` in
   the TYPE SCOPE section with the `Pair` example, and note the restrictions
   (struct/defined only, no `dtm`, one serializer name per instance).
6. **Tests** —
   * `cmd/scan_test.go`: generic struct with one/two instances accepted; no
     instances rejected; wrong argument count rejected; type parameter used as
     an argument rejected; generic interface rejected; non-generic with
     `instances` rejected; `dtm` on generic rejected.
   * `cmd/render_test.go`: assert `reflect.TypeFor[pkg.Pair[int,string]]()`,
     two `AddStruct` calls, per-instance `WithSerializer` lines.
   * `cmd/e2e_test.go`: create a throwaway module with
     `type Pair[A,B any] struct{...}` and two instances with explicit names;
     run the CLI, `go build ./...`, run a small program that round-trips both
     instances and checks they use different serializers; assert the generated
     file does not collide.
7. **Docs** — README §7.11 (TYPE SCOPE table, TYPE REFERENCES, a complete
   generic example), AGENTS §7 (generator feature workflow) and §13 (generic
   trap), `CHANGELOG.md`.

### Acceptance

```bash
cd cmd && go vet ./... && go test ./...
make doc-check
```

* A generic struct with two instantiations generates compiling code with
  distinct serializer names.
* A generic declaration without `instances` gives a message that names the
  supported syntax.
* Root library tests are unaffected.

### Risks

* The CLI emits a temporary generator program; the per-instance serializer
  names must be valid identifiers and unique. Let the generator's existing
  `ErrNameCollision` catch duplicates, but fail early with a clear message when
  two instances derive the same name.
* Field directives are positional and shared; do not duplicate `WithField`
  calls per instance inside one call. Each instance gets its own full option
  list.

---

## REL-03 — Define and verify the CLI release platform matrix

### Goal

Make the CLI support matrix explicit and single-sourced, and make CI prove that
every published asset corresponds to a target that actually builds.

### Chosen design

Keep the current 14 release pairs as the **declared CLI matrix** (they cover the
practical desktop/server platforms; wasm/plan9/aix/mips are not useful CLI
release assets). Put the matrix in a new file `cmd/targets.txt`, one
`os arch` pair per line, and use it from the Makefile, CI and the release job.

`cmd/targets.txt`:

```text
linux amd64
linux arm64
linux 386
linux arm
linux loong64
linux riscv64
linux s390x
darwin amd64
darwin arm64
windows amd64
windows arm64
windows 386
freebsd amd64
openbsd amd64
```

### Implementation steps

1. **`cmd/targets.txt`** (new) — the list above, with a comment that it is the
   CLI release contract and that `make cli-portable` and CI read it.
2. **`Makefile`** — add:
   ```make
   CLI_TARGETS := cmd/targets.txt

   cli-portable:
   	@set -eu; while read -r goos goarch; do \
   	  [ -z "$$goos" ] && continue; \
   	  case "$$goos" in \#*) continue;; esac; \
   	  printf 'cli build %-16s ' "$$goos/$$goarch"; \
   	  ( cd cmd && GOOS="$$goos" GOARCH="$$goarch" CGO_ENABLED=0 \
   	      $(GO) build -trimpath -o /dev/null . ) || { \
   	    echo failed >&2; exit 1; }; echo ok; \
   	done < $(CLI_TARGETS)
   ```
   Add `cli-portable` to `.PHONY` and to the header comment. `-o /dev/null`
   is fine on the Linux CI runner; if a Windows-hosted local run matters, use a
   temporary output path instead.
3. **`.github/workflows/ci.yml`** — add a `cli-portable` job (after `test-cli`
   or in the same job) that runs `make cli-portable`. It needs the root
   checkout and the Go setup from `cmd/go.mod`.
4. **`release-cli` job** — replace the here-document target list with:
   ```bash
   while read -r goos goarch; do
     [ -z "$goos" ] && continue
     case "$goos" in \#*) continue;; esac
     ...
   done < cmd/targets.txt
   ```
   Keep the archive naming. The release job now publishes exactly the matrix
   that CI built.
5. **Docs** — README §7.11 release paragraph: state the 14-pair matrix, name
   `cmd/targets.txt`, and say wasm/plan9/aix/mips are not shipped. AGENTS §2
   (commands), §12 (CI/release) and the release checklist. `CHANGELOG.md`.

### Acceptance

```bash
make cli-portable
make doc-check
```

* The CI job builds every pair in `cmd/targets.txt`.
* The release job reads the same file, so the published asset names and the
  matrix cannot drift.
* README and AGENTS mention the file and the exact matrix.

### Risks

* `go build -o /dev/null` writes no artifact but still links; for Android/iOS
  it would fail, which is why they are not in the list.
* Keep the release matrix and the library portability matrix separate; do not
  claim the CLI supports every `go tool dist list` entry.

---

## REL-04 — Bound interface and `any` decode recursion

### Goal

Make generated interface, `any` and versioned dispatchers stop at a documented
depth with `binco.ErrTooDeep` instead of recursing until the goroutine stack
dies.

### Current behaviour and evidence

* `emitter/templates/interface_unmarshal.tmpl` reads a DTM and calls
  `TypedVar.UnmarshalData`; `interface_skip.tmpl` calls `SkipData`; neither
  consults a depth counter.
* A probe with `type Node struct{ Next any }` generated for `any` decoded
  5,000 nested values with `err == nil`, while `binco.MaxDepth` is 1,000.
* `binco.go` and README §4.4 promise `ErrTooDeep` instead of stack exhaustion.
* `value.NewPtrSerializer` already uses an atomic counter per serializer
  (`binco.MaxPointerDepth`); ptrmap uses `binco.Depth` per value.

### Chosen design

Add a concurrency-safe counter type and give every generated interface/`any`/
versioned serializer its own counter:

```go
// length.go or a new depth.go
type DepthCounter struct {
    n atomic.Int64
}

func (d *DepthCounter) Enter() error {
    if d.n.Add(1) > MaxPointerDepth {
        d.n.Add(-1)
        return ErrTooDeep
    }
    return nil
}

func (d *DepthCounter) Leave() {
    d.n.Add(-1)
}
```

`MaxPointerDepth` is used because the counter is shared across concurrent
decodes of the same serializer value; a per-value counter would need a context
parameter that the interface does not have. Document this in the type comment
and in README §4.4.

Generated changed shape:

```go
var AnyBinco = anyBinco{depth: new(binco.DepthCounter)}

type anyBinco struct {
    depth *binco.DepthCounter
}
```

Guard every recursive entry point:

* `interface_marshal.tmpl`: buffer `Marshal` has no error return, so
  `if err := s.depth.Enter(); err != nil { panic(err) }`; `defer s.depth.Leave()`.
  Stream `Marshal` returns the error.
* `interface_unmarshal.tmpl`: `if err = s.depth.Enter(); err != nil { return }`;
  `defer s.depth.Leave()`.
* `interface_size.tmpl`: `Size` has no error return; panic with `ErrTooDeep`
  (same policy as `Marshal`).
* `interface_skip.tmpl`: return the error.
* `serializer_versioned.tmpl` and its `versioned_*` templates: same guard; a
  versioned type can recurse through a migration/current version.
* `serializer_typed.tmpl` does not need its own guard: it delegates to the
  base serializer, and a recursive interface path passes through the interface
  codec's guard.

### Implementation steps

1. **`length.go`** (or new `depth.go`) — add `DepthCounter` with
   `sync/atomic`. Add doc comments and a unit test
   (`depth_counter_test.go`): Enter/Leave balanced, overflow returns
   `ErrTooDeep`, the counter is restored after a failed Enter, concurrent use
   is race-free (`go test -race`).
2. **`emitter/templates/serializer_interface.tmpl`** — change the variable
   initialisation and the struct type to carry `depth *binco.DepthCounter`.
   Add `binco` to the imports if the template does not already pull it in
   (`imports.tmpl` already includes the root package for most modes; verify
   with a generated file).
3. **`interface_marshal.tmpl`, `interface_unmarshal.tmpl`,
   `interface_size.tmpl`, `interface_skip.tmpl`** — add the guard at the top,
   before the nil check or after it? Put it after the nil check: a nil
   interface is not recursion and should stay cheap. For a non-nil value, enter
   once per dispatch level.
4. **`serializer_versioned.tmpl`, `versioned_marshal.tmpl`,
   `versioned_unmarshal.tmpl`, `versioned_size.tmpl`, `versioned_skip.tmpl`** —
   same field initialisation and guard. The versioned serializer may call a
   migration; do not count the migration as a nested value, only the dispatch.
5. **Tests** —
   * `emitter/generator_test.go` / `emitter/any_test.go`: fragment assertions
     for `depth: new(binco.DepthCounter)` and `s.depth.Enter()`.
   * Extend `TestGeneratedCodeCompilesAndRuns` (or add a compiled fixture) to
     build 5,000 nested `AnyNode` bytes (DTM followed by DTM … then 0) and
     assert `binco.ErrTooDeep` from `Unmarshal`/`Skip`; build a 5,000-deep
     Go value and assert `Marshal`/`Size` panic with `ErrTooDeep`.
   * Add the same assertion for the stream tree (the generated program uses
     `stream.Decode`/`stream.Encode`).
   * Add a fuzz seed with deep nesting to the relevant interface/`any` fuzz
     target (or the generated-code fixture).
6. **Docs** — README §4.4 (the panic list and `MaxDepth` wording), §7.6
   (interfaces), §11 (guarantees), §10 (error table already lists
   `ErrTooDeep`), AGENTS §4.5 (limits table) and §7 (templates). Add a sentence
   that generated interface codecs use a per-serializer counter bounded by
   `MaxPointerDepth`, while ptrmap uses `MaxDepth` per value. `CHANGELOG.md`.

### Acceptance

```bash
go test ./emitter/... -run 'Any|Interface|GeneratedCodeCompiles' -count=1
go test ./... -run TestGeneratedCodeCompilesAndRuns -count=1
GOARCH=386 go test ./...
```

* A 5,000-deep `any` input returns `ErrTooDeep`, not success and not a crash,
  in buffer and stream modes.
* `Marshal`/`Size` on a deeply recursive value stop with `ErrTooDeep`.
* No false positives for ordinary nested values (depth well below the limit).
* Race detector passes (`go test -race ./emitter/...`).

### Risks

* A shared counter can reject concurrent shallow decodes only if the process
  has more than `MaxPointerDepth` active nested dispatches; that is the same
  trade-off as the existing plain pointer codec.
* The guard must be balanced with `defer` so a decode error does not leak a
  count.
* Generated output changes; update fragment tests deliberately and note it in
  the CHANGELOG under Changed.

---

## REL-05 — Reject field types that have no serializer

### Goal

Stop `AddStruct`/`Generate` from emitting a reference to a serializer that no
generated file declares. A field whose named type was never registered must
produce a clear error naming the field and the type, not a compile error in the
generated file.

### Current behaviour and evidence

* `emitter/names.go` (`SerializerFns.Of`) falls back to `f.Var(fullName)` when a
  type has no rule for the selected mode.
* A struct with a `time.Duration` field generated
  `time.DurationBinco.Marshal(...)`; no code declares `time.DurationBinco`, so
  the output did not compile. The same happens for a same-package named type
  that was not passed to `AddDefinedType`/`AddStruct`.
* README §7.10 promises a `cannot get a serializer for ...` error, but the
  named-field path never reaches it.

### Chosen design

Track the serializer names the generator will actually emit and validate every
field before queueing it. Do not auto-register same-package types in this task:
an explicit error is predictable and keeps the user in control. (REL-06 handles
the standard-library types that cannot be generated in their own package.)

New public error in `emitter`:

```go
// ErrNoSerializer reports a field type for which no serializer will exist.
var ErrNoSerializer = errors.New("no serializer for type")
```

Validation algorithm:

* Built-in rules (`int`, `string`, `time.Time`, `[]byte`, ...) are always valid.
* A type mapped by `stdlibDefinedTypes` (REL-06) is valid.
* An anonymous type (pointer, slice, map, array) is valid if its element/key
  type is valid; recurse.
* `any` is valid only after `RegisterInterface(reflect.TypeFor[any](), ...)`
  (the existing `anyRegistered` check already covers this).
* A named type in the **target package** (`fullName` has the target package
  prefix) is valid only if it is in the registered set (or has a
  `genopts.WithSerializer` name).
* A foreign named type is valid by the existing convention
  (`<pkg>.<Type>Binco`), except for known standard-library packages/types that
  cannot contain generated code; return `ErrNoSerializer` for those (REL-06
  lists the supported ones). This catches `time.Duration` today and
  `time.Location`/`os.FileMode` if not mapped.

### Implementation steps

1. **`emitter/errors.go`** — add `ErrNoSerializer` with a doc comment. Mention
   it in README §10 and AGENTS §5 next to `ErrNoAnySerializer`.
2. **`emitter/generator.go`** — add `registered map[typename.FullName]struct{}`
   and `serializers SerializerFns` to `Generator`.
   * Create the set in `NewGenerator` and pass it to `registerFns`/
     `NewSerializerFns`.
   * In `AddStruct`, after `BuildStructType` and before
     `CollectAnonTypes`, call `g.validateFieldSerializers(structType)`.
   * In `AddDefinedType`, validate `definedType.UnderlyingTypeName` after
     `BuildDefinedType`.
   * In `AddTyped`, `AddInterface`, `AddVersioned`, `RegisterInterface`,
     `RegisterVersioned`, mark the type and every implementation/version as
     registered after the corresponding `Add*` succeeds.
   * In `NewGenerator`, seed the set with the names in
     `settings.SerializerNames` (the `WithSerializer` override creates a
     serializer that will exist in another package).
3. **`emitter/names.go`** — add the set to `SerializerFns` and a method:
   ```go
   func (f SerializerFns) Validate(name typename.FullName, tops tpopts.Options) error
   ```
   It uses `builder.BuildAnonType`; if an anonymous type, recurse into
   `KeyType`/`ElemType`; otherwise apply the algorithm above. The error wraps
   `ErrNoSerializer`:
   ```go
   return fmt.Errorf("%w: %v; add it with AddStruct/AddDefinedType, or name an existing codec with genopts.WithSerializer", ErrNoSerializer, name)
   ```
   In `Of`, keep the final `f.Var` for valid cases but call `Validate` first (or
   share the same predicate) so a render-time path cannot bypass the check.
4. **`emitter/generator.go`** — wrap errors with field context:
   ```go
   if err := g.serializers.Validate(fd.FullName, tops); err != nil {
       return fmt.Errorf("field %s of %s: %w", fd.FieldName, structType.FullName, err)
   }
   ```
   For a defined type: `fmt.Errorf("underlying type of %s: %w", ...)`.
   Add the field/type name to the error so a large struct points at the culprit.
5. **Standard-library guard** — add a small set of standard-library packages
   whose types cannot have generated code (`time`, `os`, `net`, `crypto`,
   `sync`, `reflect`, ...). If a foreign type is in one of them and is not
   mapped by REL-06, return `ErrNoSerializer` instead of the convention
   fallback. Keep this list in `emitter/modes.go` next to the mapping table and
   document it. Do not reject third-party packages: the user may generate into
   them, and the existing convention is intentional.
6. **Tests** — new `emitter/unresolved_test.go`:
   * `TestAddStructRejectsUnregisteredLocalField`: local `type Count int` field
     without `AddDefinedType`; assert `errors.Is(err, emitter.ErrNoSerializer)`
     and the message contains the field name and `Count`.
   * `TestAddStructAcceptsRegisteredLocalField`: add `AddDefinedType` first;
     assert success and generated code uses `CountBinco`.
   * `TestContainerFieldValidatesElement`: `[]Count` and `map[string]Count`
     without the element type; assert the error.
   * `TestPointerFieldValidatesElement`: `*Count`.
   * `TestInterfaceFieldNeedsRegistration`: local interface not registered.
   * `TestTimeFieldIsValid`: `time.Time` (REL-06) succeeds.
   * `TestStandardLibraryUnsignedTypeIsRejected`: `time.Location`/similar.
   * `TestGenerateDoesNotEmitDanglingReferences`: generate a valid struct and
     assert the source contains no `<pkg>.` identifier that is not imported or
     declared; use a go/parser or a compile test (REL-08) rather than a string
     heuristic.
7. **Docs** — README §7.10 common-problems row (replace "generated code refers
   to a package that does not exist" with the new error and the fix), §7.3
   AddStruct note, AGENTS §7 "Adding a type kind"/"Import handling", and
   `CHANGELOG.md`.

### Acceptance

```bash
go test ./emitter/... -run 'Unresolved|NoSerializer|GeneratedCodeCompiles' -count=1
make doc-check
```

* A field with no serializer fails at `AddStruct` (not at `go build`), with the
  field and type in the error.
* Adding the type or a `WithSerializer` mapping makes it succeed.
* `time.Time` still works; `time.Duration` is handled by REL-06 or rejected
  with the same clear error.
* No existing generator test changes meaning.

### Risks

* Do not break the cross-package convention: a foreign type from a user package
  is still assumed to have `<pkg>.<Type>Binco` in its own package. Validate only
  the target package and known standard-library packages.
* `Validate` must understand pointers/containers exactly like `BuildAnonType`;
  use the builder rather than string parsing.
* `any` is registered by `RegisterInterface` after REL-05's set is seeded; make
  sure the order (`RegisterInterface` before `AddStruct`) still works.

---

## REL-06 — Add rules for standard-library defined types

### Goal

Generate working serializers for the common defined basic types in the
standard library (`time.Duration`, `time.Month`, `time.Weekday`,
`os.FileMode`, ...) instead of emitting references to a `Binco` name that
cannot exist in those packages.

### Chosen design

Add a small, explicit mapping from a standard-library defined type to the
underlying type whose codec is wire-compatible, and route the lookup through
`SerializerFns.Of` before the fallback. This preserves the wire format of the
underlying type (an `int64`-based duration is a varint or a raw int64 depending
on `num=`, just like an `int64` field).

```go
// emitter/modes.go
var stdlibDefinedTypes = map[string]string{
    "time.Duration": "int64",
    "time.Month":    "int",
    "time.Weekday":  "int",
    "os.FileMode":   "uint32",
    // Optional, only if the wire format as raw bytes is the intent:
    // "net.IP":      "[]byte",
    // "net.IPMask":  "[]byte",
}
```

Keep the list deliberately short and documented. Do not map every defined type
blindly: a user-defined type should continue to use the generated
`<Type>Binco` convention, and an explicit mapping must be a deliberate wire
compatibility decision.

### Implementation steps

1. **`emitter/modes.go`** — add the table with a doc comment explaining that the
   key is a complete type name and the value is an underlying type that the
   normal mode rules can encode. Export nothing; add a small helper if tests
   need it (`stdlibUnderlying(name typename.FullName) (typename.FullName, bool)`).
2. **`emitter/names.go` (`Of`)** — after the `rules` lookup fails and before
   `f.Var(fullName)`:
   ```go
   if underlying, ok := stdlibDefinedTypes[string(fullName)]; ok {
       return f.Of(typename.FullName(underlying), tops, opts)
   }
   ```
   Guard against a self-mapping (return an error if `underlying == fullName`).
   The recursive call reuses `tops`, so `num=raw`/`varintpositive` on the field
   applies to the underlying type.
3. **REL-05 integration** — add `time`, `os`, `net`, `crypto` etc. to the
   known-standard-library set used by `Validate`. A type in one of those
   packages that is not in `stdlibDefinedTypes`, not `time.Time`, and not a
   basic rule returns `ErrNoSerializer` instead of a dangling reference.
4. **Tests** — new `emitter/stdlib_test.go`:
   * `TestStdlibDefinedTypes` table: `time.Duration` -> `varnum.Int64` in safe
     mode and `direct.Int64` in unsafe mode; `time.Month`/`time.Weekday` ->
     `varnum.Int`; `os.FileMode` -> `varnum.Uint32`.
   * `TestStdlibDefinedTypeRawEncoding`: pass `tpopts.WithNumEncoding(
     tpopts.NumEncodingRaw)` and assert `scalar.Int64`/`scalar.Int`/`scalar.Uint32`.
   * `TestStdlibDefinedTypeCompilesAndRoundsTrips`: add to the compiled fixture
     (REL-08) a struct with these fields and assert the bytes equal the bytes of
     the underlying codec on a sample value.
   * `TestUnmappedStandardLibraryTypeIsRejected`: `time.Location` or another
     unmapped type produces `ErrNoSerializer`.
5. **Docs** — README §7.5 ("Serialization options") add a "Standard-library
   defined types" table with the default mapping and the note that `num=`
   applies to the underlying type. §7.10 add a row. AGENTS §7 add the mapping
   table. `CHANGELOG.md` (Added).

### Acceptance

```bash
go test ./emitter/... -run 'Stdlib|Time|GeneratedCodeCompiles' -count=1
make doc-check
```

* A struct with `time.Duration`, `time.Month`, `time.Weekday` and
  `os.FileMode` generates and compiles.
* The bytes equal the underlying codec's bytes and `num=` changes them exactly
  as it does for the underlying field.
* An unmapped standard-library type fails with `ErrNoSerializer`, not a compile
  error.

### Risks

* Mapping `time.Duration` to `int64` is a wire decision; document it. Do not
  map it to a `time.Duration`-specific varint type.
* `os.FileMode` is `uint32`; use `uint32`, not `int`, so raw mode is four bytes.
* `net.IP` is a defined `[]byte`; if added later, remember that `direct` may
  return a view and the usual aliasing rules apply.

---

## REL-07 — Validate `stopts.WithUnderlyingTime` against the type

### Goal

Reject `WithUnderlyingTime` on a type that is not a `time.Time` wrapper at
`AddStruct` time, instead of generating `time.Time(v)` for an unrelated struct
(and omitting the `time` import).

### Current behaviour and evidence

`emitter/spec/builder/builder.go` (`BuildTimeType`) checks
`classifier.DefinedStruct(t)` only. `AddStruct` on
`type Inner struct{ N int }` with `stopts.WithUnderlyingTime()` succeeded and
generated:

```go
func (s innerBinco) Marshal(v Inner, bs []byte) (n int) {
    return scalar.TimeUnixUTC.Marshal(time.Time(v), bs)
}
```

with no `time` import, so the generated file did not compile.

### Chosen design

Check convertibility in both directions at build time:

```go
timeType := reflect.TypeFor[time.Time]()
if !t.ConvertibleTo(timeType) || !timeType.ConvertibleTo(t) {
    return definedType, NewNotTimeUnderlyingError(t)
}
```

`type Timestamp time.Time` is convertible both ways and remains supported.
`time.Time` itself is convertible and remains supported. A normal struct is
not.

### Implementation steps

1. **`emitter/spec/builder/builder.go`** — import `time` and add the check in
   `BuildTimeType` after the `DefinedStruct` check. Keep the existing option
   validation (`tpopts.Apply`, `validateTypeOptions`).
2. **`emitter/spec/builder/errors.go`** — add:
   ```go
   // NewNotTimeUnderlyingError reports a type that does not wrap time.Time.
   func NewNotTimeUnderlyingError(t reflect.Type) error {
       return fmt.Errorf("%v does not have time.Time as its underlying type; stopts.WithUnderlyingTime needs a defined wrapper such as type Stamp time.Time", t)
   }
   ```
   Follow the existing builder error style. If generator errors are wrapped with
   `ErrCodeGenFailed`, this error will be wrapped too; keep the cause with `%w`
   if the existing pattern does.
3. **Tests** —
   * `emitter/generator_coverage_test.go` already checks a non-struct
     (`testdata.Int`); keep it.
   * Add `TestUnderlyingTimeRejectsNonTimeStruct` in `emitter/generator_test.go`
     using a local `type NotTime struct{ N int }`; assert `AddStruct` fails and
     the message names the type.
   * Add `TestUnderlyingTimeAcceptsWrapper` for `type Stamp time.Time`; assert
     the generated code contains `time.Time(v)` and, in the compiled fixture
     (REL-08), round-trips a value and compares it with `scalar.TimeUnixUTC`.
   * Add a negative builder test in `emitter/spec/builder/builder_test.go`.
4. **Docs** — README §7.3 `WithUnderlyingTime` paragraph: "the type must be a
   defined wrapper whose underlying type is exactly `time.Time`; otherwise
   `AddStruct` returns an error". §7.10 common-problems row. AGENTS §7 traps.
   `CHANGELOG.md` (Fixed).

### Acceptance

```bash
go test ./emitter/... -run 'UnderlyingTime|GeneratedCodeCompiles' -count=1
```

* A non-time struct is rejected at `AddStruct` with a clear error.
* `type Stamp time.Time` still generates and round-trips.
* `time.Time` itself still works.

### Risks

* `reflect.TypeFor[time.Time]()` is the correct comparison target; do not use
  `t.ConvertibleTo` only in one direction, because some unrelated structs may
  be convertible one way.
* Do not accidentally reject a defined wrapper that has the same underlying
  type but different tags; Go conversion rules decide, and the two-way check is
  the intended gate.

---

## REL-08 — Compile-test every generator mode

### Goal

Make the `generate → compile → run` test cover every generator mode, so a
mode-specific template bug (such as the dangling references in REL-05/REL-06/07
or a stream-only import mistake) fails in CI.

### Current behaviour and evidence

`emitter/generator_test.go` `TestGeneratedCodeCompilesAndRuns` builds one
generator with the default options (safe buffer mode). Stream, unsafe and
notunsafe are covered by fragment assertions (`TestGenerateStream`,
`TestGenerateUnsafeModes`) only.

### Chosen design

Turn the compiled fixture into a table over modes:

```go
cases := []struct{
    name string
    opts []genopts.SetOption
    buffer bool // main uses binco or stream
}{
    {"safe-buffer", nil, true},
    {"unsafe-buffer", []genopts.SetOption{genopts.WithUnsafe()}, true},
    {"notunsafe-buffer", []genopts.SetOption{genopts.WithNotUnsafe()}, true},
    {"safe-stream", []genopts.SetOption{genopts.WithStream()}, false},
    {"unsafe-stream", []genopts.SetOption{genopts.WithStream(), genopts.WithUnsafe()}, false},
    {"notunsafe-stream", []genopts.SetOption{genopts.WithStream(), genopts.WithNotUnsafe()}, false},
}
```

If `genopts` rejects one of the combinations, remove that case and document why
in the test (do not silently skip).

### Implementation steps

1. **Extract the fixture setup** in `emitter/generator_test.go` into helpers:
   * `writeFixtureModule(t) (dir, modelDir, repoRoot)` — copies
     `internal/testdata/model.go`, writes `go.mod` with a `replace`.
   * `generateFixture(t, modelDir, opts...)` — creates the generator with
     `WithPackage("testdata")` and `WithSerializer(reflect.TypeFor[any](),
     "Any")`, adds the same types as today (SimpleStruct, IgnoredFieldStruct,
     Time, FullStruct, Int, IntSlice, Universal, VerFoo, any + AnyEvent,
     ArrayWidths, LengthEncodings), and writes `model_binco.gen.go`.
   * `runFixture(t, dir, mainSrc)` — writes `main.go` and runs `go run .` with
     `cmd.Dir = dir` and `GOPROXY=off` (the replace keeps it local).
2. **Buffer main program** — keep the current assertions but move them into a
   `const bufferMain = ...` string. Add checks for:
   * `SimpleStruct` exact golden bytes and round trip.
   * ignored field.
   * `Time` round trip and UTC.
   * interface (`Universal`) round trip.
   * versioned current and migrated payload.
   * `AnyEvent` with `Payload`, `Meta`, `Items`.
   * `ArrayWidths` and `LengthEncodings`.
   * `Size`/`Skip` agreement for every value.
3. **Stream main program** — use `bytes.Buffer`, `bufio.NewReader/Writer`,
   `stream.Encode`, `stream.Decode`, `stream.NewEncoder`, `stream.NewDecoder`.
   For each value, encode to a buffer, decode, compare; check `Size` by writing
   through `stream.SliceWriter` and comparing to the buffer length; check
   `Skip`. The `Any` serializer is exported by the fixture as today.
4. **Run each case** with `t.Run(case.name, ...)`; skip in `-short` as the
   existing test does; skip if `go` is unavailable.
5. **Keep the fragment tests** for exact naming and imports; the compiled test
   is the integration guard, not a replacement.
6. **Add negative compile fixtures** (optional but recommended): a test that a
   valid generator output never references an undeclared `*Binco` symbol. The
   easiest reliable check is the compile test itself; for a targeted regression
   use REL-05's unit tests.
7. **Docs** — AGENTS §9 "Testing" mention that the generated-code test is
   table-driven over all modes; README §7.9 streaming mode note. No wire-format
   change.

### Acceptance

```bash
go test ./emitter/ -run TestGeneratedCodeCompilesAndRuns -count=1 -v
make doc-check
```

* Every mode compiles and runs the same round-trip suite.
* A deliberately broken mode-specific template (for example remove the
  `stream/value` import) makes the test fail.
* `-short` skips the test as before.

### Risks

* `go run` in a temporary module is slow; keep one module per case, not one
  per value.
* The stream main must not use buffer-only helpers. Use `stream.SliceWriter` to
  compare `Size` without a second implementation.
* If `genopts.WithStream` plus a mode option is rejected by the option layer,
  make that an explicit error in the plan's follow-up rather than silently
  dropping the case.

---

## REL-09 — Add a read-only CLI `-check` mode

### Goal

Give CI a mode that renders the generated file, compares it byte for byte with
the committed file, writes nothing, and exits non-zero when the file is stale
or missing.

### Current behaviour and evidence

* `cmd/root.go` registers `-debug`, `-dry-run`, `-scan`, `-verbose`, `-version`,
  `-o`/`-output`; there is no `-check`.
* `-dry-run` runs the generator and reports `would write`, then exits 0.
* README §7.10 says "Run the generator in CI and fail when the output changes
  unexpectedly", which currently requires an external `git diff --exit-code`.

### Chosen design

Add `-check` as a third read-only mode:

* It resolves packages with `-mod=readonly` (same as `-dry-run`).
* It renders and runs the temporary generator in memory, but never keeps the
  generator, never writes the output file and never writes
  `binco.failed.gen.go` (even with `-debug`; log a warning).
* For each package:
  * file missing → status `missing`;
  * file differs → status `stale`;
  * file equal → status `ok`;
  * package has no directives → `skipped`.
* The summary table prints these statuses. The command returns a non-nil error
  when any package is `missing` or `stale`, so the process exits 1.
* `-check` and `-dry-run` are mutually exclusive; `-check` and `-scan` are
  mutually exclusive (handle `-scan` dispatch before generation in `main.go`).

### Implementation steps

1. **`cmd/root.go`** — add `check bool` to `cliOptions`, register
   `fs.BoolVar(&opts.check, "check", false, "verify that generated files are up to date without writing")`,
   and add it to the usage text (flags section and a short "Read-only modes"
   sentence).
2. **`cmd/main.go`** — reject `-check` combined with `-dry-run` or `-scan` with
   a clear error before dispatch. `-check` runs the generation pipeline, not
   the scan pipeline.
3. **`cmd/run.go`** —
   * Add `Check bool` to `generateOptions`.
   * In `runGenerate`, use `readOnly := opts.Dry || opts.Check` when expanding
     the selector.
   * In `generatePackage`, pass `readOnly` to `runProgram` (rename the `dry`
     parameter to `readOnly` and update the comment).
   * After the generator returns `out`, if `opts.Check`:
     ```go
     existing, readErr := os.ReadFile(filename)
     switch {
     case os.IsNotExist(readErr):
         result.Status = "missing"
     case readErr != nil:
         return result, readErr
     case !bytes.Equal(existing, out):
         result.Status = "stale"
     default:
         result.Status = "ok"
     }
     return result, nil
     ```
     Do not call `os.MkdirAll` or `os.WriteFile`.
   * Track a `checkFailed` count and return a sentinel error such as
     `fmt.Errorf("%d generated file(s) are stale or missing", n)` at the end.
4. **`cmd/run.go` (`reportGenerate`)** — add `ok`, `stale`, `missing` counters
   and a status label; keep the existing table format. Print a final hint
   telling the user to run `binco` (without `-check`) to update.
5. **`cmd/program.go`** — rename the `dry` parameter to `readOnly`; keep the
   `-mod=readonly` argument and the no-keep behaviour. Ensure `-check` with
   `-debug` logs a warning and does not keep the generator.
6. **Tests** —
   * `cmd/flags_test.go`: parse `-check`, default false, conflict errors.
   * `cmd/help_test.go`: `-check` appears in the usage.
   * `cmd/e2e_test.go`:
     * fresh module with a directed type and no generated file → `-check`
       exits non-zero with `missing`.
     * run `binco` to write the file; `-check` exits zero and the file mtime
       does not change.
     * change a field or a directive without regenerating; `-check` exits
       non-zero with `stale` and the file content is unchanged.
     * `-check -dry-run` and `-check -scan` are rejected.
   * `cmd/run_test.go`: the summary shows `ok`/`stale`/`missing`.
7. **Docs** — README §7.11 flag table and "Read-only modes"; §7.10 recommended
   workflow step 4 ("run `binco -check ./...` in CI"); AGENTS §2 commands and
   §12 CI suggestion. `CHANGELOG.md` (Added).

### Acceptance

```bash
cd cmd && go test ./... && go vet ./...
make doc-check
```

* `binco -check ./...` is a pure read: no generated file, no failure dump, no
  kept generator.
* A stale or missing file exits non-zero and names the package/path.
* A matching file exits zero.
* Existing `-dry-run`/`-scan` behaviour is unchanged.

### Risks

* Reading the whole generated file is fine; these files are small.
* Do not compare after gofmt in the CLI: the generator already returns gofmt'd
  bytes; compare exact bytes.
* On a missing file, do not create the directory.

---

## REL-10 — Complete the stream helper parity

### Goal

Make the streaming tree expose the same convenience helpers as the buffer tree
where a stream equivalent is meaningful, so README §8.9's "mirrors the buffer
API" claim is true.

### Current gaps and evidence

* `stream/codec.go` defines `Marshaller`/`MarshallerTyped`, but package
  `stream` has no `Marshal`/`MarshalTyped` helper analogous to `binco.Marshal`/
  `MarshalTyped`.
* `stream/value/blobs.go` has `MarshalString`/`SizeString`/`SkipString` but no
  `MarshalByteSlice`/`SizeByteSlice`/`SkipByteSlice`.
* `stream/scalar` has no `SkipInteger8/16/32/64`, while `scalar` exports them
  and `stream/scalar` has private `skipLE*` helpers.

### Chosen design

* `stream.Marshal(v Marshaller, w io.Writer) (n int, err error)` and
  `stream.MarshalTyped(v MarshallerTyped, w io.Writer) (n int, err error)`.
  A stream cannot return a `[]byte` without buffering, so the destination is
  explicit. They reuse the same writer adapter/pool logic as `stream.Encode`.
  Compare the written count with `SizeBinco`/`SizeTypedBinco` and return
  `binco.ErrWrongSize` on a mismatch (see REL-11).
* `stream/value` helper signatures:
  ```go
  func MarshalByteSlice(v []byte, lenSerializer stream.Serializer[int], w stream.Writer) (n int, err error)
  func SizeByteSlice(v []byte, lenSerializer stream.Serializer[int]) (n int)
  func SkipByteSlice(r stream.Reader, lenSerializer stream.Serializer[int]) (n int, err error)
  ```
  Refactor `blobCodec.Marshal/Unmarshal/Size/Skip` to call them, exactly as
  the string codec does.
* `stream/scalar/integer.go` (new):
  ```go
  func SkipInteger8(r stream.Reader) (int, error)  { return lew.Skip8(r) }
  func SkipInteger16(r stream.Reader) (int, error) { return lew.Skip16(r) }
  func SkipInteger32(r stream.Reader) (int, error) { return lew.Skip32(r) }
  func SkipInteger64(r stream.Reader) (int, error) { return lew.Skip64(r) }
  ```
  Confirm `internal/lew.Skip*` takes an `io.Reader`; `stream.Reader` satisfies
  it. Add doc comments.
* Keep `stream/direct` without a byte-slice codec: that is documented and
  intentional (a stream cannot hand out a view of unread bytes). Do not add
  `ByteSlice` there.

### Implementation steps

1. **`stream/io.go`** — extract the `writerPool`/buffering part of `Encode`
   into a helper:
   ```go
   func writeThrough(w io.Writer, fn func(Writer) (int, error)) (int, error)
   ```
   Use it in `Encode` and in the new `Marshal`/`MarshalTyped` (or put
   `Marshal` in a new `stream/marshal.go`).
2. **`stream/marshal.go`** (new) — implement `Marshal`/`MarshalTyped` with size
   checks; document that the destination may need flushing (if the caller
   passes a `*bufio.Writer`, flushing is the caller's job; if it passes an
   `io.Writer`, the helper buffers and flushes).
3. **`stream/value/blobs.go`** — add the three helpers and route the codec
   methods through them. Ensure the `checkedBlob` path still validates before
   reading.
4. **`stream/scalar/integer.go`** (new) — add the four skip helpers and tests.
5. **Tests** —
   * `stream/value/codec_test.go` or a new `blobs_test.go`: byte-slice helper
     encodes the same bytes as `value.ByteSlice` (cross-tree), `Size` equals
     the written count, `Skip` agrees, truncation/error paths.
   * `stream/scalar/numbers_test.go`: skip helpers on a `bytes.Reader` and a
     one-byte-at-a-time reader; truncated input; ensure the next byte is intact.
   * `stream/golden_test.go`: add a row for byte-slice `MarshalByteSlice` (and
     `stream.Marshal` for a self-marshalling fixture) so the buffer/stream
     parity table covers them.
   * A compile test that a value implementing `stream.Marshaller` can be
     written with `stream.Marshal`/`MarshalTyped`.
6. **Docs** — README §8.9 list the new helpers; package doc comments; AGENTS
   §3/§4.3 (or the package guide) if it lists helper sets; `CHANGELOG.md`
   (Added).

### Acceptance

```bash
go test ./stream/... -count=1
go test ./... -count=1
make doc-check
```

* `stream.Marshal` writes exactly `SizeBinco` bytes and flushes a buffered
  destination.
* The byte-slice helpers produce the same bytes as the buffer `value`
  helpers and `Skip` agrees with `Unmarshal`.
* `stream/scalar.SkipInteger*` consume exactly the width and return
  `ErrTruncated`/`io.ErrUnexpectedEOF` correctly.

### Risks

* Do not make `stream.Marshal` allocate a `[]byte`; the point of the stream API
  is to avoid that. It writes to the provided destination.
* `stream.Marshal` should use the pooled buffered writer only when the
  destination is not already a `stream.Writer`, matching `Encode`.
* Keep `stream/value` helper names identical to the buffer ones.

---

## REL-11 — Enforce the `Size`/`Marshal` contract everywhere

### Goal

Make every convenience encoder verify that a codec wrote exactly the number of
bytes its `Size` reported, and report a codec bug with `binco.ErrWrongSize`
consistently instead of silently leaving zero padding or panicking with
`ErrBufferTooSmall`.

### Current behaviour and evidence

* `AppendEncode`, `AppendMarshal` and `AppendMarshalTyped` compare `n` with the
  reported size and panic with `ErrWrongSize`.
* `binco.Encode`, `binco.Marshal`, `binco.MarshalTyped` ignore the returned
  count.
* `stream.Encode` and `stream.EncodeTo` ignore it entirely (they cannot even
  see `Size` unless they call it).
* An under-writing codec leaves zero bytes at the end of the allocated buffer;
  an over-writing codec usually panics with `ErrBufferTooSmall` from a nested
  `CheckWrite`, which hides the real cause.

### Chosen design

Apply the same check everywhere:

* Buffer `Encode`: `n := s.Marshal(v, bs); if n != len(bs) { panic(...) }`.
* `Marshal`/`MarshalTyped`: compare `n` with `len(bs)` (which is
  `SizeBinco`/`SizeTypedBinco`).
* Stream `Encode`/`EncodeTo`: call `size := s.Size(v)` first, then compare the
  returned `n` with `size`; return an error wrapping `ErrWrongSize` (streaming
  methods have an error return, so do not panic).
* Keep the error message lower-case and descriptive:
  `fmt.Errorf("%w: serializer wrote %d of %d bytes", ErrWrongSize, n, size)`.
* Document that `Size` must be pure and exact; a codec whose `Size` has side
  effects (the unwrapped `ptrmap` codecs) should be wrapped with `ptrmap.Wrap`,
  which already resets the maps around `Size`.

### Implementation steps

1. **`codec.go`** — add checks to `Marshal`, `MarshalTyped`, `Encode`. Reuse a
   small private helper:
   ```go
   func checkSize(kind string, n, size int) {
       if n != size { panic(fmt.Errorf("%w: %s wrote %d of %d bytes", ErrWrongSize, kind, n, size)) }
   }
   ```
   Keep `Append*` messages as they are or route them through the helper.
2. **`stream/io.go`** — in `Encode` and `EncodeTo`, take `size := s.Size(v)`
   before writing, then:
   ```go
   if err == nil && n != size {
       err = fmt.Errorf("%w: serializer wrote %d of %d bytes", binco.ErrWrongSize, n, size)
   }
   ```
   For `Encode` with a buffered writer, still flush and prefer the write error
   over the size error if both occur.
3. **Tests** —
   * Root `codec_contract_test.go` (new): a `shortCodec` whose `Size` returns 2
     but `Marshal` writes 1; assert `Encode`, `Marshal`, `MarshalTyped` and
     `Append*` all panic with `ErrWrongSize` (use `recover`/`errors.Is`).
   * A `longCodec` whose `Marshal` writes past the buffer: assert the existing
     `ErrBufferTooSmall` panic (the buffer check runs first); document that the
     runtime panic is the expected one for an over-write.
   * `stream/contract_test.go` (new): a stream codec whose `Size` is wrong;
     assert `stream.Encode`/`EncodeTo` return `ErrWrongSize`, and that the
     writer received the bytes that were written (no rollback is promised).
   * Ensure existing tests do not rely on a mismatched codec.
4. **Docs** — README §4.1 invariant list and §4.5; AGENTS §4.1/§5. Mention that
   `Size` must be exact and side-effect free (except the documented ptrmap
   behaviour), and that a mismatch is a codec bug reported with
   `ErrWrongSize`. `CHANGELOG.md` (Fixed/Changed).

### Acceptance

```bash
go test ./... -run 'Contract|Append|Encode' -count=1
go test ./stream/... -run 'Contract|Encode' -count=1
```

* A codec that writes fewer bytes than `Size` reports fails with
  `ErrWrongSize` in every convenience encoder.
* A correct codec is unaffected.
* Stream `Encode` returns the error; it does not panic.

### Risks

* Calling `Size` in `stream.Encode` is an extra pass; it is required for the
  contract and is cheap for normal codecs.
* Do not change the `Serializer` interface or the behaviour of direct
  `Marshal` calls on a serializer; the check is in the convenience wrappers.
* A custom codec with a non-deterministic `Size` will now fail loudly; that is
  the point. Document it.

---

## REL-12 — Fuzz the streaming codec families

### Goal

Give every streaming codec family the same fuzz coverage as its buffer twin,
so arbitrary bytes cannot panic, over-read, or make `Skip` disagree with
`Unmarshal` in the streaming tree.

### Current behaviour and evidence

* Only `stream/fuzz_test.go` (`FuzzStreamDecode`),
  `stream/value/fuzz_test.go` and `stream/varnum/fuzz_test.go` carry the
  `fuzz` build tag.
* `stream/scalar`, `stream/direct`, `stream/ptrmap` and `stream/typeid` have no
  fuzz targets. AGENTS §9's fuzz table and the CI fuzz matrix list the buffer
  families only (plus `stream`/`stream/value`/`stream/varnum`).

### Chosen design

Mirror the buffer fuzz targets in the streaming packages, using a
`bytes.Reader` (or `stream.NewReader` over a `bytes.Reader`) and
`stream.SliceWriter` for the write side. Every target asserts:

1. no panic for arbitrary bytes;
2. the consumed count is between 0 and the input length;
3. `Skip` returns the same outcome/consumed count as `Unmarshal` for every
   prefix (or at least for full inputs and all truncations, depending on the
   family);
4. a successful decode has `Size` equal to a re-encode's written count;
5. no read past the value (check the byte after the consumed prefix).

For container targets, keep a memory limit (`debug.SetMemoryLimit`) in a
`TestMain`-style helper only where the buffer twin does; do not globally change
the test process limit for scalar targets.

### Implementation steps

1. **`stream/scalar/fuzz_test.go`** (new, `//go:build fuzz`):
   * `FuzzFixedWidth`: decode each fixed-width codec from arbitrary bytes;
     check truncation and `Skip` agreement; write the decoded value back and
     compare.
   * `FuzzTime`: the time codecs; check UTC variants and truncation.
2. **`stream/direct/fuzz_test.go`** (new, `//go:build fuzz`):
   * `FuzzString` (copying stream string), `FuzzArray`, `FuzzScalars`.
   * There is no byte-slice codec in `stream/direct`; do not add one here.
3. **`stream/ptrmap/fuzz_test.go`** (new, `//go:build fuzz`):
   * `FuzzPointer` and `FuzzPointerSlice`; use fresh `binco.PtrMap`/
     `binco.ReversePtrMap` per input and `ptrmap.Wrap` if needed.
4. **`stream/typeid/fuzz_test.go`** (new, `//go:build fuzz`):
   * `FuzzDTM` and `FuzzTyped`; check zero/negative identifiers and unknown
     identifiers are rejected.
5. **CI matrix** — add one entry per target in `.github/workflows/ci.yml`
   (`package`, `target`) with the existing 15s/5m fuzz times.
6. **AGENTS** — add the new targets to the fuzz table in §9 and mention the
   streaming memory-limit pattern.
7. **README** — if a fuzz target list is mentioned (it is not in the main
   text), no change; otherwise update the testing paragraph. `CHANGELOG.md`
   (Added under tests, or omit if the project treats test-only changes as
   non-user-visible; check the existing style).

### Acceptance

```bash
go test -tags=fuzz -run='^$' ./stream/...   # all fuzz files compile
go test -tags=fuzz -run='^$' -fuzz=FuzzFixedWidth -fuzztime=10s ./stream/scalar
go test -tags=fuzz -run='^$' -fuzz=FuzzPointer -fuzztime=10s ./stream/ptrmap
go test -race ./stream/...
```

* Every new fuzz file compiles with the `fuzz` tag.
* Each target runs for a short fuzz time without finding a crash.
* The CI matrix names exactly the targets that exist (no dead entries).

### Risks

* Fuzz targets must be deterministic and fast; do not use real time or
  network.
* A `bytes.Reader` can be consumed further than a value; assert the reader
  position after a successful decode.
* Do not add a target that allocates unbounded memory from a length; that is
  what the existing stream safety helpers are for.

---

## REL-13 — Verify the README example programs

### Goal

Make the README's promise that every task guide is a complete, copyable
program with expected output mechanically true: compile and run the programs,
and compare the annotated output where the README states it.

### Current behaviour and evidence

* AGENTS §10 says every task guide in README §6 is a complete, copyable program
  with expected output.
* `internal/doccheck` checks links, symbols, section numbering, the table of
  contents and retired names; it does not compile or run code blocks.
* README §3 and §6 contain many full `package main` programs and some
  fragments. README §7 contains multi-file generator programs.

### Chosen design

Add a new `internal/docexamples` package with a test (not a build-time
generator) that:

1. parses `README.md` into headings and fenced code blocks;
2. treats a block as a **full program** when it contains `package main` and
   `func main()` (leading whitespace ignored);
3. writes each full program into a fresh temporary module with
   `require github.com/malivvan/binco v0.0.0` and a `replace` to the repository
   root, runs `go run .` with `GOPROXY=off`, and asserts exit status 0;
4. when the code block is immediately followed by a `text`/`console` block
   whose preceding paragraph says `Output:` (or the README uses a consistent
   convention in the section), compares the program's trimmed stdout with the
   block's trimmed text; otherwise only compile/run;
5. skips fragments (blocks without `package main`/`func main`) via an explicit
   allowlist of `section/block` identifiers, so an accidentally truncated full
   program is a failure rather than a skip;
6. skips in `-short` and when `go` is unavailable, like
   `TestGeneratedCodeCompilesAndRuns`;
7. runs the programs in parallel with a sane limit (for example `t.Parallel`
   for up to 4 programs) and never relies on map iteration order.

Start with §3 (quick start) and §6 (use cases), which are the sections AGENTS
names. Handle §7 (generator guides) separately: those examples are multi-file
(`pkg/types.go`, `gen/main.go`, `main.go`) and are already covered by
`TestGeneratedCodeCompilesAndRuns`; add a targeted test that the generator
snippet in §7.1 produces the documented output shape, or explicitly document
that §7 is covered by the generator test rather than the README harness.

### Implementation steps

1. **`internal/docexamples/docgo.go`** (new) — parser:
   ```go
   type Block struct {
       Section string
       Index   int
       Lang    string
       Code    string
       Output  string // following text block, if claimed
   }
   func Parse(readme []byte) ([]Block, error)
   ```
   Track `## N.` and `### N.M` headings; ignore indented fences? (README uses
   top-level fences). Keep the parser small and unit-tested.
2. **`internal/docexamples/run.go`** (new) — write a module:
   ```go
   func Run(t *testing.T, repoRoot string, b Block) (stdout string)
   ```
   Use `os.MkdirTemp`, `os.WriteFile` and
   `exec.CommandContext(ctx, "go", "run", ".")` with `cmd.Dir`, `GOPROXY=off`
   and a timeout, and capture stdout/stderr. On failure, include the section,
   index and stderr.
3. **`internal/docexamples/docexamples_test.go`** (new) — find the repo root
   (copy/reuse `doccheck.FindRoot`), parse, filter full programs, apply the
   fragment allowlist, run each, compare outputs where present. Add a test that
   every allowlisted fragment still has no `package main` (so the allowlist
   cannot hide a broken program).
4. **Allowlist** — keep it in the test file with a comment per entry; for
   example a §3.2 snippet that starts with `import "..."` and a following
   statement. Do not silently skip a full program.
5. **Output comparison** — normalize trailing whitespace and a final newline;
   do not normalize meaningful content. If a README output block is stale,
   update the README as part of the task (the test is the source of truth).
6. **Makefile** — add `examples` target:
   ```make
   examples:
   	$(GO) test -count=1 -run TestReadmeExamples -v ./internal/docexamples
   ```
   Optionally add it to the `Docs` CI job after `doc-check`.
7. **Docs** — AGENTS §9/§10 mention the harness and `make examples`; README §15
   (Working on binco) mention it if appropriate. `CHANGELOG.md` (Added under
   testing, if the project records test harnesses).

### Acceptance

```bash
go test ./internal/docexamples -count=1 -v
go test -short ./internal/docexamples
make examples
```

* Every README full program in §3/§6 compiles and runs.
* Every claimed output matches, or the README is corrected in the same change.
* A fragment is skipped only through the explicit allowlist.
* `-short` skips the shell-out, like the generator test.

### Risks

* README programs may use `time.Now()` or map iteration; if an output depends
  on them, fix the README example to be deterministic rather than loosening
  the test. Determinism is a repository rule.
* Some examples intentionally show a compile error or a rejected value; mark
  those as fragments/expected-error cases instead of asserting exit 0.
* `go run` in a temporary module needs the `replace` path; copy the pattern
  from `cmd/e2e_test.go` (`newTestModule`).
* This task is large; it is acceptable to land §3/§6 first and add §7 in a
  follow-up commit, but the plan's acceptance requires the §3/§6 coverage.

---

## REL-14 — Enforce the offline/no-dependency rule in CI

### Goal

Make the documented "the library and CLI build with no network" rule a CI
check, so a stray external import cannot sneak in while the runner happens to
have network access.

### Current behaviour and evidence

* AGENTS §2 documents:
  `GOPROXY=off go build ./... && GOPROXY=off go test ./...` for the root and
  `cmd`.
* `go.mod`/`cmd/go.mod` have no third-party requirements; there is no `go.sum`
  and no `vendor/`.
* No CI job sets `GOPROXY=off`; the `Test` and `Test CLI` jobs rely on the
  normal proxy.

### Chosen design

Add an `offline` Makefile target and a CI job that runs it, plus a small
`deps-check` that rejects an external `require`, a `go.sum`, or a `vendor/`
directory.

```make
.PHONY: ... offline deps-check

deps-check:
	@test ! -e go.sum || { echo "go.sum must not exist"; exit 1; }
	@test ! -d vendor || { echo "vendor/ must not exist"; exit 1; }
	@if grep -Eq '^[[:space:]]*require([[:space:]]|\()' go.mod; then \
		echo "the library must not require third-party modules"; exit 1; \
	fi
	@cd cmd && test ! -e go.sum || { echo "cmd/go.sum must not exist"; exit 1; }
	@cd cmd && if grep -Eq '^[[:space:]]*require[[:space:]]+[^(]' go.mod; then \
		echo "the CLI must not require third-party modules"; exit 1; \
	fi

offline:
	GOPROXY=off $(GO) build ./...
	GOPROXY=off $(GO) test -count=1 ./...
	cd cmd && GOPROXY=off $(GO) test -count=1 ./...
	cd cmd && GOPROXY=off $(GO) build -o /dev/null .
```

Notes:

* `cd cmd && go build ./...` would write `cmd/cmd`; use `-o /dev/null` or
  `go test` (which compiles the package) instead.
* `go test` for the root does not see `cmd` (nested module), hence both.
* The `deps-check` `grep` must allow the `replace` directive in `cmd/go.mod`
  and must not treat the `require github.com/malivvan/binco v1.0.0` line as a
  third-party module. Use a precise check: parse `go.mod` with `go mod edit
  -json` and assert that every require path is the local module path
  (`github.com/malivvan/binco` in `cmd`, none in root). A shell `grep` is a
  fallback; prefer `go mod edit -json` with a tiny Go test in `internal/` if
  the parsing gets complicated.
* A cleaner alternative is a Go test in the root (for example
  `internal/doccheck` or a new `internal/modcheck`) that reads both `go.mod`
  files and asserts the module graph. That avoids shell portability issues on
  Windows. Choose one implementation; the plan recommends a Go test because
  the repository values cross-platform CI.

### Implementation steps

1. **`Makefile`** — add `offline` and `deps-check` to `.PHONY` and to the
   command list. Use `$(GO)` and run from the repository root.
2. **CI** — add an `offline` job (or a step in the existing `Test` job, but a
   separate job makes failures readable):
   ```yaml
   offline:
     name: Offline / no dependencies
     runs-on: ubuntu-latest
     steps:
       - checkout
       - setup-go (go.mod)
       - run: make deps-check
       - run: make offline
   ```
   Add it to the release job's `needs` list so a release cannot be published
   with a dependency regression.
3. **Optional Go check** — if implementing `internal/modcheck`, add a small
   test that:
   * reads `go.mod` and `cmd/go.mod`;
   * parses the module graph (`golang.org/x/mod/modfile` is forbidden, so use
     `go mod edit -json` or a minimal parser);
   * asserts the root has no `require`, and `cmd` requires only
     `github.com/malivvan/binco` (with `replace => ..`);
   * asserts `go.sum`/`vendor` are absent.
   Run it from the normal test suite so local runs catch it too.
4. **Docs** — AGENTS §2 add `make offline deps-check`; §12 add the CI job to
   the table. README §2 (requirements) mention the guarantee is enforced in CI.
   `CHANGELOG.md` (Added under CI, if the project records it).

### Acceptance

```bash
make deps-check
make offline
```

* Both commands pass from a clean checkout with `GOPROXY=off`.
* Adding a transient third-party import or a `go.sum` makes `deps-check` or
  `offline` fail.
* The CI job is present and listed in the release dependencies.

### Risks

* `GOPROXY=off` still allows a module already present in the module cache;
  `deps-check` is the structural guard. Run `go clean -modcache` in CI before
  the offline job if the runner's cache could hide a dependency.
* Do not make `deps-check` fail on the `require github.com/malivvan/binco`
  line in `cmd/go.mod`; the replace is intentional.

---

## REL-15 — Make the release publish atomic and verifiable

### Goal

Do not publish a GitHub release until every CLI artifact has been built and
uploaded, and publish checksums with the archives.

### Current behaviour and evidence

`.github/workflows/ci.yml`:

* `release` runs `gh release create "$GITHUB_REF_NAME" ...` and depends on the
  test jobs.
* `release-cli` depends on `release`, builds the 14 targets, uploads the
  archives.
* If `release-cli` fails, the tag's release is already public with no binaries.
* No checksums are generated.

### Chosen design

Use a **draft release** and publish it only after the artifacts are uploaded:

1. `release` creates a draft release:
   `gh release create "$GITHUB_REF_NAME" --draft --generate-notes --verify-tag`.
2. `release-cli` (depends on `release`) builds the archives and
   `checksums.txt`, uploads them with `gh release upload`, and only then runs
   `gh release edit "$GITHUB_REF_NAME" --draft=false`.
3. If the build or upload fails, the draft is invisible; rerunning the job
   repairs it. A human can also delete the draft.

Add a checksum step:

```bash
(cd dist && find . -maxdepth 1 -type f ! -name 'checksums.txt' -print0 \
  | sort -z | xargs -0 sha256sum > checksums.txt)
gh release upload "$GITHUB_REF_NAME" dist/* --clobber
```

### Implementation steps

1. **`.github/workflows/ci.yml` `release` job** — add `--draft`.
2. **`release-cli` job** — add the checksum step before upload; after the
   uploads, add `gh release edit "$GITHUB_REF_NAME" --draft=false`.
   Ensure `permissions: contents: write`.
3. **Makefile** — optional `cli-checksums` target:
   ```make
   cli-checksums:
   	@cd dist && find . -maxdepth 1 -type f ! -name 'checksums.txt' -print0 \
   	  | sort -z | xargs -0 sha256sum > checksums.txt
   ```
   Use it from CI so the format is testable.
4. **Tests/validation** — a local dry run with a temporary `dist/`:
   * build two archives with `make cli-release`;
   * run `make cli-checksums`;
   * assert every archive appears exactly once and the file is sorted.
   This can be a small shell check in the Makefile or a Go test; the plan
   recommends a Makefile target with a comment because it is release tooling.
5. **Docs** — AGENTS §12 release checklist: draft creation, artifact build,
   checksum upload, publish; README §7.11 release paragraph mention
   `checksums.txt`; `CHANGELOG.md` (Changed under CI/release).
6. **Release checklist** — add "verify the release is no longer a draft and
   that `checksums.txt` is attached" to AGENTS §12.

### Acceptance

Manual/CI:

* Simulating a failed `release-cli` leaves the release as a draft (no public
  tag release without binaries).
* A successful run publishes the release with every archive plus
  `checksums.txt`.
* `sha256sum -c checksums.txt` succeeds in the downloaded artifact directory.

### Risks

* `gh release edit --draft=false` must run only after all uploads; put it last.
* The checksum file must not include itself; the `! -name` filter handles that.
* Keep the release notes generation on the draft creation.

---

## REL-16 — Resolve the reserved errors before the API freezes

### Goal

Before v1.0 freezes the error surface, make the reserved errors accurate:
implement the schema-fingerprint check behind `ErrSchemaMismatch`, or remove it;
document `ErrNilInterface` correctly; and fix the stale `ErrUnsupportedArch`
description.

### Current behaviour and evidence

* `errors.go`:
  * `ErrSchemaMismatch` says "a payload whose schema fingerprint does not
    match the one the serializer was generated for", but no code raises it.
  * `ErrNilInterface` is unused; generated interface codecs encode nil as DTM
    0.
  * `ErrUnsupportedArch` says "a big-endian host, which package direct cannot
    serve", while README §10 says it is kept for compatibility and `direct`
    works on every byte order (only the bulk fast path is gated by
    `HostLittleEndian`).
* AGENTS §5 lists `ErrNilInterface`, `ErrSchemaMismatch`,
  `ErrUnsupportedArch`, `ErrUnsupportedIntSize` as reserved.
* Every generated struct has a `SchemaFingerprint` constant, but there is no
  runtime helper that stores/checks it.

### Chosen design (recommended)

Implement an **opt-in schema envelope** in the root and stream trees, and keep
the other two errors reserved with accurate docs.

Buffer API in `schema.go`:

```go
const SchemaFingerprintSize = 64 // ASCII hexadecimal SHA-256

// NewSchemaSerializer wraps s so every payload is prefixed by the 64-byte
// fingerprint. The fingerprint must be the generated SchemaFingerprint string.
// An invalid fingerprint panics with ErrWrongFormat at construction time.
func NewSchemaSerializer[T any](fingerprint string, s Serializer[T]) Serializer[T]
```

Wire format: 64 ASCII bytes (the hex string exactly as generated), then the
payload. This is a new, opt-in codec; it does not change any existing codec's
bytes. `ErrSchemaMismatch` is returned when the decoded prefix differs;
`ErrTruncated` when the input ends inside the prefix. `Skip` validates the
prefix and skips the payload; `Size` is 64 + payload size.

Streaming twin in `stream/schema.go` with the same API and bytes, using
`streamio.ReadFull`/`DiscardFixed` or a 64-byte buffer.

Keep `ErrNilInterface` and `ErrUnsupportedArch` reserved, but correct their doc
comments and the README/AGENTS text:

* `ErrNilInterface`: "reserved for custom codecs that cannot represent a nil
  interface; the generated codecs encode nil as DTM 0 and do not return it."
* `ErrUnsupportedArch`: "retained for compatibility; `direct` supports every
  byte order, and only the fixed-width bulk copy path is gated by
  `HostLittleEndian`."
* `ErrUnsupportedIntSize`: keep the existing doc ("host int neither 32 nor 64
  bits") and the reserved note.

### Implementation steps

1. **`schema.go`** (new, root) — implement the wrapper:
   * validate `fingerprint` with `len == 64` and `encoding/hex.DecodeString`;
     on failure `panic(fmt.Errorf("%w: ...", ErrWrongFormat))` (constructor
     programming error).
   * `Marshal`: `binco.CheckWrite(bs, 0, 64)` then copy; then `s.Marshal` into
     `bs[64:]`; return 64+n (panic `ErrWrongSize` if the payload count is wrong;
     see REL-11).
   * `Unmarshal`: `if len(bs) < 64 { return zero, 0, ErrTruncated }`; compare
     `string(bs[:64])`; mismatch -> `fmt.Errorf("%w: want %s, got %s",
     ErrSchemaMismatch, fingerprint, bs[:64])`; decode payload from `bs[64:]`;
     return `64+n`.
   * `Size`: `SchemaFingerprintSize + s.Size(v)`.
   * `Skip`: validate the prefix, then `s.Skip(bs[64:])`; return 64+n.
   * Add doc comments and a package-level example in README.
2. **`stream/schema.go`** (new) — mirror with `stream.Reader`/`stream.Writer`;
   read exactly 64 bytes with `streamio.ReadFull`, validate, then delegate.
   `Skip` reads and validates the prefix before `DiscardFixed`/payload skip.
3. **`errors.go`** — update the three doc comments as above. Do not remove the
   exported names; they are already documented as stable.
4. **Tests** —
   * `schema_test.go` (root): round trip; exact bytes = fingerprint + payload;
     wrong fingerprint -> `ErrSchemaMismatch`; short prefix -> `ErrTruncated`;
     `Size`/`Skip` agreement; invalid fingerprint panics with
     `ErrWrongFormat`; a generated `SchemaFingerprint` constant round-trips.
   * `stream/schema_test.go`: the same through a `bytes.Reader`/`bufio`;
     cross-tree parity (encode buffer, decode stream and vice versa).
   * `stream/golden_test.go`: add a schema-envelope row (assuming the table's
     shape can hold it; otherwise a dedicated parity test).
   * A test that a payload written by the unwrapped serializer does not decode
     as the wrapped one and vice versa.
5. **Generated-code integration** — document how to use the generated constant:
   ```go
   var OrderCodec = binco.NewSchemaSerializer(OrderSchemaFingerprint, OrderBinco)
   ```
   Add this to README §4.3/§7.4 and the `SchemaFingerprint` generator test
   (`emitter/schema_test.go`) as a doc assertion, or add a compiled fixture
   that wraps a generated serializer.
6. **Docs** — README §4.3 (schema fingerprint), §7.4 (generated constant),
   §8.1 (package guide), §10 (error table), §13.12 (compatibility), AGENTS §5
   and §6 (schema rules). `CHANGELOG.md` (Added/Fixed).

### Acceptance

```bash
go test ./... -run 'Schema|Golden' -count=1
go test ./stream/... -run Schema -count=1
make doc-check
```

* `NewSchemaSerializer` produces and validates the envelope in both trees.
* `ErrSchemaMismatch` is reachable and documented.
* `ErrNilInterface`/`ErrUnsupportedArch` docs match reality; no code path
  claims a big-endian restriction that does not exist.
* Existing payloads are unaffected (the envelope is opt-in).

### Risks

* The fingerprint is 64 ASCII bytes; do not decode it to 32 binary bytes
  unless the plan and docs are updated together. ASCII keeps it aligned with
  the generated constant and is easy to inspect.
* Do not change `SchemaFingerprint` generation; this task only adds a consumer.
* If the team decides not to add a new API, the alternative is to remove
  `ErrSchemaMismatch` before v1.0. Choose one; do not leave it reserved.

---

## REL-17 — Benchmark the documented performance properties

### Goal

Add benchmarks that make the README's zero-allocation, bulk-path and streaming
buffer claims measurable, and add an allocation assertion so a regression is
visible without a human watching a stopwatch.

### Current behaviour and evidence

* There is no `func Benchmark...` in the repository.
* README §6.17 ("Zero-allocation encoding") and §12 ("Performance guide")
  describe the intended shape: reuse a buffer, `Size` is exact, fixed-width
  slices use the bulk path, and the streaming adapters are slow but
  allocation-free when buffered.
* `internal/fixedwidth` and `value/unmarshalFixedSlice` implement the bulk
  path; `stream.Encoder`/`Decoder` own a `bufio` buffer.

### Chosen design

Add benchmarks in the package that owns the behavior, plus a small allocation
test:

* `value/bench_test.go`:
  * `BenchmarkSliceMarshalFixedWidth` / `BenchmarkSliceUnmarshalFixedWidth`
    with `scalar.Int32` and 1,024 elements, `b.ReportAllocs()`.
  * `BenchmarkSliceMarshalVariable` with `varnum.Int` for comparison.
  * `TestFixedWidthPathAllocations`: build the slice and a destination buffer
    once, then `testing.AllocsPerRun(1000, func(){ ... })` must be 0 for the
    decode path (the result may allocate the slice; measure the `Skip` or a
    preallocated decode helper separately if needed; document what is
    measured).
* `direct/bench_test.go`:
  * `BenchmarkStringUnmarshal` (view) and `BenchmarkByteSliceUnmarshal`
    (view); `ReportAllocs` should be 0.
* `stream/bench_test.go`:
  * `BenchmarkEncodeTo`/`BenchmarkDecodeFrom` with a `bufio.Writer`/`bufio.Reader`
    over `io.Discard` / a bytes buffer; `ReportAllocs`.
  * `BenchmarkStreamAdapter` for `stream.NewWriter` one-byte writes to show the
    documented slow path (optional).
* Root `bench_test.go`:
  * `BenchmarkSizeAndMarshalReuse`: a simple struct encoded into a reused
    buffer; `ReportAllocs` 0 after warm-up.
  * `TestReuseBufferAllocations`: `math/rand`-free deterministic value;
    `AllocsPerRun` 0 for `AppendEncode(dst[:0], ...)` with a pre-grown `dst`.

Do not assert wall-clock speeds (flaky). Assert allocations where the README
claims zero, and keep the timings as informational output.

### Implementation steps

1. Add the benchmark files listed above. Use existing fixtures or local small
   types; avoid `internal/testdata` in benchmarks if it complicates imports.
2. Add a `Makefile` target:
   ```make
   bench:
   	$(GO) test -run='^$' -bench=. -benchmem ./...
   ```
3. Add a CI job (or a step in `Test`) that runs `make bench` on every push, or
   a scheduled job that stores the output as an artifact. Since benchmarks are
   noisy and slow, run them but do not gate on timing; the allocation tests are
   normal tests and gate.
4. Add the benchmark file paths and `make bench` to AGENTS §2/§9 and README
   §12 ("Benchmark the real shape" paragraph) or §15.
5. `CHANGELOG.md` (Added under testing/performance, if the project records it).

### Acceptance

```bash
go test -run TestReuseBufferAllocations -count=1 ./...
go test -run TestFixedWidthPathAllocations -count=1 ./value
go test -run '^$' -bench=. -benchmem ./...
make bench
```

* The zero-allocation tests pass on amd64 (and the code compiles on 386; do not
  assert 0 allocations on a platform where the runtime differs unless the
  claim is platform-independent).
* The benchmarks run and report allocations.
* No network, no sleeps, no timing assertions.

### Risks

* `testing.AllocsPerRun` includes the first call; warm up and avoid measuring
  code that must allocate the result (decoding into a fresh slice necessarily
  allocates). Measure `Skip`, preallocated buffers, or `Marshal` into a reused
  buffer.
* A benchmark that optimizes away the result should use a package-level sink or
  `b.StopTimer`.
* Do not turn performance into a flaky pass/fail gate.

---

## REL-18 — Make the type-coverage claim precise

### Goal

Resolve the mismatch between README §1's "Complete coverage of Go's type
system" and the generator's actual support. Add the missing serializable scalar
type (complex), and document the intentionally unsupported kinds with clear
generator errors.

### Current behaviour and evidence

* `emitter/classifier/kind.go` `PrimitiveType` covers bool, integers, floats,
  string; it excludes `complex64`, `complex128` and `uintptr`.
* `emitter/scanner/parsers.go` `PrimitivePattern` has the same list.
* `emitter/names.go` `Of` has no cases for complex; `classifier` classifies
  `chan`, `func`, `unsafe.Pointer` as unsupported.
* README §1 claims "Complete coverage of Go's type system"; the generator
  rejects complex, `uintptr`, `chan`, `func` and `unsafe.Pointer`.
* `binco.Signed`/`Unsigned`/`Integer*` are integer constraints; complex has no
  codec.

### Chosen design

Add `complex64`/`complex128` codecs and generator support; keep `uintptr`,
`chan`, `func` and `unsafe.Pointer` intentionally unsupported and document them
explicitly.

Complex wire format (fixed width, little-endian, real then imaginary):

* `complex64`: 8 bytes = float32 real bits + float32 imaginary bits.
* `complex128`: 16 bytes = float64 real bits + float64 imaginary bits.
* No varint form: complex values are fixed-width. `num=` does not apply; a
  `num=raw` on a complex field is a no-op or an error (choose and document; the
  recommended choice is to ignore the numeric encoding for complex because
  there is only one valid encoding, and to document it).
* `FixedWidth()` returns 8/16 so slices can use the bulk copy path on a
  little-endian host.

`uintptr` is not serialized because it is a host-sized address whose numeric
value is not meaningful across processes; `chan`/`func`/`unsafe.Pointer` are
not data. Document this in a "Supported types" table and keep the generator
error explicit rather than a confusing name error.

### Implementation steps

1. **`scalar/complex.go`** (new):
   ```go
   var Complex64 = c64Codec{}
   var Complex128 = c128Codec{}
   ```
   Implement `Marshal`, `Unmarshal`, `Size`, `Skip`, `FixedWidth` using
   `math.Float32bits`/`Float64bits` and `le.Put32`/`Put64`/`Get32`/`Get64` (or
   the existing `putLE32`/`readLE32` helpers). Write real then imaginary.
   Add tests in `scalar/numbers_test.go` or `scalar/complex_test.go`:
   round trip, exact bytes (`complex64(1+2i)` -> `00 00 80 3f 00 00 00 40`),
   truncation, `FixedWidth`, `Skip`.
2. **`stream/scalar/complex.go`** (new): the same via `lew.Write32/Write64` and
   `lew.Read32/Read64`; `Skip` via `lew.Skip*`. Add stream tests and a golden
   parity row (`stream/golden_test.go`).
3. **`direct/complex.go`** (new) and **`stream/direct/complex.go`** (new):
   optional but recommended for parity with "every scalar is available" in
   README §8.5. Implement views that write/read the same 8/16 bytes; or map
   generator complex fields to `scalar.Complex*` even in unsafe mode and
   document that `direct` has no complex view. The plan recommends adding the
   views so the package guide stays true.
4. **`classifier/kind.go`** — add `reflect.Complex64`/`reflect.Complex128` to
   `PrimitiveType` (do not add `uintptr`). This automatically makes
   `DefinedBasicType` accept `type C complex128` and `BasicType`/`typename`
   handle it.
5. **`emitter/scanner/parsers.go`** — add `complex64|complex128` to
   `PrimitivePattern`; add scanner tests (`parsers_test.go`,
   `fuzz_test.go` seeds).
6. **`emitter/modes.go`** — add `"complex64": ScalarPkg` and
   `"complex128": ScalarPkg` to `portableRules`; `DirectPkg` in `nativeRules`
   (or `ScalarPkg` if you skip direct views; be consistent with step 3).
   `hybridRules` inherits.
7. **`emitter/names.go` (`Of`)** — add `complex64`, `complex128` to the switch
   that upper-cases the type name (like `float64`/`float32`).
8. **`emitter/typename/names.go`** — `primitiveTypeCompleteName` must handle
   complex; it uses `t.String()`/a map, so add the names where the primitive
   set is enumerated. Check `BaseTypeCompleteName` for `type C complex128`.
9. **Generator tests** — `emitter/generator_kinds_test.go` / `names_test.go`:
   a struct with `complex64`/`complex128` fields generates
   `scalar.Complex64`/`Complex128` in safe mode and `direct.Complex*` in unsafe
   mode; a defined `type C complex128` works; compile/run the fixture (REL-08)
   and check `Size`/golden bytes.
10. **Unsupported kinds** — add a small `Supported types` section to README §1
    (or §5) and a table in §7.5/§7.10:
    * supported: bool, integers (not `uintptr`), floats, complex, string,
      `[]byte`, arrays, slices, maps, pointers, `time.Time`, defined types,
      interfaces, versions;
    * intentionally unsupported: `uintptr` (address, not portable),
      `chan`, `func`, `unsafe.Pointer` (not data).
    Update the §1 heading paragraph to say "Complete coverage of Go's
    serializable type system" and link the table.
    Improve `emitter` errors: `BuildDefinedType`/`BuildStructType` already
    return `NewUnsupportedTypeError`; ensure the message names the kind (for
    `chan`/`func`/`unsafe.Pointer`) and add tests for each rejected kind in
    `emitter/classifier/kind_test.go` / `emitter/generator_kinds_test.go`.
11. **Docs** — README §1, §5 (choosing codecs), §8.3 (scalar list),
    §8.5 (direct list), §13.4 (fixed-width wire format; document complex
    ordering), AGENTS §4.3/§7 and `CHANGELOG.md` (Added/Changed).

### Acceptance

```bash
go test ./scalar/... ./stream/scalar/... ./direct/... ./stream/direct/... -count=1
go test ./emitter/... -run 'Complex|GeneratedCodeCompiles' -count=1
GOARCH=386 go test ./...
make doc-check
```

* `complex64`/`complex128` round-trip in buffer and stream, with documented
  golden bytes and the bulk path on little-endian hosts.
* The generator emits `scalar.Complex*`/`direct.Complex*` and compiles.
* `uintptr`, `chan`, `func`, `unsafe.Pointer` produce a clear unsupported-type
  error and are named in the README table.
* README no longer claims support it does not have.

### Risks

* Complex literals in tests are deterministic; use `complex(1, 2)`.
* The memory layout of complex values is real then imaginary in Go, but the
  codec must still write explicit little-endian halves; do not cast the whole
  value to bytes for the non-bulk path.
* If direct complex views are skipped, the generator must not map complex to
  `direct` in unsafe mode; use `scalar` in both modes and document the
  exception. Pick one and keep the mode tests in sync.

---

## 6. Cross-cutting documentation and changelog map

Every task adds a `CHANGELOG.md` entry under `Unreleased` in the appropriate
section (`Added`, `Changed`, `Fixed`). The following table is a checklist for
the docs that must be true at the end:

| Area | README | AGENTS |
|------|--------|--------|
| Budgets (REL-01) | §4.5, §6.12, §8.4, §8.9, §10, §11 | §4.5, §7 |
| CLI generics (REL-02) | §7.11 (type keys, references, example), §14 | §7, §13 |
| CLI matrix (REL-03) | §7.11 release paragraph | §2, §12 |
| Depth guard (REL-04) | §4.4, §7.6, §10, §11 | §4.5, §7 |
| Unresolved serializers (REL-05) | §7.3, §7.10, §10 | §5, §7 |
| Stdlib types (REL-06) | §7.5, §7.10 | §7 |
| Underlying time (REL-07) | §7.3, §7.10 | §7 |
| Mode compile tests (REL-08) | §7.9 | §9 |
| CLI check (REL-09) | §7.10, §7.11 | §2, §12 |
| Stream helpers (REL-10) | §8.9, §9 | §3, §4.3 |
| Size contract (REL-11) | §4.1, §4.5 | §4.1, §5 |
| Stream fuzzing (REL-12) | (none required) | §9 |
| README examples (REL-13) | §15 | §9, §10 |
| Offline CI (REL-14) | §2 | §2, §12 |
| Atomic release (REL-15) | §7.11 | §12 |
| Reserved errors (REL-16) | §4.3, §7.4, §8.1, §10, §13.12 | §5, §6 |
| Benchmarks (REL-17) | §12, §15 | §2, §9 |
| Complex/coverage (REL-18) | §1, §5, §8.3, §8.5, §13.4 | §4.3, §7 |

`make doc-check` must pass after each docs change. If a new exported symbol is
mentioned in the README/AGENTS, it must be exported and documented; if a
symbol is removed, update the retired-name list in `internal/doccheck` instead
of leaving stale text.

---

## 7. Suggested commit sequence

Each line is a self-contained commit (or a small series) that leaves the tree
green:

1. `fix(emitter): reject fields without a generated serializer` (REL-05)
2. `fix(emitter): validate WithUnderlyingTime` (REL-07)
3. `feat(emitter): map standard-library defined types` (REL-06)
4. `test(emitter): compile generated code in every mode` (REL-08)
5. `feat(binco): bound generated interface recursion` (REL-04)
6. `fix(binco): enforce the Size/Marshal contract in convenience encoders` (REL-11)
7. `feat(binco): add per-decode budgets` (REL-01)
8. `feat(stream): complete the helper parity` (REL-10)
9. `feat(scalar): add complex codecs and clarify supported types` (REL-18)
10. `feat(cmd): support generic instantiations` (REL-02)
11. `feat(cmd): add the -check mode` (REL-09)
12. `test(stream): fuzz every streaming codec family` (REL-12)
13. `test(docs): execute the README examples` (REL-13)
14. `build(ci): enforce offline builds` (REL-14)
15. `test: add performance benchmarks and allocation guards` (REL-17)
16. `feat(binco): add the schema envelope and fix reserved error docs` (REL-16)
17. `build(ci): publish the CLI matrix from one source of truth` (REL-03)
18. `build(ci): make releases atomic and checksummed` (REL-15)

If a task has a prerequisite not yet landed, keep the prerequisite commit first
(for example REL-06 before REL-05's stdlib guard, REL-08 before the template
work).

---

## 8. Final verification (definition of done)

After all selected tasks:

```bash
gofmt -l .                          # must print nothing
go vet ./...
go test ./...
go test -race ./...
GOARCH=386 go test ./...
make doc-check
make cli-vet cli-test
make cli-race
make portable-quick
golangci-lint run --build-tags=fuzz
GOPROXY=off go build ./... && GOPROXY=off go test ./...
cd cmd && GOPROXY=off go build -o /dev/null . && GOPROXY=off go test ./...
```

Also check:

* `git diff --check` is clean.
* Only intended files changed; no `coverage.out`, `*.test`, `cmd/cmd`, `dist/`
  or scratch files are staged.
* `CHANGELOG.md` has an entry for every user-visible change.
* `README.md` and `AGENTS.md` describe every new command, error, limit,
  option and codec.
* The wire format of existing codecs did not change; new opt-in codecs
  (schema envelope, complex) have golden vectors in both trees.
* Every new exported identifier has a doc comment and is covered by a test.
* A generated-code compile test runs in every mode.
* The release checklist in AGENTS §12 matches the workflow: draft release,
  artifact build, checksums, publish.

When this plan is complete, `RELEASE.md` is removed; this file is the single
record of the v1.0.0 implementation work.

---

## 9. Quick reference: new public surface introduced by this plan

| Symbol | Package | Task |
|--------|---------|------|
| `ErrBudgetExceeded` | `binco` | REL-01 |
| `Budget`, `NewBudget` | `binco` | REL-01 |
| `BudgetUnmarshaler[T]`, `BudgetSkipper` | `binco` / `stream` | REL-01 |
| `UnmarshalBudget`, `SkipBudget`, `DecodeBudget` | `binco` / `stream` | REL-01 |
| `instances` directive key, `Instance` | `cmd` (internal) | REL-02 |
| `cli-targets`/`cmd/targets.txt` | build | REL-03 |
| `DepthCounter` | `binco` | REL-04 |
| `ErrNoSerializer` | `emitter` | REL-05 |
| stdlib defined-type mapping | `emitter` (internal) | REL-06 |
| `-check` | `cmd` | REL-09 |
| `stream.Marshal`, `stream.MarshalTyped` | `stream` | REL-10 |
| `stream/value.MarshalByteSlice`, `SizeByteSlice`, `SkipByteSlice` | `stream/value` | REL-10 |
| `stream/scalar.SkipInteger8/16/32/64` | `stream/scalar` | REL-10 |
| `NewSchemaSerializer`, `SchemaFingerprintSize` | `binco` / `stream` | REL-16 |
| `scalar.Complex64/Complex128`, `direct.Complex64/Complex128` | `scalar`, `direct` (and stream twins) | REL-18 |

This table is a reminder, not a substitute for the doc-comment and docs update
steps in each task.



---

## Progress Log

- [x] REL-05 — unresolved field serializers are rejected by `AddStruct`.
- [x] REL-06 — standard-library defined types are auto-generated as
  `AddDefinedType` serializers (`time.Duration`, `time.Month`, `time.Weekday`,
  `os.FileMode`/`fs.FileMode`).
- [x] REL-07 — `WithUnderlyingTime` requires a `time.Time`-convertible type.
- [x] REL-10 — streaming helper parity: `stream.Marshal`/`MarshalTyped`,
  `stream/value.MarshalByteSlice`/`SizeByteSlice`/`SkipByteSlice`, and
  `stream/scalar.SkipInteger8/16/32/64`.
- [x] REL-08 — `TestGeneratedCodeCompilesInEveryMode` builds the generated
  fixture in the safe, unsafe, notunsafe and streaming modes (including the
  stream+mode combinations).
- [x] REL-04 — generated interface/`any` serializers carry a
  `*binco.DepthCounter` and guard Marshal/Unmarshal/Size/Skip; fragment tests
  and the all-mode compile test pass.
- [x] REL-11 — `Encode`, `Marshal`, `MarshalTyped`, `stream.Encode` and
  `stream.EncodeTo` verify the `Size`/`Marshal` contract with
  `binco.ErrWrongSize`; the ptrmap fixtures marshal directly where they
  intentionally exercise an unwrapped codec.
- [x] REL-10 — streaming helper parity implemented and committed.
- [x] REL-14 — `make offline` and `make deps-check` exist and are wired into CI.
- [x] REL-03 — `cmd/targets.txt` is the single CLI target matrix, used by
  `make cli-portable` and the release job.
- [x] REL-15 — the release is created as a draft, checksummed, uploaded and only
  then published.
- [x] REL-01 — `binco.Budget`/`ErrBudgetExceeded`, optional
  `BudgetUnmarshaler`/`BudgetSkipper` interfaces, `DecodeBudget` helpers in both
  trees, budget accounting in the value/direct containers and generated
  struct/defined-type codecs, plus nested-element and byte tests.
- [x] REL-10 — streaming helper parity implemented and tested.
- [x] REL-18 — complex64/complex128 codecs in scalar, direct and streaming
  twins, classifier/scanner/generator support, tests and CHANGELOG entry.
- [x] REL-02 — repeatable `instances=TypeRef[:Name]` type directive, generic
  declaration validation, per-instance rendering and tests.
- [x] REL-09 — `-check` read-only mode with missing/up-to-date/stale handling,
  conflict checks, help flag and end-to-end tests.
- [x] REL-12 — streaming fuzz targets for scalar, direct, ptrmap and typeid,
  CI matrix and AGENTS table updated.
- [x] REL-13 — `internal/docexamples` compiles/runs complete README programs,
  compares annotated output, allowlists non-standalone blocks, and is wired into
  `make examples` and the Docs job.
- [x] REL-14 — `make offline`/`make deps-check`, CI job, and AGENTS/README
  documentation.
- [x] REL-17 — benchmarks and allocation tests for the buffer, bulk-slice,
  zero-copy and streaming paths; `make bench` documented.
- [x] REL-16 — opt-in schema envelope (`NewSchemaSerializer`) in both trees,
  `ErrSchemaMismatch` reachable, and corrected `ErrNilInterface`/
  `ErrUnsupportedArch` docs.
- [x] REL-03 — `cmd/targets.txt` drives `make cli-portable`, the CI
  `CLI portability` job and the release job; README/AGENTS document the matrix.
- [x] REL-15 — draft release, archive checksums, upload-then-publish ordering,
  and the AGENTS release checklist.
