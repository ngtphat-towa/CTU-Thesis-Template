# CTU Thesis CLI | Mẫu Luận Văn ĐHCT

[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Typst](https://img.shields.io/badge/made_with-Typst-239dad.svg)](https://typst.app/)
[![CTU](https://img.shields.io/badge/Can_Tho-University-003399.svg)](https://www.ctu.edu.vn/)

[English](#english) | [Tiếng Việt](README-VI.md) | [Documentation site](https://ngtphat-towa.github.io/CTU-Thesis-Template/)

> **Disclaimer:** This template follows CTU primary sources (notably the
> QĐ 3266/QĐ-ĐHCT academic-affairs framework, 2024). No university-wide
> presentation-format decision for 2025–2026 and no CICT-specific format
> regulation could be verified as of December 2026 — departments vary.
> **Always verify the final format with your advisor.** Automated checks
> (`ctu-thesis check`) never guarantee university acceptance.
> See [docs/CTU_LATEST_STANDARD_RESEARCH.md](docs/CTU_LATEST_STANDARD_RESEARCH.md).

---

<a name="english"></a>
## English

**CTU Thesis CLI** creates and manages your whole Can Tho University graduation
thesis — no Typst knowledge required.

### Install

Linux/macOS:

```bash
curl -fsSL https://raw.githubusercontent.com/ngtphat-towa/CTU-Thesis-Template/main/scripts/install.sh | bash
```

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/ngtphat-towa/CTU-Thesis-Template/main/scripts/install.ps1 | iex
```

Installers only place the `ctu-thesis` binary in a user directory and verify
its SHA-256 checksum. No Go, Python, Node.js, or Task installation needed.

### Workflow

```bash
ctu-thesis setup                 # one-time: check/install Typst (>= 0.12.0)
ctu-thesis new my-thesis         # create a project (wizard, or flags below)
ctu-thesis new my-thesis --no-input --language en \
    --student-name "Nguyen Van A" --student-id B2026001 --title "My Thesis"
cd my-thesis
ctu-thesis configure             # edit thesis.toml (name, title, advisor, language)
ctu-thesis check                 # validate structure / config / references / compile
ctu-thesis preview               # live recompilation while writing
ctu-thesis build                 # final PDF -> output/thesis.pdf
ctu-thesis guide figures         # built-in student guide (en/vi)
ctu-thesis doctor                # diagnose Typst/fonts environment
ctu-thesis version               # CLI, template, schema, ruleset versions
```

### How it works

- **One canonical template** is embedded in the binary
  (`internal/assets/templates/default/`); generated projects copy it verbatim.
- **Students edit `thesis.toml` only** (name, ID, title, advisor, language,
  citation style, formatting preset). Typst reads it directly via `toml()`;
  `ctu-thesis configure` provides the wizard so you never hand-edit Typst config.
- **Formatting presets** are maintainer-owned: `ctu-primary` (margins
  L3/R2/T2/B2 cm, Times New Roman 13pt — the dominant pattern in CTU primary
  sources) is the default; `ctu-legacy` (L4/R2.5 cm) is kept for parity.
  Your department/advisor may differ — verify with them.
- **Validation** (`check`) covers project structure, configuration, abstract
  placeholder/word-count, citations vs `backmatter/bibliography.bib`, image
  paths, and (when Typst is present) an actual compile — with fix suggestions
  pointing at `ctu-thesis guide …` topics.

### Requirements

- The `ctu-thesis` binary (above), or build from source (Go ≥ 1.26, see below).
- Typst ≥ 0.12.0 for local PDF builds — `ctu-thesis setup` can install it
  user-level with your consent, or use the [Typst web app](https://typst.app/).
- Times New Roman font is recommended; missing fonts produce warnings only.

### Develop

```bash
go install github.com/go-task/task/v3/cmd/task@latest   # dev only, or any task runner
task ci        # fmt-check + vet + tests + template compile checks (en/vi)
task smoke     # build binary, scaffold a temp project, assert contents
```

See [CONTRIBUTING.md](CONTRIBUTING.md), [CHANGELOG.md](CHANGELOG.md), and
[docs/superpowers/specs/](docs/superpowers/specs/) for design and roadmap.

---

## License

MIT — see [LICENSE](LICENSE). If you use this template academically, please cite
it using [CITATION.cff](CITATION.cff).
