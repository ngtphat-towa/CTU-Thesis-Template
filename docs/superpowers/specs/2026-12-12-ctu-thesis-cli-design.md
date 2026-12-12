# CTU Thesis CLI — Design Spec

**Date:** 2026-12-12 · **Branch:** `feat/ctu-thesis-cli` · **Status:** approved for planning
**Inputs:** user project brief (Parts 1–5, Prompts 00–09); repo audit (this spec §2);
reference CLI patterns from `net-expense-tracker-cli` (.NET — patterns translated, not ported);
`docs/CTU_LATEST_STANDARD_RESEARCH.md` (Dec 2026 primary-source findings).

---

## 1. Product

**CTU Thesis CLI** (`ctu-thesis`) — a cross-platform Go application that lets a student install,
configure, write, validate, preview, and build a CTU graduation thesis without knowing Typst,
LaTeX, or compilation commands.

Non-goals: a general-purpose Typst CLI; a LaTeX mode; student-facing control over university
formatting rules beyond documented presets; claiming validation guarantees university acceptance.

**Process constraint (overrides all skill defaults):** no `git commit` until the user explicitly
asks. Plan steps that would normally commit instead stage (`git add`) the task's files only.

## 2. Repository audit (Prompt 00 summary — verified findings)

| Area | Verified state |
|---|---|
| Template | `starter-template/`: 44 files, 37 `.typ`. `template/` = maintainer style system (`ctu-styles.typ`, `i18n.typ`); `frontmatter/` 9 files; `chapters/` sample e-commerce prose via 3-tier `#include` containers; `backmatter/bibliography.bib` (IEEE); only binary asset `images/logo/CTU_logo.png` (334 KB). |
| Config today | `starter-template/info.typ`: `info.en`/`info.vi` symmetric dicts (student, advisor, thesis, keywords×5, committee, abbreviations×5) + `settings` (primary_lang, format{font, margins L4/R2.5, indent, …}). All reads are `info.at(lang).…` with **no default** — a missing key in the active locale is a hard compile error. Dead fields (declared, never read): `advisor.title`, `committee.*`, `accent_color`, `format.line_spacing`, `format.abstract_words`. |
| i18n | 26 keys en/vi in `template/i18n.typ`, `term()` falls back lang→en→key string. 5 keys bypassed (`toc, lof, lot, appendix, chapter`); several hard-coded English strings (TOC/LOF/LOT headings, Part titles, appendices, abstract/acknowledgements bodies). |
| Generators | `generate-ctu-thesis.sh` + `Generate-CtUThesis.ps1`: ~2,800 lines each, every `.typ` duplicated as embedded strings (triplication). `.sh` is broken (double-`cd` at :164/:172 under `set -e`; dangling `./build.sh` reference). Only name/id/title/lang interpolated, into both locales. Generators omit the logo PNG (emit `LOGO` placeholder box). |
| Build/CI | `typst.toml` entrypoint `starter-template/main.typ`, compiler `0.12.0`. Root `Makefile` and `.github/workflows/build.yml` compile a nonexistent root `main.typ` (stale; CI pins Typst 0.11.0). `starter-template/Makefile` `clean` is Windows-only. No tests/lint today; verification = compile en+vi (see `AGENTS.md`). |
| Research constraints | No verified 2025/2026 university-wide format decision and no published CICT format regulation exist (Dec 2026). The repo's "4125/QĐ-ĐHCT (2024)" citation is unverifiable. Dominant primary pattern: margins **L3/R2/T2/B2cm**, Times New Roman 13pt, spacing 1.2 (variants per faculty). See research file §5–6 for the 11 discrepancies this spec resolves (§9). |

Canonical migration target: `internal/assets/templates/default/` (Go `embed`), preserving the
three-tier include chain, counter hacks in `main.typ` (`update(1)`, `step()`, appendix
`update(0)`), and page-break ownership — recompile en+vi and check the PDF outline after moves.

## 3. Architecture

| Layer | Choice | Responsibility |
|---|---|---|
| Application | Go (module `github.com/ngtphat-towa/CTU-Thesis-Template`) | One binary, all student-facing logic |
| CLI framework | Cobra | Commands, flags, help (`Use/Short/Long/Example` wired into help) |
| Interactive UI | Huh + Lipgloss | Wizards/prompts; **confined to TTY human output** — piped stdout stays plain |
| Config | TOML (`thesis.toml`, `schema_version = 1`) | Student-owned metadata (§5) |
| Template | Go `embed` of canonical tree | Single source of truth; never Typst source in Go/Bash/PowerShell strings |
| Document engine | Typst ≥ 0.12.0 (subprocess) | Rendering only; students never see raw commands |
| Task runner | Go Task (`Taskfile.yml`) | Developer/CI automation only — **students never install Task** |
| Release | GoReleaser + GitHub Actions | 6 targets (§8), checksums, generated notes |
| Installers | `scripts/install.sh`, `scripts/install.ps1` | Binary download+verify+install only; **no project generation** |

Reference-repo transfers (from `net-expense-tracker-cli`, translated to Go):
single task runner for local+CI so they cannot drift; exit-code contract (below);
injectable writers (`cmd.SetOut/SetErr`, assert exit/stdout/stderr in tests);
thin CLI over validating services returning coded errors (`{Code}: {Description}`);
path-resolver precedence (flag → env → OS config dir) with containment validation;
atomic temp-file+rename writes, refuse overwrite without `--force`;
`smoke` e2e task (scaffold temp project, assert files/strings);
tag→verify→matrix-build→`SHA256SUMS`→release pipeline; Keep-a-Changelog + `RELEASE.md` ritual;
free-tier CI tuning (paths-ignore, concurrency cancel, short timeouts, grouped Dependabot `gomod`).
Anti-patterns explicitly avoided: dead help-example constants, documented-but-unread env config,
unversioned stored config, hand-quadruplicated docs, inconsistent verb naming.

**Exit codes:** `0` success · `1` operational failure · `2` usage error.
Parse errors print `[USAGE] …` to stderr; stdout reserved for data. Cobra:
`SilenceUsage/SilenceErrors=true` + custom error mapping in `main`.

**Repo layout** (target; `internal/` packages have one responsibility each):

```
cmd/ctu-thesis/main.go
internal/cli/          root + one file per command (new, init, setup, configure,
                       doctor, check, preview, build, guide, template, version)
internal/project/      creator, initializer, detector (temp-dir-then-move generation)
internal/config/       thesis.toml schema, load/save (atomic), validation, migration
internal/environment/  OS/arch, Typst detection+version, fonts, editor hints (mockable interfaces)
internal/validation/   structure, metadata, content, references, formatting, compilation validators
internal/document/     compiler (typst subprocess), preview watcher, diagnostics mapping
internal/template/     version/status/migration reporting (never silent overwrite)
internal/guide/        embedded EN/VI guide topics
internal/assets/       embed.FS → templates/default/ (canonical Typst tree)
Taskfile.yml  .goreleaser.yaml  go.mod  scripts/install.sh  scripts/install.ps1
tests/integration/     golden-workflow tests (scaffold→check→build in temp dirs)
docs/en/ docs/vi/      student + developer docs (command reference generated from Cobra)
```

## 4. Command contract

```
ctu-thesis new <dir>        create project (interactive wizard or flags; --dry-run; --no-input)
ctu-thesis init             initialize current dir (idempotent; reports created vs existing)
ctu-thesis configure        edit thesis.toml (wizard; --no-input + flags for scripting)
ctu-thesis setup            prepare environment (consent-gated installs; user-level only)
ctu-thesis doctor           diagnose environment (read-only; never modifies)
ctu-thesis check [--strict] validate project (severities §6; strict promotes warnings→errors)
ctu-thesis preview          typst watch equivalent (single watcher, graceful Ctrl-C, friendly errors)
ctu-thesis build            compile → output/thesis.pdf (validates config first)
ctu-thesis guide [topic]    embedded EN/VI student guidance (§7)
ctu-thesis template status  installed vs latest template version + changes (report-only in v1)
ctu-thesis version          CLI, template, schema, and ruleset versions
```

Global flags: `--no-input` on every mutating command (missing required values = usage error,
never a prompt). All files a command writes: config and generated project files are written
atomically (temp+rename); existing student files are never overwritten without explicit `--force`
(`new` refuses an existing non-empty target by default; generation happens in a temp dir and is
moved into place only on success).

## 5. Configuration: `thesis.toml` (schema_version 1)

Student-owned, human-editable, the *only* metadata source. Typst reads it directly:
**verified** on Typst 0.12.0 that `toml("../thesis.toml")` from a subdirectory loads correctly,
preserves Vietnamese UTF-8 and escaped quotes, and supports unit conversion (`x * 1cm`).
A Typst-side mapping layer `template/config.typ` converts TOML → the existing
`info.at(lang)`/`settings` contract **without touching consumers**:
per-locale dicts are synthesized with defaults (missing optional localized fields fall back to
the active locale), so `.at(lang)` can never fail on a missing key. Go validates the same schema;
Typst tolerates (renders with defaults) — `check` reports the gaps as diagnostics.

```toml
schema_version = 1

[thesis]
title = "Online Banking Management System"
language = "en"            # "en" | "vi"  (primary_lang)
academic_year = "2026-2027"

[student]
name = "Nguyen Van A"
student_id = "B2026001"
class = "CTK46"

[advisor]
name = "Dr. Nguyen Van B"

[university]
name = "Can Tho University"
faculty = "College of Information and Communication Technology"

[format]                   # maintainer presets, student-selectable only
ruleset = "ctu-primary"    # see §9 D1 — preset names, not raw measurements
citation_style = "ieee"    # "ieee" | "apa"  (unit choice in primaries; not a mandate)
running_title = false      # short-title running header toggle (§9 D2)

[locales.en]               # localized fields (both tables always present; see synthesis rule)
major = "INFORMATION TECHNOLOGY"
program = "High-Quality Program"
degree = "BACHELOR OF ENGINEERING"
date = "December 2026"
location = "Can Tho"
short_title = "ONLINE BANKING SYSTEM"
keywords = ["keyword 1", "keyword 2"]
abbreviations = [["API", "Application Programming Interface"]]

[locales.vi]
major = "Công nghệ Thông tin"
program = "Chất lượng cao"
degree = "KỸ SƯ"
date = "Tháng 12/2026"
location = "Cần Thơ"
short_title = "HỆ THỐNG NGÂN HÀNG TRỰC TUYẾN"
keywords = ["từ khóa 1", "từ khóa 2"]
abbreviations = [["API", "Giao diện lập trình ứng dụng"]]
```

Dropped from v1 schema (documented decisions, Rule 2): `advisor.title`, `committee.*`,
`accent_color` — declared today, read nowhere. `format.line_spacing`/`abstract_words` become
ruleset-internal values consumed by `ctu-styles.typ` (preset table), not student scalars.

Three ownership layers: `thesis.toml` (student) · app preferences in OS config dir (student,
per-user CLI prefs only, e.g. editor) · academic formatting rulesets embedded in the template
(maintainer). Formatting presets (`ruleset`) are named profiles in `ctu-styles.typ`, initially:
`ctu-primary` (L3/R2/T2/B2cm — dominant primary pattern) and `ctu-legacy` (current L4/R2.5cm,
for parity/regression diffing). No preset is presented as a university mandate; `guide` and
`check` output state advisor/department variance (per QĐ 3266/2024 delegation) and never claim
validation guarantees acceptance.

## 6. Validation (`check`)

Independent validators, each returning coded results
`{RuleID, Severity(error|warning|info), File, Location?, Message, Suggestion}`:

1. `structure` — required files/dirs from the canonical tree.
2. `config` — schema_version supported, required fields, language ∈ {en,vi}, keyword count.
3. `content` — abstract present + word count (200–350 target), required front matter present.
4. `references` — every `@key` cited exists in `backmatter/bibliography.bib`; unused entries = info.
5. `resources` — image paths referenced in `.typ` exist (incl. logo).
6. `formatting` — active ruleset values vs. `thesis.toml` selections (preset consistency only).
7. `compilation` (strict mode, or always when Typst present) — temp-output compile; font warnings
   allow-listed, never errors.

Strict mode: warnings promote to errors (exit 1). Output groups by validator with
`[PASS]/[WARN]/[FAIL]` lines and `ctu-thesis guide <topic>` pointers. Exit codes per §3.

## 7. Guide (`guide`)

Embedded Markdown (EN+VI), topics: `start, project-structure, configuration, chapters, headings,
paragraphs, figures, tables, equations, citations, bibliography, appendices, formatting,
validation, export, submission, compilation-errors, fonts, missing-references`.
Each topic: what it is · when needed · how (with example) · common mistakes · fixes.
Content must not invent academic rules; formatting topics cite the preset/advisor-variance caveat.

## 8. Versioning & distribution

Four independent versions, all shown by `version` and stamped into generated projects
(`.ctu-thesis/template-version` marker + `thesis.toml` header comment):
CLI version · template version · config `schema_version` · academic ruleset version.
`template status` reports installed vs latest + change summary; v1 never auto-upgrades
(report-only; backups/conflict reporting designed in Prompt 07, migrations only when provably safe).

GoReleaser matrix: `windows/{amd64,arm64}`, `linux/{amd64,arm64}`, `darwin/{amd64,arm64}`
(zip for Windows, tar.gz elsewhere), `SHA256SUMS` artifact, GitHub Release with generated notes.
Installers: detect OS/arch → download pinned-or-latest release artifact → verify SHA256 →
install to user-writable dir (`~/.local/bin` / `%LOCALAPPDATA%\Programs\ctu-thesis`) →
print PATH instructions → never require admin, never generate projects. Students need only the
binary (+ Typst for local builds; `setup` offers consent-gated user-level Typst install or
manual instructions, incl. Typst Web App alternative).

## 9. Decisions on open research discrepancies

| # | Decision | Rationale |
|---|---|---|
| D1 | Default ruleset `ctu-primary` = margins L3/R2/T2/B2cm; `ctu-legacy` (L4/R2.5) kept as preset | Dominant primary pattern (QĐ 1799, Kinh tế 263/TKT, Law 248, IFB); legacy preset preserves regression-diff ability. Breaking vs today's code — documented in migration notes. |
| D2 | Running short-title header **off by default** (`running_title=false`), capability retained | Kinh tế §1.3 prohibits title headers; QĐ 1799 specifies none. |
| D3 | Table captions **left-aligned** (change from centred); figure captions centred below | Matches Kinh tế §1.8 / QĐ 1799 §1.2.6. |
| D4 | Per-chapter figure/table numbering implemented in `ctu-styles.typ` (heading-scoped counter reset) | Promised by docs + all primaries; currently absent. |
| D5 | Cam đoan page + bilingual abstract: **deferred to template v1.1** (Phase 06), not in initial consolidation | Consolidation must preserve rendering first; additions need new i18n keys + config fields + migration story. |
| D6 | `citation_style` config-owned, default `ieee` (preserves current rendering) | Primaries: unit chooses APA/IEEE (QĐ 1799); guide/check must not call IEEE "mandatory". |
| D7 | "Part" tier kept in v1 (preserve existing functionality) | Flattening to chapters-only is a template v2 candidate; documented as scaffolding, not a CTU requirement. |
| D8 | Appendix page numbering stays off (matches IFB; Kinh tế differs) | Documented variance; config toggle candidate later. |
| D9 | Min Typst `0.12.0` (reconciles `typst.toml`; CI's 0.11.0 pin is stale) | `toml()` + current template verified on 0.12.0. `doctor` enforces ≥0.12.0. |
| D10 | Logo PNG embedded (327 KB); asset provenance/licence verified as a release-gate task, placeholder fallback if unclear | Fixes generator parity gap (generated covers use `LOGO` box today). |
| D11 | Sample chapters ship in full in `new` (parity with generators), clearly marked replaceable examples | Rule 2 (preserve functionality); guide explains replacement. |
| D12 | Config plumbing: Typst `toml()` direct + `template/config.typ` synthesis layer (no Go-generated shim) | Verified on 0.12.0; hand-edited `thesis.toml` + raw `typst watch` keep working. |

## 10. Testing & verification

- **Unit:** config schema/load/save/migration, validators (table-driven), environment detection
  (mocked interfaces), template manager, document diagnostics mapping. Writers injected via
  Cobra `SetOut/SetErr`; assert `(exit, stdout, stderr)`.
- **Template integrity:** embedded tree contains every required file; parity test extracts assets
  and compiles en+vi (skipped with clear message when `typst` absent — never reported as passed).
- **Integration:** `new --no-input` (en + vi) → `check` → `build` in temp dirs; existing-dir
  refusal; `--dry-run` writes nothing; special-char/Vietnamese config round-trip.
- **Smoke task:** build binary, scaffold temp project, grep assertions (port of reference `smoke`).
- **Coverage gate:** mechanism from day one, thresholds set to what the suite meets, raised per phase.
- CI (GitHub Actions, Task-driven): `task ci` = fmt-check (`gofmt -l` fail), `go vet`, `go test ./...`,
  template compile (en+vi) on ubuntu/windows/macos; tag-triggered GoReleaser release workflow.

## 11. Phase map (brief Prompts 00–09 → delivery phases)

Prompt 00 (audit) = §2 above + research file. Prompt 01 → Phase 01 foundation/consolidation.
02 → Phase 02 (new/init/configure). 03 → Phase 03 (setup/doctor). 04 → Phase 04 (check).
05 → Phase 05 (preview/build). 06 → Phase 06 (guide + template v1.1 items D5).
07 → Phase 07 (template status/versioning). 08 → Phase 08 (distribution). 09 → Phase 09 (release readiness).
Each phase ends with the Rule-4 report (implemented / files / decisions / tests run + results /
limitations / remaining) and stops at a review gate. No phase proceeds on red tests.
