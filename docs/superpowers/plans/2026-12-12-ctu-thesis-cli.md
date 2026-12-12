# CTU Thesis CLI Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.
>
> **OVERRIDE (user instruction, wins over all skill defaults):** never `git commit` until the user explicitly asks. Every task's final step is **stage only** (`git add` the task's files). If any sub-skill or agent prompt says commit, substitute the stage step.

**Goal:** Build the cross-platform Go `ctu-thesis` CLI (Cobra/Huh/embed/TOML) that scaffolds, configures, validates, previews, and builds CTU theses from one canonical embedded template, replacing the duplicated Bash/PowerShell generators.

**Architecture:** Thin Cobra CLI over service packages (`internal/project`, `config`, `environment`, `validation`, `document`, `template`, `guide`); canonical Typst tree in `internal/assets/templates/default/` via `embed`; students edit `thesis.toml`, Typst reads it via toml() through a synthesis layer; Typst is a subprocess. Go Task runs dev/CI; GoReleaser ships binaries; Bash/PowerShell installers only install the binary.

**Tech Stack:** Go ≥1.23, Cobra, Huh, Lipgloss, pelletier/go-toml/v2 (or BurntSushi — pick one in Task 2.1, record in go.mod), Go Task, GoReleaser, Typst ≥0.12.0, GitHub Actions, Bash + PowerShell installers.

**Spec:** `docs/superpowers/specs/2026-12-12-ctu-thesis-cli-design.md` (read it first; §9 decisions D1–D12 are binding)

## Global Constraints

- Module `github.com/ngtphat-towa/CTU-Thesis-Template`; binary `ctu-thesis`; entry `cmd/ctu-thesis/main.go`.
- Exactly ONE canonical template: `internal/assets/templates/default/`. **No Typst source in Go/Bash/PowerShell strings, ever** (grep gate in Task 1.5).
- `thesis.toml` is the only student-edited metadata (`schema_version = 1`); academic rules live in template presets, never student scalars (spec §5).
- Min Typst `0.12.0` (`toml()` verified on 0.12.0, incl. subdir load + UTF-8 + `* 1cm` conversion).
- Exit codes: `0` success / `1` operational failure / `2` usage (`[USAGE] …` to stderr).
- Never overwrite student files silently; `new` generates in temp dir → move on success; writes atomic (temp+rename).
- Default ruleset `ctu-primary`: margins L3/R2/T2/B2cm, Times New Roman 13pt, spacing 1.2, indent 1cm (D1); `ctu-legacy` = L4/R2.5.
- Never present 4125/QĐ-ĐHCT as verified (unverifiable, spec §2); never claim validation guarantees acceptance; no invented academic rules; no proprietary font redistribution.
- All mutating commands support `--no-input`; `new` supports `--dry-run` and refuses existing non-empty dirs by default.
- Styled output (Huh/Lipgloss) only when TTY; piped stdout is plain.
- Phase gates (brief Rule 4): end each phase with report (implemented/files/decisions/tests run+results/limitations/remaining); do not proceed on red tests; tests that cannot run here (e.g. no `typst`) are reported as **not run**, never as passed.
- **No commits** (see override above). Stage task files only.

## Review Focus

1. Vietnamese/special-char config (`Nguyễn`, quotes, `$`, backslashes) round-trips TOML→Typst byte-identical — a garbled thesis title on the cover is the worst shipped mistake. Pinned in Task 2.3 tests.
2. Student runs `new` twice / into existing dir / into dirty dir — expect refusal or explicit `--force`, never silent overwrite. Pinned in Task 2.4 tests.
3. `thesis.toml` missing a localized field (e.g. `locales.vi.keywords`) — expect synthesis defaults at render + a `check` warning, never a Typst `.at()` hard error. Pinned in Tasks 1.4/2.2.
4. Typst missing/outdated on student machine — `build` fails with actionable guidance + `guide fonts`/install pointer, exit 1, no partial PDF claimed success. Pinned in Task 5.2 tests (mocked looker) + 3.2.
5. Template migration later clobbers student chapters (Phase 07) — expect report/backup/conflict listing before any write. Pinned in Task 7.1 tests.

---

## Phase 01 — Architecture Foundation & Template Consolidation (Prompt 01)

### Task 1.1: Go module, root command, version plumbing

**Files:**
- Create: `go.mod`, `cmd/ctu-thesis/main.go`, `internal/cli/root.go`, `internal/cli/root_test.go`
- Create: `internal/version/version.go` (vars `CLI`, `Template`, `Schema`, `Ruleset`; `-ldflags -X` overridable)

**Interfaces:**
- Produces: `cli.NewRootCmd() *cobra.Command` (SilenceUsage/SilenceErrors, custom FlagErrorFunc → exit 2 mapping helper `cli.ExitCode(err) int`); `main` maps errors via `cli.ExitCode`.
- Produces: `version.All() string` rendering all four versions (defaults: CLI `0.1.0-dev`, Template `1.0.0`, Schema `1`, Ruleset `ctu-primary/1`).

- [ ] Step 1: Write failing test `TestRootHelpAndVersion` — `root.SetOut(&buf); root.SetArgs([]string{"--help"})` asserts commands listed; `version` subcommand stub asserts four labels.
- [ ] Step 2: Run `go test ./internal/cli/ -run TestRootHelpAndVersion` → FAIL (package missing).
- [ ] Step 3: Implement minimal root command + version plumbing (no subcommands yet except `version`).
- [ ] Step 4: Run test → PASS. Run `go vet ./...` → clean.
- [ ] Step 5: Stage only: `git add go.mod cmd/ctu-thesis/main.go internal/cli internal/version` (no commit).

### Task 1.2: Canonical embedded template (move, don't recreate)

**Files:**
- Create: `internal/assets/embed.go`, `internal/assets/templates/default/**` (moved from `starter-template/`: `main.typ`, `template/`, `frontmatter/`, `chapters/`, `backmatter/`, `images/logo/CTU_logo.png`, project `Makefile`/`build.ps1` dropped — CLI replaces them; keep generated-project `README.md`/`QUICKSTART.md` as asset docs, `.gitignore`)
- Modify (later phase, not now): `starter-template/` stays untouched until parity proven (Task 1.5); generators stay untouched until Phase 02 cutover.

**Interfaces:**
- Produces: `assets.FS() fs.FS` rooted at `templates/default`; `assets.RequiredFiles() []string` (exact list incl. `images/logo/CTU_logo.png` — D10 embed the PNG).

- [ ] Step 1: Write failing integrity test `TestEmbeddedTemplateComplete` asserting every path in `RequiredFiles()` exists in `assets.FS()` and `main.typ` contains `ctu-styles`.
- [ ] Step 2: Run → FAIL. Step 3: `git mv`-equivalent copy `starter-template/` → embed tree (byte-identical; verify with `diff -r` + checksums), add `embed.go` (`//go:embed all:templates/default`).
- [ ] Step 4: Run test → PASS. Run `diff -r starter-template internal/assets/templates/default` → only intended deletions (Makefile/build.ps1) listed.
- [ ] Step 5: Stage only the new paths (no commit).

### Task 1.3: Taskfile + CI skeleton

**Files:**
- Create: `Taskfile.yml` (`test, vet, fmt, template:verify, smoke, ci, clean` — CI calls `task` only), `.github/workflows/ci.yml` (ubuntu+windows+macos matrix: `task ci`; typst compile job at 0.12.0)
- Modify: none in this task (root Makefile/build.yml replacement lands in Task 8.2)

**Interfaces:**
- Produces: `task ci` = `fmt-check → vet → go test ./... → template:verify`. `template:verify` runs Task 1.2/1.4 tests + en/vi compiles when `typst` present, prints `typst not found — compile checks skipped (NOT run)` otherwise.

- [ ] Step 1: Write Taskfile; run `task --list` (install Go Task locally for dev only — never a student requirement).
- [ ] Step 2: Run `task ci` locally → PASS (fmt/vet/test); template compile via `/tmp` typst 0.12 → en+vi PDFs produced.
- [ ] Step 3: Stage only `Taskfile.yml .github/workflows/ci.yml` (no commit).

### Task 1.4: Typst config layer — `template/config.typ` + `thesis.toml` reading (D12)

**Files:**
- Create: `internal/assets/templates/default/thesis.toml` (schema v1 example per spec §5, gates: no `info.typ` in embed tree root after this task — `info.typ` is replaced by the loader)
- Create: `internal/assets/templates/default/template/config.typ` — `toml("../../thesis.toml")` (path TBD by test in Step 3: data files resolve relative to the importing file), synthesizes `info` (en/vi complete via defaults), `settings` (format from ruleset preset table: `ctu-primary` L3/2, `ctu-legacy` L4/2.5), converts units (`margin_cm * 1cm`, hex→`rgb()`), exposes `citation_style`, `running_title`, `short_title`.
- Modify: embed `main.typ` + `template/ctu-styles.typ` + `frontmatter/*.typ` imports: `info.typ` → `template/config.typ` exports (`info`, `settings`, `lang`); fix inner-cover hard-coded date `01/2026` → `data.thesis.date` (research §6.11).
- Modify: `ctu-styles.typ` — table captions left-aligned (D3); show-rule resets figure counter per level-1 heading + `#set figure(numbering: "1.1")` (D4); header gated on `running_title` (D2, default off); `main.typ` bibliography `style: citation_style` (D6).

**Interfaces:**
- Produces (Typst): `config.typ` exports `info`, `settings`, `lang0` where `info.at(lang).student.name` etc. behave exactly as today for all current consumers (audit table in spec §2).
- Test: typst compile of embed tree with (a) full example toml en, (b) vi, (c) toml missing `locales.vi.keywords` → all compile; (c) also yields synthesized keywords.

- [ ] Step 1: Write compile-check script/test cases (shell or Go test invoking `typst compile` on a temp copy; skip-with-message if typst absent).
- [ ] Step 2: Run against unmodified embed tree → FAIL (config.typ absent / inner-cover date literal present — grep gate).
- [ ] Step 3: Implement `config.typ` + import rewiring + D2/D3/D4/D6 style edits + date fix.
- [ ] Step 4: Run compile-checks (a)(b)(c) → PASS; `pdftotext` spot-check cover (name/title/date), TOC chapter prefixes, figure numbering `Hình 1.1`-style in vi.
- [ ] Step 5: Stage only task files (no commit).

### Task 1.5: Parity + de-duplication gate

**Files:**
- Modify: `starter-template/` → delete only after parity PASS (its content now lives solely in embed tree); fix `typst.toml` entrypoint if package publication still desired (decision recorded in spec §11 phase notes — default: leave `typst.toml` pointing at embed tree entrypoint or remove `[package]`; do not silently break the Typst package).
- Test: `internal/assets/parity_test.go` (embedded files vs `git show HEAD:starter-template/...` byte-diff excluding Task 1.4 intentional changes — allowlist documented in test) + grep gate: no `.typ` content strings in `*.go`, `*.sh`, `*.ps1` under `internal/cli,internal/project,scripts`.

- [ ] Step 1: Write parity/grep-gate tests → run → expect FAIL on grep gate (generators still embed copies — scope gate to Go sources now; generator files deleted in Task 2.5).
- [ ] Step 2: Remove `starter-template/` (keep deletion staged, uncommitted, per override) + update `typst.toml` per recorded decision.
- [ ] Step 3: Run `go test ./...` + en/vi compiles → PASS. Rule-4 Phase 01 report drafted in PR description (not committed code).
- [ ] Step 4: Stage only (no commit).

## Phase 02 — Configuration & Project Generation (Prompt 02) · first-milestone end

### Task 2.1: Config package (schema, load/save, validate, migrate stub)

**Files:** Create: `internal/config/thesis.go` (structs per spec §5), `internal/config/load.go`, `internal/config/save.go` (atomic temp+rename), `internal/config/validate.go`, `internal/config/*_test.go`
**Interfaces:**
- Produces: `config.Load(path) (*Thesis, error)`, `config.Save(path, *Thesis) error` (deterministic key order, UTF-8), `Thesis.Validate() []Issue` (coded issues), `config.Defaults(lang) *Thesis`.
- Consumes: TOML lib chosen here (record decision + `go.mod`).

- [ ] Step 1: Table-driven failing tests: full example parses; missing title/lang bad enum → coded issue `config.thesis.title.required` etc.; unknown `schema_version=99` → `config.schema.unsupported`.
- [ ] Step 2: Run → FAIL. Step 3: Implement. Step 4: Run → PASS + round-trip save/load byte-stable test.
- [ ] Step 5: Stage only (no commit).

### Task 2.2: Configure command (wizard + flags)

**Files:** Create: `internal/cli/configure.go`, `internal/cli/configure_test.go`
**Interfaces:** Produces `NewConfigureCmd() *cobra.Command` — flags `--title --student-name --student-id --class --advisor-name --language --academic-year --citation-style --ruleset`; without flags + TTY → Huh wizard; `--no-input` without required flags → usage exit 2 listing missing flags. Loads existing `thesis.toml` if present (edit mode), else defaults; validates before save (Task 2.1); prints `[OK] Configuration saved` summary (plain when piped).

- [ ] Step 1: Failing tests: `--no-input` with all flags writes expected TOML in temp dir; missing flag → exit 2; existing file preserved on validation failure.
- [ ] Step 2: Run → FAIL. Step 3: Implement (Huh form only behind TTY check; tests inject writers via SetOut/SetErr).
- [ ] Step 4: Run → PASS. Step 5: Stage only (no commit).

### Task 2.3: Project creator (`new`/`init`) + safe rendering

**Files:** Create: `internal/project/creator.go`, `internal/project/initializer.go`, `internal/project/creator_test.go`, `internal/cli/new.go`, `internal/cli/init.go`
**Interfaces:**
- Produces: `project.Create(opts) error` — opts: Dir, Config *Thesis, DryRun, Force; generates into `os.MkdirTemp` sibling → validates required files → `os.Rename` into place; refuses existing non-empty Dir unless Force; writes `.ctu-thesis/template-version`; copies embed FS (Task 1.2) + writes `thesis.toml` via `config.Save` (never string-spliced Typst).
- `project.Init(dir, opts)` — idempotent: creates only missing dirs/files, reports each as created/exists.

- [ ] Step 1: Failing tests: en create → tree matches `RequiredFiles()` + logo present; vi create → `language="vi"`; existing-dir refusal; `--dry-run` writes nothing; Vietnamese name/title with quotes/`$` compiles (typst-gated) and `pdftotext` contains exact title (Review Focus #1).
- [ ] Step 2: Run → FAIL. Step 3: Implement creator/initializer + `new` wizard (Huh behind TTY; flags mirror configure).
- [ ] Step 4: Run → PASS (typst assertions skip-with-message if absent). Step 5: Stage only (no commit).

### Task 2.4: Generator cutover

**Files:** Delete: `generate-ctu-thesis.sh`, `Generate-CtUThesis.ps1` (staged deletions, uncommitted); Modify: `README.md` (CLI install/create flow replaces generator instructions; keep advisor-verification disclaimer verbatim), `AGENTS.md` triplication section → replaced by embed rule.
**Interfaces:** Parity evidence: field-by-field table generator-inputs → `new` flags/wizard (name/id/title/lang), generated-file list → `RequiredFiles()` (spec §2). Unexplained diffs block the phase gate.

- [ ] Step 1: Write parity table test/doc check (script asserting every generator-emitted path ∈ embed tree or CLI-emitted).
- [ ] Step 2: Run → FAIL (docs still reference generators). Step 3: Delete generators, update README/AGENTS.
- [ ] Step 4: Run full `task ci` → PASS. Step 5: Stage only (no commit). **Phase 01–03 milestone review gate with user.**

## Phase 03 — Environment: setup/doctor (Prompt 03)

### Task 3.1: Environment detection (mockable)

**Files:** Create: `internal/environment/{environment,typst,fonts,editor}.go` + tests.
**Interfaces:** Produces `environment.Probe(deps) Report` with injected `LookPath`, `RunVersion`, `FontLister` funcs; `Report{OS, Arch, Typst{Path,Version,OK}, Fonts[], Editor}`; version compare `>= 0.12.0` (D9). Tests: fake looker w/ typst 0.11 → not OK + upgrade hint; missing typst → install instructions path; font list missing Times → warning (never downloads fonts).

### Task 3.2: `doctor` + `setup` commands

**Files:** Create: `internal/cli/{doctor,setup}.go` + tests.
**Interfaces:** `doctor` read-only exit 0/1 by readiness (plain + `[OK]/[WARN]/[FAIL]` lines); `setup` explains → checks → per-dependency explicit consent prompt (TTY/Huh) → user-level install attempt via documented per-OS methods (verify checksum where applicable) → re-probe → summary; `--no-input` in setup = check-only + printed manual instructions, installs nothing. System-package-manager installs requiring admin are documented, never auto-run.

- [ ] Steps: failing tests (mocked probe: missing typst + `--no-input` → exit 1? doctor semantics per spec §6: doctor exit 0 ready / 1 not-ready; setup check-only prints instructions, installs nothing) → implement → PASS → stage only.

## Phase 04 — Validation engine (Prompt 04)

### Task 4.1: Validator framework + six validators

**Files:** Create: `internal/validation/{result,structure,config,content,references,resources,formatting,compilation}.go` + tests; `internal/cli/check.go`.
**Interfaces:** Produces `validation.Run(dir, opts{Strict, Compile}) []Result`, `Result{RuleID, Severity, File, Line?, Message, Suggestion}`; severities per spec §6 (missing cited key = error; abstract words outside 200–350 = warning, strict→error; unused bib = info; missing logo = error; compile font warnings allow-listed). `check` prints grouped `[PASS]/[WARN]/[FAIL]` + `guide` pointers; exit 1 iff any error (or any warning under `--strict`).

- [ ] Steps: failing table tests per validator (fixture projects in temp dirs) → implement → PASS → stage only.

## Phase 05 — Preview & build (Prompt 05)

### Task 5.1: Document compiler service

**Files:** Create: `internal/document/compiler.go`, `internal/document/diagnostics.go` + tests.
**Interfaces:** Produces `document.Build(dir, out) error` — validates config (Task 2.1), requires Typst ≥0.12 via environment probe (actionable error, Review Focus #4), runs `typst compile main.typ <abs out>` in project dir, maps stderr diagnostics to friendly lines, preserves exit codes, writes only under `output/` (default `output/thesis.pdf`, `--output` flag overrides). No student file modified.

### Task 5.2: `build` + `preview` commands

**Files:** Create: `internal/cli/{build,preview}.go` + tests (mocked compiler for unit; typst-gated integration in `tests/integration/`).
**Interfaces:** `build` prints loaded/processed/compiled checklist + PDF path; `preview` runs a single `typst watch` child, forwards signals, graceful shutdown, refuses double-start (pid/lockfile in project `.ctu-thesis/`), friendly missing-typst error.

- [ ] Steps: failing tests (mock compiler error → exit 1 + diagnostics shown; success → PDF path printed; preview double-start refused) → implement → PASS (integration typst-gated, reported NOT RUN if absent) → stage only.

## Phase 06 — Guide + template v1.1 (Prompt 06)

### Task 6.1: Embedded guide content (en/vi)

**Files:** Create: `internal/guide/{guide.go,content/en/*.md,content/vi/*.md}` + tests (every topic in spec §7 present in both languages; example Typst snippets compile-check where typst present).
**Interfaces:** Produces `guide.Topics()`, `guide.Render(topic, lang) string`; `internal/cli/guide.go` (`guide [topic]`, unknown topic → usage exit 2 listing topics).

### Task 6.2: Template v1.1 — cam đoan + bilingual abstract (D5)

**Files:** Modify embed tree: new `frontmatter/commitment.typ` (trang cam đoan), `frontmatter/abstract-vi.typ`/`abstract-en.typ` pair order per primaries; `template/i18n.typ` new keys both locales; `main.typ` front-matter order update; `thesis.toml` optional `[commitment] signer` fields (schema stays v1 — additive optional fields only).
**Interfaces:** `template status` reports `1.0.0 → 1.1.0` available (Task 7.1 consumes version bumps); generated projects pre-v1.1 unaffected (this is embed-tree-only until `new`).

- [ ] Steps: failing compile/i18n-symmetry tests → implement → en+vi compile + PDF outline check → stage only.

## Phase 07 — Template management (Prompt 07)

### Task 7.1: `template status` + version detection (report-only v1)

**Files:** Create: `internal/template/{manager,version}.go`, `internal/cli/template.go` + tests.
**Interfaces:** Produces `template.Status(dir) (installed, bundled, updateAvailable bool, changes []string)` reading `.ctu-thesis/template-version` vs embed version; missing/corrupt marker → warning result, no writes. `upgrade` subcommand exists but in v1 prints guidance + refuses with exit 1 and instructions (no auto-migration until a provably-safe migration is designed — spec §8). Future migration design: backup-then-apply with conflict listing (Review Focus #5), tested with fixture projects at old versions before enabling.

- [ ] Steps: failing tests (matching versions → up-to-date; older marker → update listed, files byte-identical after; missing marker → warning, no writes) → implement → PASS → stage only.

## Phase 08 — Distribution (Prompt 08)

### Task 8.1: GoReleaser + release workflow

**Files:** Create: `.goreleaser.yaml` (6 targets, zip windows/tar.gz others, `SHA256SUMS`, ldflags version into `internal/version`), `.github/workflows/release.yml` (tag `v*` → verify via `task ci` → goreleaser → release), `.github/release.yml` (label-grouped notes), `CHANGELOG.md` (Keep-a-Changelog `[Unreleased]`), `RELEASE.md`, `.github/dependabot.yml` (`gomod`, grouped, limit 1).

### Task 8.2: Installers + repo hygiene cutover

**Files:** Create: `scripts/install.sh`, `scripts/install.ps1` (detect OS/arch → arch map → download from GitHub Releases of `ngtphat-towa/CTU-Thesis-Template` → verify SHA256SUMS → install user-writable → PATH guidance; `--version` flag support; `set -euo pipefail` / `$ErrorActionPreference='Stop'`; **no thesis generation**); Delete/replace: root `Makefile`, stale `.github/workflows/build.yml` (superseded by `ci.yml`+`release.yml`); Modify: `README.md` EN + `README-VI.md` (install via curl/irm, CLI workflow; keep disclaimer), `package.json`/`typst.toml` version sync note.
**Interfaces:** Installer test: shellcheck-ish dry run against a local fake release dir (mock download URL via env override) asserting arch selection + checksum failure aborts.

- [ ] Steps: failing installer dry-run test → implement → PASS → `task release:check` (`goreleaser check`) → stage only.

## Phase 09 — Release readiness (Prompt 09)

### Task 9.1: Full audit pass

**Files:** Modify as needed from findings (each fix = its own staged task); Create: `docs/RELEASE-READINESS.md` report (capabilities, test matrix with **actual** results, unsupported cases, risks, recommendation — never "ready" with critical failures).
**Checklist:** spec §11 items — canonical-template grep gate, en+vi new→check→build, existing-dir/dry-run/version behaviors, missing/outdated typst + missing fonts diagnostics, §6 validator matrix, installer integrity, EN+VI docs. Execute `task ci` + `task smoke` on this machine; cross-platform rows not executed locally are marked NOT RUN (CI matrix covers them on tag/push).

- [ ] Steps: run matrix → fix defects (staged per fix, no commits) → write report → stage only. **Release (tag + commit) only on explicit user ask.**

---

## Self-review (writing-plans)

- **Spec coverage:** Prompt 01→Tasks 1.1–1.5; 02→2.1–2.4; 03→3.1–3.2; 04→4.1; 05→5.1–5.2; 06→6.1–6.2; 07→7.1; 08→8.1–8.2; 09→9.1. Decisions D1–D12 each land in a named task (D1/D2/D3/D4/D6→1.4, D5→6.2, D7/D8 preserved-by-1.2+documented, D9→3.1, D10→1.2, D11→2.3, D12→1.4).
- **Step scan:** Phase 01–02 steps are single-action with exact commands; Phases 03–09 expand to that granularity at their phase gate (deliberate — brief Rule 1/4 forbids implementing ahead of inspected prior-phase output).
- **Type consistency:** `cli.NewRootCmd`, `cli.ExitCode`, `assets.FS/RequiredFiles`, `config.Load/Save/Validate/Defaults`, `project.Create/Init`, `validation.Run/Result`, `document.Build`, `template.Status`, `guide.Render` used consistently across tasks.
- **Review Focus:** #1→2.3, #2→2.3, #3→1.4/2.2, #4→3.2/5.2, #5→7.1 — each pinned in its owning task's tests.
- **Commit override:** every "Commit" step from the skill template replaced with stage-only, per user instruction at discovery.
