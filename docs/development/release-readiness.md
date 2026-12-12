# Release Readiness — CTU Thesis CLI v0.1.0 (2026-12-12)

CLI merged to `main` via PR #2 (merge `78a2dc3`); CI green on ubuntu/windows/macos
(run 48992518101). Documentation platform on `feat/docs-github-pages` → PR #3 to `dev`.
**Not yet done:** Pages enable (repo-admin action, see below), `dev → main` promotion,
and any release tag.

## Implemented capabilities

- **One canonical embedded template** (`internal/assets/templates/default/`, Go `embed`);
  Bash/PowerShell generator triplication and `starter-template/` removed (parity diff
  recorded during migration: only the intended Task 1.4 changes + dropped Makefile/build.ps1).
- **Commands:** `new`, `init`, `configure`, `setup`, `doctor`, `check`, `preview`, `build`,
  `guide`, `template status|upgrade`, `version` — all with help text + examples,
  `--no-input` non-interactive mode, exit codes 0/1/2.
- **`thesis.toml` schema v1** with Go validation (`internal/config`) and a Typst-side
  synthesis layer (`template/config.typ`, Typst `toml()` — verified on 0.12.0 incl.
  Vietnamese UTF-8, escaped quotes, unit conversion, missing-locale fallback).
- **Validation engine:** structure (+ `#include` targets), config, abstract
  placeholder/word-count, citations vs bibliography (label refs and code-fence `@` tokens
  correctly excluded), image resources, formatting preset, optional compile check;
  `--strict` promotes warnings.
- **Document:** `build` (config-validated, `output/thesis.pdf`), `preview` (single
  `typst watch` child, lockfile, graceful Ctrl-C).
- **Guide:** 19 topics × EN/VI embedded (`ctu-thesis guide [topic] [--lang]`).
- **Template v1.1:** commitment (cam đoan) page, second-language abstract page,
  per-chapter figure/table numbering (`Table 2.1…` matching rendered heading numbers),
  left-aligned table captions, running-title header off by default, config-owned
  citation style, inner-cover date from config.
- **Distribution:** GoReleaser (6 targets, `SHA256SUMS`), `scripts/install.sh` /
  `scripts/install.ps1` (install-only, checksum-verified, no admin), `RELEASE.md` +
  `CHANGELOG.md` process, Dependabot (gomod + actions).

## Test matrix (actual results, this machine — Linux amd64)

| Check | Result |
|---|---|
| `task ci` (fmt-check, vet, `go test ./...`, template verify) | **PASS** — 37 top-level tests, 0 failures |
| Embedded template compiles en + vi + missing-locale-field (Typst 0.12.0) | **PASS** (in `internal/assets` tests) |
| `task smoke` (build binary → `new` → `check` temp project) | **PASS** |
| Live e2e: `new --language vi` → `check --strict` (exit 1 on placeholder warning, as designed) → `build` (687 KB PDF) | **PASS** |
| `doctor` without Typst on PATH / with Typst 0.12.0 | **PASS** (exit 1 + guidance / exit 0) |
| `goreleaser check` | **PASS** (2.14.1, config validated) |
| `goreleaser release --snapshot --clean` | **PASS** — 6 archives (linux/darwin/windows × amd64/arm64) + `SHA256SUMS`; `sha256sum --check` all OK; extracted linux binary runs and reports stamped version |
| Statement coverage (`go test -coverprofile`) | 65.5% |
| Installer dry-run vs fake local release (checksum ok / corrupted-sum refusal) | **PASS** (run during development; `bash -n` re-verified) |
| `scripts/install.ps1` **executed** under PowerShell 7.4.6 (Linux pwsh) vs local HTTP fake release (windows/amd64 zip, built from this tree) | **PASS** — good SHA256: installed `ctu-thesis.exe` (14 MB) to target dir, PATH guidance printed, exit 0 (binary-run probe warns, expected: .exe cannot execute on Linux). Corrupted SHA256SUMS: refused, exit 1, nothing installed |
| `scripts/install.sh` **executed** vs local HTTP fake release (linux/amd64 tar.gz) | **PASS** — checksum verified, installed binary runs (`ctu-thesis version` output), exit 0 |
| Interactive Huh wizard `new` driven in a real pty (pexpect): name/ID/class/title/language/year/advisor answered | **PASS** — project created (46 files), answers present in `thesis.toml` |
| Interactive `configure` wizard in pty | **PASS** — `[OK] Configuration saved`, title updated |
| Interactive `setup` consent prompt in pty (Typst absent from PATH) | **PASS** — decline path: exit 1 "installation declined", nothing installed |
| Live `preview` watch session: initial compile → chapter touch → recompile (PDF mtime advanced) → 2nd instance refused (exit 1) → SIGINT removes lock | **PASS** |
| Preview lock unit tests (`TestAcquireLockRefusesRunningPreview`, `TestAcquireLockReplacesStaleLock`) | **PASS** (stale-lock test skips on Windows by design) |
| Cross-compile windows/darwin (amd64+arm64) + linux/arm64; `GOOS=windows/darwin go vet ./...` | **PASS** — all builds + vets clean; `file` confirms PE32+/Mach-O/ELF artifacts |
| **GitHub Actions CI matrix** (`.github/workflows/ci.yml`, PR #2) run 48991738305 | **FAIL (diagnosed, fixed)** — windows: CRLF `gofmt -l` + exec-bit test assertion; ubuntu: `arduino/setup-task` API rate limit. macOS passed outright |
| **GitHub Actions CI matrix** run 48992076394 (after fixes: `.gitattributes` LF, windows-aware test, `go install` Task) | **PASS on ubuntu-latest + windows-latest + macos-latest** — full `task ci` + Typst 0.12.0 en/vi template compiles executed on each OS |

## NOT RUN / blocked in this environment

- **Windows/Darwin interactive execution** (wizards/installers run by a human on those OSes):
  binaries execute in CI (tests + template compiles on windows/macos runners), but the
  pty wizard/installer sessions were driven on Linux only (pwsh-on-Linux for `install.ps1`).
- **Published GitHub Release** — none (no tag without maintainer instruction;
  local GoReleaser snapshot + `release` workflow YAML verified — see matrix).
  The `release.yml` workflow itself has not been triggered (needs a `v*` tag).
- **GitHub Pages site** — workflow + content are merged-ready and validated in CI
  (Docs workflow green on PRs, deploy correctly skipped), but Pages is **not enabled**
  on the repository and the API enable call returns 404 for the write-only maintainer
  account. A repo admin must set Settings → Pages → Source = "GitHub Actions" once;
  see [CI/CD](ci-cd.md#enabling-github-pages-one-time-repository-admin).
  The `dev → main` promotion PR stays draft until that is done, so no failing
  deploy job is triggered prematurely.

## Known limitations & risks

1. **Default margins changed** to the researched dominant pattern L3/R2/T2/B2cm
   (`ctu-primary`); `ctu-legacy` preset (old L4/R2.5) retained. Documented breaking change.
2. **Logo asset (D10):** `CTU_logo.png` embedded from the existing starter template;
   provenance/licence re-verification remains a release-gate item before publishing binaries.
3. **Go version floor is 1.26** (`go.mod`), driven by current `golang.org/x/sys`;
   students do not need Go (binaries), but contributors need a recent toolchain.
4. **4125/QĐ-ĐHCT citation removed as a verified basis** everywhere user-facing
   (research file). README/guidelines now state the QĐ 3266/2024 framework + advisor variance.
5. `template upgrade` is **report-only** (refuses, exit 1, files untouched) until a
   provably-safe migration exists — by design (spec §8).
6. Academic formatting beyond presets (e.g. department-specific rules) is out of scope;
   `check` output includes the advisor-verification disclaimer.

## Recommendation

**Ready for maintainer review and a v0.1.0 tag.** Committed and pushed to
`feat/ctu-thesis-cli` (PR #2); GitHub CI matrix is green on ubuntu/windows/macos
(run 48992076394). Remaining before tagging: (a) maintainer review/merge of PR #2,
(b) logo asset check (2) sign-off. Tagging `v0.1.0` triggers `release.yml`
(GoReleaser publish) — not done yet, pending explicit instruction.
