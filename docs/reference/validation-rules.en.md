# Validation rules

`ctu-thesis check` runs independent validators. Severities: **error** (fails),
**warning** (fails only with `--strict`), **info**.

| Rule | Severity | Meaning |
|---|---|---|
| `structure.missing` | error | Required path missing |
| `structure.include.missing` | error | A `#include` target does not exist |
| `config.parse` | error | `thesis.toml` cannot be parsed |
| `config.schema.unsupported` | error | `schema_version` != 1 |
| `config.thesis.title.required` | error | Title empty |
| `config.thesis.language.invalid` | error | Language not `en`/`vi` |
| `config.student.name.required` | error | Student name empty |
| `config.student.id.required` | error | Student ID empty |
| `config.format.ruleset.invalid` | error | Unknown ruleset preset |
| `config.format.citation_style.invalid` | error | Style not `ieee`/`apa` |
| `config.advisor.name.empty` | warning | Advisor name empty |
| `config.locale.degree.missing` / `.major.missing` | warning | Primary-locale field empty |
| `config.locale.short_title.long` | warning | Short title > 50 chars |
| `config.locale.keywords.count` | warning | Primary-locale keywords outside 3–5 |
| `content.abstract.placeholder` | warning | Abstract still placeholder text |
| `content.abstract.wordcount` | warning | Abstract outside 200–350 words |
| `references.citation.missing` | error | `@key` has no BibTeX entry |
| `references.bibliography.unused` | info | BibTeX entry never cited |
| `resources.image.missing` | error | Referenced image file missing |
| `formatting.ruleset.unknown` | error | Template lacks the selected preset |
| `compilation.failed` | error | Typst compile failed |
| `compilation.skipped` | info | Typst absent — compile not checked (NOT RUN) |

Every result prints a suggestion (usually a `ctu-thesis guide …` topic).
Validation never guarantees university acceptance — see
[Validation guide](../guides/validation.md).
