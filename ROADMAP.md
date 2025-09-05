# CSVY (Go) — Roadmap

This is a living roadmap. PRs welcome!

## v0.2.x — Spec & Ergonomics
- **CLI polish**
  - `csvyctl validate <file>`: strict validation with non-zero exit on errors
  - `csvyctl dialect <file>`: print effective delimiter/header/etc.
  - `csvyctl schema <file>`: print schema fields as JSON
- **Dialect expansion**
  - Support: `quoteChar`, `escapeChar`, `skipInitialSpace`, `doubleQuote`, `lineTerminator`
  - `DecodeOption{ DialectOverride }` to set defaults when YAML is absent
- **Schema validation++**
  - `required`, `enum`, `minimum/maximum`, `pattern` (regex)
  - `primaryKey` uniqueness check
  - Structured errors: row/col/field/rule; `--json` mode in CLI
- **Examples & fixtures**
  - `examples/dialect-semicolon.csvy`
  - `examples/schema-types.csvy`
  - `examples/invalid-type.csvy` (expected errors)

## v0.3.x — Performance & Streaming
- **Streaming API**
  - `NewReader(r)` → `Meta()`, `Read()` rows
  - `NewWriter(w)` → `WriteMeta()`, `Write(row)`
- Memory reductions for large CSVY, zero-copy string slices where feasible
- Benchmarks (`bench_test.go`) and fuzz tests for parsers

## v0.4.x — Distribution & Quality
- **GoReleaser** for `csvyctl` (macOS arm64/amd64, Linux, Windows)
- `golangci-lint` in CI (lint, vet, staticcheck)
- docs: more examples; comparison with R `csvy`

## Backlog / Nice-to-have
- Round-trip YAML fidelity (key order/comments) via `yaml.Node`
- Pluggable type system (custom user types)
- Homebrew tap for `csvyctl`
