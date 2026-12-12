---
description: "Complete thesis.toml schema: every field, type, default, and validation rule for all options."
---

# Configuration schema (`thesis.toml`)

Canonical example (schema_version 1):

```toml
schema_version = 1

[thesis]
title = "Online Banking Management System"
language = "en"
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

[format]
ruleset = "ctu-primary"
citation_style = "ieee"
running_title = false
font_size_pt = 13
leading_cm = 0.25

[locales.en]
major = "INFORMATION TECHNOLOGY"
program = "High-Quality Program"
degree = "BACHELOR OF ENGINEERING"
date = "December 2026"
location = "Can Tho"
short_title = "ONLINE BANKING SYSTEM"
keywords = ["keyword 1", "keyword 2", "keyword 3"]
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

## Fields

| Field | Type | Required | Notes |
|---|---|---|---|
| `schema_version` | int | yes (=1) | Unsupported versions are rejected by `check` |
| `thesis.title` | string | yes | |
| `thesis.language` | `en`/`vi` | yes | Primary language |
| `thesis.academic_year` | string | no | |
| `student.name`, `student.student_id` | string | yes | |
| `student.class` | string | no | Single scalar; every locale uses it (there is no per-locale class field) |
| `advisor.name` | string | recommended | Warning if empty |
| `university.name`, `university.faculty` | string | no | Accepted in TOML but not validated and not currently consumed by the template (covers use the i18n dictionary) |
| `format.ruleset` | `ctu-primary`/`ctu-legacy` | no | Maintainer preset (see [Formatting rules](formatting-rules.en.md)) |
| `format.citation_style` | `ieee`/`apa` | no | Unit choice in CTU primaries; not a mandate |
| `format.running_title` | bool | no | Short-title running header (default `false`) |
| `format.font_size_pt` | number | no | Body font size in pt, 9-16 (default 13) |
| `format.leading_cm` | number | no | Extra line spacing in cm, 0-0.6 (default 0.25, about 1.2 spacing at 13pt) |
| `locales.<lang>.degree`, `.major` | string | primary: warn if empty | Only these two primary-locale gaps warn, plus the short_title/keywords checks below |
| `locales.<lang>.program`, `.date`, `.location` | string | no | Empty values fall back silently at render |
| `locales.<lang>.short_title` | string | no | Warning when over 50 chars (primary locale) |
| `locales.<lang>.keywords` | string[] | no | Warning when set but outside 3-5 (primary locale); empty is not warned |
| `locales.<lang>.abbreviations` | [string, string][] | no | Pairs rendered in listed order |

Manage the identity and preset subset with `ctu-thesis configure` (wizard or flags); edit `thesis.toml` directly for `running_title`, `university.*`, and all `locales.*` fields, which have no CLI flags. Never hand-edit the generated Typst configuration layer (`template/config.typ`).
