# Testing

- **Unit** (`go test ./...`): config schema/round-trip (incl. Vietnamese
  UTF-8), validators on fixture projects, environment detection with
  mocked dependencies, template manager, document diagnostics.
- **Template integrity** (`internal/assets`): embedded tree completeness +
  real Typst compiles (en, vi, missing-locale fallback), skipped with an
  explicit NOT RUN message when `typst` is absent, never reported as passed.
- **Integration** (`tests/integration`): golden workflow create → check →
  build in temp dirs, both languages.
- **CLI tests** run commands in-process asserting `(exit, stdout, stderr)`.
- **Docs QA:** `task docs:check` (strict build + internal-link/parity/base-path
  checks); external links only on schedule (see [CI/CD](ci-cd.md)).

Gate: `task ci` = fmt-check, vet, tests, template verify, and a coverage gate over the internal packages (`task coverage:gate`, enforced in CI).
Statement coverage is reported by `task coverage`; it is a floor to raise
per phase, not a vanity metric.
