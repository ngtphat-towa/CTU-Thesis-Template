# Changelog

All notable changes to the CTU Thesis CLI and template are documented in this
file. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
Releases are newest-first; see `RELEASE.md` for the release ritual.

## [Unreleased]

_Future work._

## [0.2.0] - 2026-12-13

### Added

- **Vietnamese references support:** sample bibliography gains Vietnamese
  BibTeX entries with full diacritics (journal article + book), cited from
  the sample related-work chapter; citations guides (EN+VI) document
  Vietnamese-reference conventions (name order, UTF-8 titles, ASCII keys).
- **Typst preferences:** `thesis.toml` `[format]` gains `font_size_pt`
  (9-16, default 13) and `leading_cm` (0-0.6, default 0.25), validated and
  passed through `template/config.typ` into the styles; settable via
  `ctu-thesis configure --font-size/--leading-cm` or directly in TOML.
- **Bilingual site completeness:** full Vietnamese translations of the CTU
  standard research report and the release-readiness record (previously
  stub summaries), semantic/academic phrasing in both languages.

### Changed

- `llms.txt` (site root) now includes a Vietnamese references section;
  page summaries skip fenced code blocks.
- CI/CD triggers are path-filtered per folder (Go/template/tools changes run
  CI; docs changes run Docs; stale trigger paths removed).

### Removed

- The "without learning Typst" positioning and em dashes from all
  user-facing text; dropped the duplicated Bash/PowerShell-era
  `superpowers` design artifacts from the tree.

## [0.1.0] - 2026-12-12

First CLI release (spec §11 phases):

### Added

- **Phase 01, Foundation:** Go module and Cobra CLI skeleton (`ctu-thesis`)
  with four-version reporting (`version`); one canonical embedded Typst
  template (single source of truth, replacing the triplicated generator
  copies); `thesis.toml` read directly by Typst via a synthesis layer
  (`template/config.typ`) so missing localized fields fall back instead of
  failing compilation; default `ctu-primary` ruleset (L3/R2/T2/B2cm) with
  `ctu-legacy` kept for parity, table captions left-aligned, per-chapter
  figure/table numbering, running short-title header off by default.
- **Phase 02, Configuration & project generation:** `new` / `init`
  (interactive wizard or flags, `--no-input`, `--dry-run`, temp-dir-then-move
  generation, existing-dir refusal); `configure` editing `thesis.toml`
  (schema v1) atomically with validation before save.
- **Phase 03, Environment:** `doctor` (read-only Typst ≥ 0.12.0 / fonts /
  editor report) and `setup` (consent-gated, user-level preparation only).
- **Phase 04, Validation:** `check` with independent structure, config,
  content, references, resources, formatting, and compilation validators;
  coded `[PASS]/[WARN]/[FAIL]` diagnostics and `--strict` mode.
- **Phase 05, Preview & build:** `build` compiling to `output/thesis.pdf`
  and `preview` (single `typst watch` child, graceful Ctrl-C) with friendly
  missing/outdated-Typst errors.
- **Phase 06, Guide & template v1.1:** embedded EN/VI `guide` topics;
  cam đoan page and bilingual abstract (both deferred to template v1.1).
- **Phase 07, Template management:** `template status` reporting installed
  vs bundled template version (report-only in v1; no silent overwrites).
- **Phase 08, Distribution:** GoReleaser six-target releases
  (windows/linux/darwin × amd64/arm64) with `SHA256SUMS`, Task-driven CI
  (`task ci` + Typst 0.12.0 template compile on ubuntu/windows/macos), and
  `scripts/install.sh` / `scripts/install.ps1` binary installers that verify
  checksums and install to a user-writable directory.

### Changed

- The Bash/PowerShell thesis generators are replaced by the CLI (planned
  cutover); the stale root `Makefile` and build workflow are superseded by
  `Taskfile.yml`, `ci.yml`, and `release.yml`.

## [1.0.0]

Pre-CLI Typst template release: starter template with Typst entrypoint
(`starter-template/main.typ`), symmetric EN/VI `info.typ` data, IEEE
bibliography, and the Bash/PowerShell scaffolding generators. This is the
template history the CLI's embedded canonical tree consolidates;
`Template` version `1.0.0` is carried forward as the embedded default.

[Unreleased]: https://github.com/ngtphat-towa/CTU-Thesis-Template/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/ngtphat-towa/CTU-Thesis-Template/releases/tag/v0.2.0
[0.1.0]: https://github.com/ngtphat-towa/CTU-Thesis-Template/releases/tag/v0.1.0
[1.0.0]: https://github.com/ngtphat-towa/CTU-Thesis-Template/releases/tag/v1.0.0
