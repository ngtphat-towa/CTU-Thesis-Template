# Testing

- **Unit** (`go test ./...`): config schema/round-trip (incl. Vietnamese
  UTF-8), validators on fixture projects, environment detection with
  mocked dependencies, template manager, document diagnostics.
- **Template integrity** (`internal/assets`): embedded tree completeness +
  real Typst compiles (en, vi, missing-locale fallback), skipped with an
  explicit NOT RUN message when `typst` is absent, never reported as passed.
- **Integration** (`tests/integration`): golden workflow create → check
  (compile step off) → build in temp dirs, both languages; the build step
  is logged NOT RUN (not failed) when Typst is unavailable.
- **Smoke** (`task smoke`, manual/local): build the binary, scaffold a temp
  project with `new --no-input`, and assert key files exist. Smoke is not
  part of `task ci` or CI.
- **Installer gates** (CI only): shellcheck on `scripts/install.sh` (Linux
  job) and a PowerShell parser check of `scripts/install.ps1` (Windows job).
- **CLI tests** run commands in-process asserting `(exit, stdout, stderr)`.
- **Docs QA:** `task docs:check` (strict build + internal-link/parity/base-path/llms
  checks); external links only on schedule (see [CI/CD](ci-cd.md)).

Gate: `task ci` = fmt-check, vet, tests, template verify, and a coverage gate
over the internal packages (`task coverage:gate`, enforced in CI with minimum
statement and block coverage thresholds; profile is atomic mode over
`./internal/...`). `task coverage` only reports the profile total.
CI ordering note: in `ci.yml`, `task ci` runs before the Typst setup step, so
its embedded compile subtests skip there; a dedicated `template:verify` step
then reruns them with Typst 0.12.0 installed.
