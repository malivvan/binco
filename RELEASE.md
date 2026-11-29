# v1.0.0 Release Task Candidates

These are evidence-based functionality gaps to consider for the first stable
release. Each item is independent and can be selected for implementation.

- [ ] **REL-01 — Add aggregate decode budgets.** Individual lengths are bounded
  against available input and zero-byte containers have a cap, but nested
  containers have no shared total-size or element budget. The README calls this
  out as a limit of validation (§6.12). Add an opt-in per-decode budget usable
  by both buffer and stream codecs, with tests for nested values exceeding it
  and documentation of its scope.

- [ ] **REL-02 — Support concrete generic instantiations in the CLI.** The CLI
  currently rejects every directed generic type declaration
  (`cmd/scan.go:172-173`) and tells users to declare a concrete alias, while
  type references elsewhere accept generic instantiations. Allow users to
  request serializers for concrete instantiations, test generated code through
  the CLI end to end, and document which generic cases are supported.

- [ ] **REL-03 — Define and verify the CLI release platform matrix.** The
  release workflow says it publishes binaries for every library-supported
  target, but its artifact list contains only 14 OS/architecture pairs
  (`.github/workflows/ci.yml:298-353`), whereas the portability job builds all
  Go targets. State the actual CLI support matrix and align the release
  description, build list, and a CI check so published assets match that
  contract.
