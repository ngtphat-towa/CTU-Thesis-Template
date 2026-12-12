# Validation rules

`ctu-thesis check` runs independent validators. Severities: **error** (fails),
**warning** (fails only with `--strict`), **info**.

| Rule | Severity | Meaning |
|---|---|---|
| `structure.missing` | error | Required path missing |
| `structure.include.missing` | error | A `#include` target does not exist |
| `config.parse` | error | `thesis.toml` cannot be read or parsed (a missing file also lands here, in addition to `structure.missing`) |
| `config.schema.unsupported` | error | `schema_version` != 1 |
| `config.thesis.title.required` | error | Title empty |
| `config.thesis.language.invalid` | error | Language not `en`/`vi` |
| `config.student.name.required` | error | Student name empty |
| `config.student.id.required` | error | Student ID empty |
| `config.format.ruleset.invalid` | error | Unknown ruleset preset |
| `config.format.citation_style.invalid` | error | Style not `ieee`/`apa` |
| `config.format.font_size.invalid` | error | `font_size_pt` outside 9-16 (0 = template default 13) |
| `config.format.leading_cm.invalid` | error | `leading_cm` outside 0-0.6 (0 = template default 0.25) |
| `config.advisor.name.empty` | warning | Advisor name empty |
| `config.locale.degree.missing` / `.major.missing` | warning | Primary-locale field empty |
| `config.locale.short_title.long` | warning | Short title > 50 chars |
| `config.locale.keywords.count` | warning | Primary-locale keywords set but outside 3-5 (empty keyword list does not warn) |
| `content.abstract.placeholder` | warning | Primary abstract (`frontmatter/abstract.typ`) still placeholder text; the second-language abstract is not checked |
| `content.abstract.wordcount` | warning | Primary abstract outside 200-350 words (placeholder branch returns first; heuristic word count over prose lines) |
| `references.citation.missing` | error | `@key` has no BibTeX entry |
| `references.bibliography.unused` | info | BibTeX entry never cited |
| `resources.image.missing` | error | Referenced image file missing |
| `formatting.ruleset.unknown` | error | Selected preset not found in `template/config.typ` by string match (empty ruleset never fires; unreadable file yields no result) |
| `compilation.failed` | error | Typst compile failed |
| `compilation.skipped` | info | Typst absent, compile not checked (NOT RUN) |

Every result prints a suggestion (usually a `ctu-thesis guide …` topic).
Validation never guarantees university acceptance, see
[Validation guide](../guides/validation.md).
