# CTU Thesis Template — agent notes

Go CLI (`ctu-thesis`, Cobra) + embedded Typst template for Can Tho University theses.
Canonical template lives ONLY in `internal/assets/templates/default/` (Go `embed`);
`starter-template/` and the Bash/PowerShell generators were removed on `feat/ctu-thesis-cli`.
Branch flow: `feature/* → dev → main` (PRs only, never force-push; `main` publishes docs/releases).
Docs site: <https://ngtphat-towa.github.io/CTU-Thesis-Template/> (source in `docs/`, Vietnamese default).

## Build / verify

- Dev/CI gate is Go Task (`Taskfile.yml`), not Make: `task ci` = fmt-check → `go vet` →
  `go test ./...` → `task template:verify` (embedded-template compile checks en+vi+missing-field;
  skipped-with-message, never "passed", when `typst` is absent — min Typst 0.12.0).
- Real entrypoint is `internal/assets/templates/default/main.typ` (per `typst.toml`); there is
  no root `main.typ`. After `new`, a generated project compiles standalone via
  `ctu-thesis build` / `typst compile main.typ`.
- Old root `Makefile` + `.github/workflows/build.yml` were stale (compiled a nonexistent root
  `main.typ`, CI pinned Typst 0.11.0) — superseded by `ci.yml`/`release.yml` + Taskfile.
- `*.pdf` is gitignored; don't commit build output.
- Docs site (MkDocs, `docs/` source, EN default + `.vi.md` suffix mirrors): `task docs:install|serve|build|check|deploy-check`
  (strict build + `tools/docscheck` parity/link/base-path checks (Go; no authored Python)). `site/` and `.venv-docs/` are gitignored — never edit generated output.

## Single source of truth — the main trap (inverted)

Template content exists **once**: `internal/assets/templates/default/`. Never copy Typst source
into Go strings, Bash, or PowerShell (the old generators did exactly this — triplication). The
`ctu-thesis` binary embeds the tree via `//go:embed all:templates/default`; install scripts
must only install the binary, never generate projects.

## Wiring

- `main.typ` imports `template/config.typ: info, settings`, `template/ctu-styles.typ: ctu-styles`,
  `template/i18n.typ: term`, then `#show: doc => ctu-styles(doc, lang: lang)` where
  `lang = settings.primary_lang` (`"en"`/`"vi"`).
- Students edit **`thesis.toml`** only (schema v1; validated in Go by `internal/config`).
  `template/config.typ` loads it via Typst `toml()` (verified on 0.12.0) and synthesizes the
  legacy `info.en`/`info.vi` + `settings` contract with per-locale fallbacks, so consumers using
  `info.at(lang).…` never hard-fail on a missing localized key — `ctu-thesis check` reports gaps.
  Formatting rulesets are maintainer presets in `config.typ` (`ctu-primary` L3/R2/T2/B2 default,
  `ctu-legacy` L4/R2.5), not student scalars.
- Localized strings go through `term(lang, key)` in `template/i18n.typ` (falls back to English,
  then the key itself) — add new keys to both `en` and `vi` dicts.
- `main.typ` hand-manages counters: Roman front matter → Arabic main matter
  (`heading numbering "1.1.1.1"`, `part-heading` + `#counter(heading).update/step()` hacks),
  appendices switch to `"A.1"` with page numbering off. These drive TOC/numbering — don't
  "clean them up" without recompiling and checking the PDF outline.
- Chapter wiring: `chapters/part{1,2,3}-*.typ` are thin `#include` containers for leaf files
  in `part1/`, `part2/chapter{1,2,3}/`, `part3/`. Bibliography is IEEE via
  `backmatter/bibliography.bib` in `main.typ`, not in the chapters.
- `template/` = style system (the part maintainers edit); `chapters/` content is sample
  e-commerce placeholder text, not logic.

## Docs vs. code

Executable sources win over prose. The "4125/QĐ-ĐHCT (06/08/2024)" basis cited in the old
guidelines is **unverifiable** (absent from CTU's official index; number/date pairing contradicts
sequential numbering) — see `docs/CTU_LATEST_STANDARD_RESEARCH.md` (Dec 2026). No 2025/2026
university-wide format decision and no published CICT format regulation exist; typography in
primaries is dominantly L3/R2/T2/B2cm (now the `ctu-primary` preset default). Never present a
preset as a university mandate — departments/advisors vary (QĐ 3266/2024 delegates).

## Packaging

- `typst.toml` entrypoint now points at the embedded tree; `[package] exclude` drops `docs/`
  and `.github/`. Version `1.0.0` is duplicated in `package.json` — bump both together.
- Distribution is GoReleaser (6 targets + `SHA256SUMS`) via `scripts/install.sh` /
  `scripts/install.ps1` (install-only, checksum-verified, no admin). Task/Go are maintainer-only.
- Per `CONTRIBUTING.md`: branch `feature/<name>`, PR to `main`. (Historical "generate a PDF and
  eyeball it" gate is superseded by `task ci`.)
