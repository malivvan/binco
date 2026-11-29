# Changelog

All notable changes to this project are documented in this file. The project
follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html); 1.0.0 is the
first stable release, and the wire format described in README §13 is frozen
from it.

## Unreleased

### Added

- The release workflow runs `go test -bench` before creating the draft release
  and appends a styled, collapsible benchmark table to the release body.

### Changed

- The `internal` helper subpackages (`le`, `lew`, `fixedwidth`, `streamio`,
  `importfix`, `modpath`) were merged into the single `binco/internal` package;
  the fixture types moved to `binco/internal/test`. Tiny files were folded into
  their package's main files.

### Changed

- The documentation and README-example tooling moved from the
  `internal/doccheck` and `internal/docexamples` packages into a single
  build-ignored `main.go`; `make doc-check` and `make examples` run it with
  `go run main.go ...`.

### Changed

- Test files with more than one underscore were merged into the matching
  `*_test.go` file (or renamed to a single-underscore name), reducing the number
  of test files without changing coverage. `TestBigEndianHost` now skips on
  little-endian hosts instead of using a build-tagged file.

### Changed

- The byte-slice options package moved from `config/byte_slice` to
  `config/bytes` (and `stream/config/byte_slice` to `stream/config/bytes`);
  the import alias remains `bslopts`.

### Changed

- The value package moved from `value/` to `values/` (and `stream/value/` to
  `stream/values/`): import `github.com/malivvan/binco/values`. The ptrmap
  package moved from `ptrmap/` to `pointer/`: import
  `github.com/malivvan/binco/pointer`. The varnum package moved from `varnum/`
  to `varint/`: import `github.com/malivvan/binco/varint`. The byte-slice
  options moved from `config/byte_slice` to `config/bytes`. The `scalar` package
  keeps its name.

### Changed

- The runtime option packages moved from `conf/` to `config/` (and
  `stream/conf/` to `stream/config/`): import
  `github.com/malivvan/binco/config/{array,byte_slice,map,slice,string}`. The
  package aliases (`arropts`, `bslopts`, `mapopts`, `slopts`, `stropts`) are
  unchanged.

### Changed

- Releases are created as drafts, checksummed (`checksums.txt`), uploaded, and
  published only after every CLI archive exists, so a failed build cannot leave
  a public release without binaries.

### Added

- `cmd/targets.txt` is the single source of truth for the CLI release matrix;
  `make cli-portable` and a CI job build exactly those 14 pairs, and the release
  job reads the same file.

### Added

- `binco.NewSchemaSerializer` and `stream.NewSchemaSerializer`: an opt-in
  64-byte ASCII fingerprint envelope that returns `binco.ErrSchemaMismatch` when
  a payload was written for a different schema. The reserved-error docs for
  `ErrNilInterface` and `ErrUnsupportedArch` now match the code.

### Added

- Benchmarks (`make bench`) for the buffer, fixed-width bulk-slice, zero-copy
  and streaming paths, with allocation tests for the steady-state zero-allocation
  claims.

### Added

- `make offline` and `make deps-check`, plus a CI job, enforce the documented
  no-network/no-third-party-dependency guarantee for the library and the CLI.

### Added

- `make examples` and `internal/docexamples` compile and run every complete
  README program and compare its documented output; non-standalone snippets are
  allowlisted with a reason.

### Added

- Fuzz targets for `stream/scalar`, `stream/direct`, `stream/ptrmap` and
  `stream/typeid`, matching the buffer families; the CI fuzz matrix and
  AGENTS table list them.

### Added

- CLI flag `-check`: renders the generated file, compares it byte for byte with
  the committed file, writes nothing, and exits nonzero when a file is stale or
  missing.

### Added

- CLI support for concrete generic instantiations:
  `//binco:instances=Pair[int,string]:PairIntString` on a generic struct or
  defined type generates a serializer for each listed instantiation.

### Added

- `complex64` and `complex128` codecs in `scalar`, `direct` and their streaming
  twins, plus generator support. The wire format is real then imaginary, both
  little-endian IEEE 754; `uintptr`, `chan`, `func` and `unsafe.Pointer` remain
  intentionally unsupported.

### Added

- Streaming helper parity: `stream.Marshal`/`MarshalTyped`,
  `stream/values.MarshalByteSlice`/`SizeByteSlice`/`SkipByteSlice`, and
  `stream/scalar.SkipInteger8/16/32/64`.

### Added

- Opt-in per-decode budgets: `binco.NewBudget`, `binco.ErrBudgetExceeded`,
  `binco.DecodeBudget`, `binco.UnmarshalBudget`/`SkipBudget` (and the `stream`
  equivalents) cap the total decoded bytes and container elements across nested
  codecs, including generated structs and defined types.

### Added

- Generator support for the standard-library defined types `time.Duration`,
  `time.Month`, `time.Weekday` and `os.FileMode`: a field of one of those types
  now gets a generated defined-type serializer automatically.

### Fixed

- `emitter.AddStruct` rejects a field whose named type has no generated
  serializer instead of emitting an undefined `<Type>Binco` reference.
- `stopts.WithUnderlyingTime` rejects a type that is not convertible to and from
  `time.Time` instead of generating uncompilable code.

### Added

- The CLI help (`binco --help`) now documents the complete `//binco:` comment
  format: lexical rules, the package/type/field scopes, every key and its
  generated option, values and aliases, type references and examples.
- CLI flag `-scan`, a read-only audit mode that finds imports of common
  encodings (JSON, gob, XML, YAML, MessagePack, CBOR, protobuf, ...) binco
  could replace and prints a detailed, grouped report with per-import use
  counts.
- CLI flag `-dry-run`, which runs the whole pipeline but reports what would be
  written instead of touching the filesystem (no output, no failure dump, no
  kept generator even with `-debug`, and `-mod=readonly` for the go tool), and an
  aligned per-package summary table at the end of every run.
- The CLI's `-debug` only keeps the temporary generator and continues after a
  failing package; verbose logging moved to the new `-verbose` flag.
- The `binco` CLI, implemented by the `cmd` main package, generates serializers
  from `//binco:` comments attached to the package clause, type declarations
  and struct fields. It renders the usual `emitter.Generator` program, runs it,
  and writes `binco.gen.go` in each package; `--debug` keeps the temporary
  program for inspection. Build it from a checkout with `make cli-build` (or
  `cd cmd && go build -o ../binco .`), or use a release binary. CI tests the
  CLI and publishes static binaries with every release.

### Changed

- `RELEASE.md` references the generic-type check and the `release-cli` target
  list by symbol and job name instead of drifting line numbers.
- The README CLI reference now lists `-version` and `-h`/`-help`, and its
  logging, read-only and summary wording matches the standard flag parser and
  console logger.
- `internal/doccheck` precompiles its retired-name matchers and uses `strconv`
  for number parsing, removing per-run regular-expression construction.
- Ignore and clean the Windows build artifacts too (`binco.exe`,
  `cmd/cmd.exe`, `*.test.exe`), and document the CLI check command without a
  bare `go build ./...`, which would leave `cmd/cmd` behind.
- Every exported package-level identifier now has a doc comment: the
  `testdata` fixtures and the `genopts` generator-mode constants were
  the last gaps.
- The CLI's scan and selector model dropped unused state
  (`Package.ModuleDir`, `Type.HasFieldDirectives`, `TypeRef.IsZero` and
  `Mode.String`), decodes `go list` output straight into `pkgInfo`, and the
  console logger reads its verbosity under the same mutex it writes with.
- The CLI uses a small internal console logger and table printer instead of
  zerolog, so `cmd` has no third-party dependencies at all. The `-logfile` and
  `-loglevel` flags are removed: logging always goes to stderr, and `-verbose`
  enables debug events.
- The CLI uses the standard library `flag` package instead of cobra and pflag.
  It accepts the same single- and double-dash flags, `-h`/`--help` and
  `-version`, and no longer needs the pflag-specific spelling normalization.
- The runtime option packages moved from `config/` to `conf/` (and
  `stream/config/` to `stream/config/`): import
  `github.com/malivvan/binco/config/{array,byte_slice,map,slice,string}`. The
  package aliases (`arropts`, `bslopts`, `mapopts`, `slopts`, `stropts`) are
  unchanged. The generator's option packages stay under `emitter/config/`.
- The internal stream helper package moved from `internal/wireio` to
  `internal/streamio`. It is not public API; the exported behaviour of the
  streaming codecs is unchanged.
- Field directives are now written as trailing comments on the field's line
  (`Born time.Time //binco:time=secutc`); the scanner reads that comment first
  and still accepts a directive in the comment group above the field. Package
  and type directives stay on the line immediately above their declaration.
- The container package moved from `composite` to `value` (briefly `compose`,
  the `emitter.ValuePkg` rule): import `github.com/malivvan/binco/values` for
  `values.String`, `values.ByteSlice`, the slices, maps and pointers. The
  streaming flavour is `stream/value` and its customary alias in hand-written
  code is `wvalues`.
- The zero-copy package moved from `zerocopy` to `direct` (the
  `emitter.DirectPkg` rule): import `github.com/malivvan/binco/direct` for
  `direct.String`, `direct.ByteSlice`, the array codec and the fast scalars.
  The streaming flavour is `stream/direct` and its customary alias in
  hand-written code is `wdirect`.
- The streaming tree moved from `wirefmt` to `stream`: import
  `github.com/malivvan/binco/stream` for `stream.Decode`, `stream.NewReader`
  and the `Reader`/`Writer` interfaces, and the matching subpackages of
  `stream/` for each codec family. The buffer and stream trees still emit
  identical bytes.
- CLI builds are reproducible and stripped: `make cli-build` and the new
  `make cli-release` (used by the release job for every target) always pass
  `-trimpath -ldflags='-s -w'`.
- The generator package moved from `codegen` to `emitter`: import
  `github.com/malivvan/binco/emitter`, and its option and helper packages live
  under `emitter/...`. `codegen.Generator` and the other exported identifiers
  are now `emitter.*`.
- The CLI is a nested module (`cmd/go.mod`, module
  `github.com/malivvan/binco/cmd`). It has no third-party dependencies and
  replaces the library with `..`, so the library's `go.mod` stays
  dependency-free and has no `go.sum`. Build it from a checkout with
  `make cli-build` or `cd cmd && go build -o ../binco .`.
- The generator fixtures moved from `internal/test/` to `internal/test/`, so
  every package outside `internal/` belongs to the public API.
- The README and `binco --help` note that "binco" is short for BINary COdec.
- The `scripts/` directory is gone and the checks live where they are run:
  `make doc-check` runs the consistency test in `internal/doccheck`, and
  `make portable` / `make portable-quick` carry the cross-build matrix in the
  Makefile. The CI jobs call those Makefile targets.
- Coverage is uploaded to Codecov (with `CODECOV_TOKEN`) instead of Coveralls,
  and the README badge points at the Codecov dashboard.

### Fixed

- Generator failures no longer claim to keep the scratch directory when a
  normal or dry run removes it, the empty-output error includes the generator's
  stderr, and a build-constraint error names the file it came from.
- The CLI scanner honours the current build context (`go/build.MatchFile`), so
  files excluded by GOOS/GOARCH or build tags are no longer scanned; a type
  that exists only on another platform can no longer break generation.
- The fuzz CI matrix now runs `stream.FuzzStreamDecode`, which already existed
  and was documented in AGENTS.md but had no workflow entry.
- `make cli-release` creates the output directory before building, so
  `OUT=dist/binco` works from a clean checkout without a manual `mkdir`.
- The CLI reports the module version from its build info when no `-ldflags`
  version is set; release binaries keep the explicit tag.
- CI now runs the race detector and `golangci-lint` on the nested CLI module
  too (`make cli-race`, `make cli-lint`); previously only its build, vet and
  tests ran.
- Release binaries report the release tag instead of `devel`: `CLI_VERSION`
  feeds `-X main.version` into the stripped `-trimpath` build, and the release
  job passes the tag. Local builds default to `git describe`.
- `FuzzDTM` registered two fuzz functions, so the `Fuzz FuzzDTM` CI job
  panicked with `F.Fuzz called more than once` as soon as it started. It now
  registers one target that checks both the plain and the optional identifier.
- `emitter.AddTyped` declares the `<Type>DTM` constant its generated code
  reads. `AddStruct` + `AddTyped` and `AddStruct` + `AddTyped` +
  `AddInterface` now produce compiling code without an interface or versioned
  registration; a type registered twice still fails with
  `binco.ErrDuplicateDTM`.
